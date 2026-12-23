package crdmanager

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"time"

	api "renovate-operator/api/v1alpha1"
	"renovate-operator/config"
	"renovate-operator/gitProviderClients"
	gitProviderClientFactory "renovate-operator/gitProviderClients/factory"
	"renovate-operator/internal/logStore"
	"renovate-operator/internal/podLogs"
	"renovate-operator/internal/policy"
	"renovate-operator/internal/types"
	"renovate-operator/internal/utils"
	"renovate-operator/internal/webhookSync"
	"renovate-operator/metricStore"

	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/util/retry"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

/*
RenovateJobManager is the interface for managing RenovateJob CRDs.
It provides methods to list, get, and update RenovateJob CRDs and their associated projects.
This should be the only component interacting with RenovateJob CRDs directly.
*/
type RenovateJobManager interface {
	// ListRenovateJobs lists all RenovateJob CRDs in the cluster.
	ListRenovateJobs(ctx context.Context) ([]RenovateJobIdentifier, error)
	// ListRenovateJobsFull lists all RenovateJob CRDs in the cluster with full object data.
	ListRenovateJobsFull(ctx context.Context) ([]api.RenovateJob, error)
	// ListEffectiveRenovateJobsFull lists all RenovateJob CRDs with their templates
	// merged in, so access, provider and schedule reflect what the job actually runs
	// with. A job whose templateRef does not resolve is returned as stored, so it
	// stays visible and its access falls closed.
	ListEffectiveRenovateJobsFull(ctx context.Context) ([]api.RenovateJob, error)
	// GetRenovateJob retrieves a RenovateJob by name and namespace with its template
	// merged in. A dangling templateRef returns the underlying (IsNotFound) error.
	// Callers that write the object back to the API server must use GetRawRenovateJob
	// instead, so an inherited spec is never persisted.
	GetRenovateJob(ctx context.Context, name string, namespace string) (*api.RenovateJob, error)
	// GetRawRenovateJob retrieves a RenovateJob exactly as stored, without its
	// template merged in.
	GetRawRenovateJob(ctx context.Context, name string, namespace string) (*api.RenovateJob, error)
	// ResolveEffective returns a copy of an already-loaded RenovateJob with its
	// template merged in. A job without a templateRef is copied unchanged; a dangling
	// ref returns the underlying error.
	ResolveEffective(ctx context.Context, job *api.RenovateJob) (*api.RenovateJob, error)
	// GetProjectsForRenovateJob retrieves all projects associated with a specific RenovateJob CRD.
	GetProjectsForRenovateJob(ctx context.Context, job RenovateJobIdentifier) ([]RenovateProjectStatus, error)
	// UpdateProjectStatus updates the status of a specific project within a RenovateJob CRD.
	UpdateProjectStatus(ctx context.Context, project string, job RenovateJobIdentifier, status *types.RenovateStatusUpdate) error
	// UpdateProjectStatusBatched updates the status of multiple projects within a RenovateJob CRD based on a filter function.
	UpdateProjectStatusBatched(ctx context.Context, fn func(p RenovateProjectStatus) bool, job RenovateJobIdentifier, status *types.RenovateStatusUpdate) error
	// GetProjectsByStatus retrieves all projects with a specific status within a RenovateJob CRD.
	GetProjectsByStatus(ctx context.Context, job RenovateJobIdentifier, status api.RenovateProjectStatus) ([]RenovateProjectStatus, error)
	// ReconcileProjects reconciles the list of projects in a RenovateJob CRD
	// with the provided list. It returns the names of the projects that were
	// removed (present before, absent now).
	ReconcileProjects(ctx context.Context, job *api.RenovateJob, projects []string) ([]string, error)
	// SyncWebhooks ensures the operator's webhook exists on every project of
	// the RenovateJob and removes it from the given removed projects (the diff
	// reported by ReconcileProjects). Stateless: hooks are identified by their
	// delivery URL on the platform.
	SyncWebhooks(ctx context.Context, job RenovateJobIdentifier, removedProjects []string) error
	// RefreshWebhookAuth pushes the webhook auth token of the given effective
	// (template-resolved) job to the hook of every project whose recorded
	// auth Secret version (WebhookAuthSecretVersionAnnotationKey on the
	// RenovateProject) differs from the Secret's current one, and records the
	// version on each project whose push succeeded. The token is write-only on
	// every platform, so this is the only way a rotation reaches existing hooks.
	// Projects that failed keep their old version and are retried on the next
	// call; the returned error names them. Without webhook sync and
	// authentication, recorded versions are cleared instead, so re-enabling
	// pushes again. Runs on every reconcile; when nothing is stale it costs one
	// Secret get and one cached list.
	RefreshWebhookAuth(ctx context.Context, effectiveJob *api.RenovateJob) error
	// CleanupWebhooks removes the operator's webhook from every project of the
	// RenovateJob. Called by the deletion finalizer.
	CleanupWebhooks(ctx context.Context, job RenovateJobIdentifier) error
	// StreamLogsForProject returns an io.ReadCloser that streams NDJSON log lines for the given
	// project. For running pods Follow is true so the stream stays open until the container exits.
	// For completed pods or log-store fallback the stream closes after all content is delivered.
	StreamLogsForProject(ctx context.Context, job RenovateJobIdentifier, project string) (io.ReadCloser, error)
	// IsWebhookTokenValid checks if the provided token is valid for the webhook of the specified RenovateJob CRD.
	IsWebhookTokenValid(ctx context.Context, job RenovateJobIdentifier, token string) (bool, error)
	// IsWebhookSignatureValid checks if the provided signature is valid for the webhook of the specified RenovateJob CRD.
	IsWebhookSignatureValid(ctx context.Context, job RenovateJobIdentifier, signature string, body []byte) (bool, error)
	// IsWebhookStandardSignatureValid checks a Standard Webhooks signature (https://www.standardwebhooks.com/)
	// against the webhook signing keys configured for the specified RenovateJob CRD. Standard Webhooks is a
	// vendor-neutral signing scheme; GitLab "signing tokens" are one implementation of it, not the only one.
	IsWebhookStandardSignatureValid(ctx context.Context, job RenovateJobIdentifier, msgID, timestamp, signature string, body []byte) (bool, error)
	// SetAcceptedCondition records whether the RenovateJob satisfies the operator's
	// policy, so a refusal is visible on the resource rather than only in the log.
	// Reports whether the condition actually changed, so callers can log only on a
	// transition rather than on every reconcile tick.
	SetAcceptedCondition(ctx context.Context, job RenovateJobIdentifier, accepted bool, reason string, message string) (bool, error)
	// CancelProjectJob deletes the running executor Kubernetes Job for the given project and
	// transitions its CRD status to cancelled, freeing the slot for the next dispatch.
	CancelProjectJob(ctx context.Context, project string, job RenovateJobIdentifier) error
	// SetSuspend makes the RenovateJob's effective suspend equal to suspend, which stops
	// or resumes its new runs. It writes the smallest override: the job's own value is
	// cleared when its template, or the default, already gives the wanted state.
	SetSuspend(ctx context.Context, job RenovateJobIdentifier, suspend bool) error
}

var ErrProjectNotFound = errors.New("project not found")

type renovateJobManager struct {
	client                   client.Client
	gitProviderClientFactory gitProviderClientFactory.GitProviderClientFactory
	logger                   logr.Logger
	logStore                 logStore.LogStore
	logReader                podLogs.PodLogReader
	policy                   policy.Policy
}

type RenovateJobIdentifier struct {
	Name      string
	Namespace string
}

func (in *RenovateJobIdentifier) Fullname() string {
	return in.Name + "-" + in.Namespace
}

type RenovateProjectStatus struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	api.RenovateProjectState
}

func NewRenovateJobManager(client client.Client, gitProviderClientFactory gitProviderClientFactory.GitProviderClientFactory, logger logr.Logger, ls logStore.LogStore, lr podLogs.PodLogReader, p policy.Policy) RenovateJobManager {
	return &renovateJobManager{
		client:                   client,
		gitProviderClientFactory: gitProviderClientFactory,
		logger:                   logger,
		logStore:                 ls,
		logReader:                lr,
		policy:                   p,
	}
}

func (r *renovateJobManager) GetRenovateJob(ctx context.Context, name string, namespace string) (*api.RenovateJob, error) {
	renovateJob, err := loadRenovateJob(ctx, name, namespace, r.client)
	if err != nil {
		return nil, err
	}
	return resolveEffectiveJob(ctx, renovateJob, r.client)
}

func (r *renovateJobManager) GetRawRenovateJob(ctx context.Context, name string, namespace string) (*api.RenovateJob, error) {
	return loadRenovateJob(ctx, name, namespace, r.client)
}

func (r *renovateJobManager) ResolveEffective(ctx context.Context, job *api.RenovateJob) (*api.RenovateJob, error) {
	return resolveEffectiveJob(ctx, job, r.client)
}

func (r *renovateJobManager) loadEffectiveJob(ctx context.Context, name, namespace string) (*api.RenovateJob, error) {
	job, err := loadRenovateJob(ctx, name, namespace, r.client)
	if err != nil {
		return nil, err
	}
	return resolveEffectiveJob(ctx, job, r.client)
}

// toRenovateProjectStatus converts a RenovateProject CRD object into the internal DTO.
func toRenovateProjectStatus(p *api.RenovateProject) RenovateProjectStatus {
	return RenovateProjectStatus{
		Name:                 p.Spec.Project,
		Namespace:            p.Namespace,
		RenovateProjectState: p.Status,
	}
}

func (r *renovateJobManager) GetProjectsByStatus(ctx context.Context, job RenovateJobIdentifier, status api.RenovateProjectStatus) ([]RenovateProjectStatus, error) {
	var projectList api.RenovateProjectList
	if err := r.client.List(ctx, &projectList,
		client.InNamespace(job.Namespace),
		client.MatchingLabels{api.LabelRenovateJob: job.Name},
	); err != nil {
		return nil, err
	}

	result := make([]RenovateProjectStatus, 0)
	for i := range projectList.Items {
		if projectList.Items[i].Status.Status == status {
			result = append(result, toRenovateProjectStatus(&projectList.Items[i]))
		}
	}
	return result, nil
}

func (r *renovateJobManager) GetProjectsForRenovateJob(ctx context.Context, job RenovateJobIdentifier) ([]RenovateProjectStatus, error) {
	var projectList api.RenovateProjectList
	if err := r.client.List(ctx, &projectList,
		client.InNamespace(job.Namespace),
		client.MatchingLabels{api.LabelRenovateJob: job.Name},
	); err != nil {
		return nil, err
	}

	result := make([]RenovateProjectStatus, 0, len(projectList.Items))
	for i := range projectList.Items {
		result = append(result, toRenovateProjectStatus(&projectList.Items[i]))
	}
	return result, nil
}

func (r *renovateJobManager) ListRenovateJobs(ctx context.Context) ([]RenovateJobIdentifier, error) {
	var renovateJobs api.RenovateJobList
	err := r.client.List(ctx, &renovateJobs)
	if err != nil {
		return nil, err
	}

	result := make([]RenovateJobIdentifier, 0)
	for _, renovateJob := range renovateJobs.Items {
		result = append(result, RenovateJobIdentifier{
			Name:      renovateJob.Name,
			Namespace: renovateJob.Namespace,
		})
	}

	return result, nil
}

func (r *renovateJobManager) ListRenovateJobsFull(ctx context.Context) ([]api.RenovateJob, error) {
	var renovateJobs api.RenovateJobList
	err := r.client.List(ctx, &renovateJobs)
	if err != nil {
		return nil, err
	}

	return renovateJobs.Items, nil
}

func (r *renovateJobManager) ListEffectiveRenovateJobsFull(ctx context.Context) ([]api.RenovateJob, error) {
	var renovateJobs api.RenovateJobList
	if err := r.client.List(ctx, &renovateJobs); err != nil {
		return nil, err
	}

	effective := make([]api.RenovateJob, 0, len(renovateJobs.Items))
	for i := range renovateJobs.Items {
		resolved, err := resolveEffectiveJob(ctx, &renovateJobs.Items[i], r.client)
		if err != nil {
			// Keep it visible; its access falls closed.
			r.logger.V(1).Info("listing RenovateJob with unresolved templateRef as stored",
				"job", renovateJobs.Items[i].Name, "namespace", renovateJobs.Items[i].Namespace, "error", err.Error())
			effective = append(effective, renovateJobs.Items[i])
			continue
		}
		effective = append(effective, *resolved)
	}
	return effective, nil
}

func (r *renovateJobManager) UpdateProjectStatus(ctx context.Context, project string, job RenovateJobIdentifier, status *types.RenovateStatusUpdate) error {
	rpName := utils.RenovateProjectCRDName(job.Name, project)

	return retry.RetryOnConflict(retry.DefaultRetry, func() error {
		var rp api.RenovateProject
		if err := r.client.Get(ctx, client.ObjectKey{
			Name:      rpName,
			Namespace: job.Namespace,
		}, &rp); err != nil {
			if apierrors.IsNotFound(err) {
				return ErrProjectNotFound
			}
			return err
		}

		utils.GetUpdateStatusForProject(&rp.Status, status)

		return r.client.Status().Update(ctx, &rp)
	})
}

// UpdateProjectStatusBatched applies status to every project of the job that fn selects.
//
// Other writers (the executor, webhooks, the UI, discovery) run alongside a batch that can take
// minutes on a large job, so each project is judged again on its fresh copy: one that no longer
// matches fn is left alone, and one deleted since the listing is skipped. A project that still
// fails, e.g. a conflict outlasting the retries, does not stop the batch: the rest are updated
// and the failures are returned together.
func (r *renovateJobManager) UpdateProjectStatusBatched(ctx context.Context, fn func(p RenovateProjectStatus) bool, job RenovateJobIdentifier, status *types.RenovateStatusUpdate) error {
	var projectList api.RenovateProjectList
	if err := r.client.List(ctx, &projectList,
		client.InNamespace(job.Namespace),
		client.MatchingLabels{api.LabelRenovateJob: job.Name},
	); err != nil {
		return err
	}

	var failed []error
	for i := range projectList.Items {
		rp := &projectList.Items[i]
		if !fn(toRenovateProjectStatus(rp)) {
			continue
		}

		rpName := rp.Name
		rpNamespace := rp.Namespace
		if err := retry.RetryOnConflict(retry.DefaultRetry, func() error {
			var fresh api.RenovateProject
			if err := r.client.Get(ctx, client.ObjectKey{
				Name:      rpName,
				Namespace: rpNamespace,
			}, &fresh); err != nil {
				return err
			}
			if !fn(toRenovateProjectStatus(&fresh)) {
				return nil
			}
			utils.GetUpdateStatusForProject(&fresh.Status, status)
			return r.client.Status().Update(ctx, &fresh)
		}); err != nil && !apierrors.IsNotFound(err) {
			failed = append(failed, fmt.Errorf("project %s: %w", rpName, err))
		}
	}

	if len(failed) > 0 {
		return fmt.Errorf("failed to update %d of the selected projects: %w", len(failed), errors.Join(failed...))
	}
	return nil
}

// buildRenovateProject constructs a new RenovateProject object owned by the given RenovateJob.
func buildRenovateProject(job *api.RenovateJob, project string) *api.RenovateProject {
	controller := true
	blockOwnerDeletion := true
	return &api.RenovateProject{
		Name:      utils.RenovateProjectCRDName(job.Name, project),
		Namespace: job.Namespace,
		Labels: map[string]string{
			api.LabelRenovateJob:  job.Name,
			api.LabelProject:      utils.KubernetesCompatibleProjectName(project),
			api.LabelAppManagedBy: api.LabelValueManagedBy,
		},
		OwnerReferences: []v1.OwnerReference{
			{
				APIVersion:         api.GroupVersion.String(),
				Kind:               "RenovateJob",
				Name:               job.Name,
				UID:                job.UID,
				Controller:         &controller,
				BlockOwnerDeletion: &blockOwnerDeletion,
			},
		},
		Spec: api.RenovateProjectSpec{
			Project: project,
		},
	}
}

func (r *renovateJobManager) ReconcileProjects(ctx context.Context, renovateJob *api.RenovateJob, projects []string) ([]string, error) {

	if (renovateJob.Spec.GetSkipForks() || renovateJob.Spec.GetSkipPendingDeletion()) && r.gitProviderClientFactory != nil {
		providerClient, err := r.gitProviderClientFactory.NewClient(ctx, renovateJob)
		if err != nil {
			r.logger.Error(err, "Failed to create git provider client for project filtering")
		} else {
			newProjects, stats, err := gitProviderClients.FilterProjects(ctx, providerClient, r.logger, projects, renovateJob.Spec.GetSkipForks(), renovateJob.Spec.GetSkipPendingDeletion())
			if err != nil {
				r.logger.Error(err, "Failed to filter discovered repositories")
			} else {
				r.logger.V(2).Info("Filtered discovered repositories", "remaining", len(newProjects))
				projects = newProjects
				metricStore.AddRepositoriesFiltered(ctx, renovateJob.Namespace, renovateJob.Name, "fork", stats.ForksRemoved)
				metricStore.AddRepositoriesFiltered(ctx, renovateJob.Namespace, renovateJob.Name, "pending_deletion", stats.PendingRemoved)
			}
		}
	}

	// List existing RenovateProject objects for this job.
	var existing api.RenovateProjectList
	if err := r.client.List(ctx, &existing,
		client.InNamespace(renovateJob.Namespace),
		client.MatchingLabels{api.LabelRenovateJob: renovateJob.Name},
	); err != nil {
		return nil, fmt.Errorf("failed to list RenovateProjects: %w", err)
	}

	existingByName := make(map[string]*api.RenovateProject, len(existing.Items))
	for i := range existing.Items {
		existingByName[existing.Items[i].Spec.Project] = &existing.Items[i]
	}

	newProjectSet := make(map[string]struct{}, len(projects))
	for _, p := range projects {
		newProjectSet[p] = struct{}{}
	}

	// Delete RenovateProject objects for repos that are no longer discovered.
	var removed []string
	for name, rp := range existingByName {
		if _, exists := newProjectSet[name]; !exists {
			removed = append(removed, name)
			metricStore.DeleteProjectMetrics(renovateJob.Namespace, renovateJob.Name, name)
			if err := r.client.Delete(ctx, rp); err != nil && !apierrors.IsNotFound(err) {
				r.logger.Error(err, "failed to delete RenovateProject", "project", name)
			}
		}
	}

	// Create RenovateProject objects for newly discovered repos.
	for _, project := range projects {
		if _, exists := existingByName[project]; exists {
			continue
		}
		rp := buildRenovateProject(renovateJob, project)
		if err := r.client.Create(ctx, rp); err != nil {
			if apierrors.IsAlreadyExists(err) {
				continue
			}
			return nil, fmt.Errorf("failed to create RenovateProject for %s: %w", project, err)
		}
		rp.Status = api.RenovateProjectState{
			Status:         api.JobStatusScheduled,
			LastTransition: v1.Now(),
		}
		if err := r.client.Status().Update(ctx, rp); err != nil {
			r.logger.Error(err, "failed to set initial status for RenovateProject", "project", project)
		}
	}

	return removed, nil
}

func (r *renovateJobManager) SyncWebhooks(ctx context.Context, job RenovateJobIdentifier, removedProjects []string) error {
	renovateJob, err := r.loadEffectiveJob(ctx, job.Name, job.Namespace)
	var projectList api.RenovateProjectList
	var listErr error
	if err == nil {
		listErr = r.client.List(ctx, &projectList,
			client.InNamespace(job.Namespace),
			client.MatchingLabels{api.LabelRenovateJob: job.Name},
		)
	}
	if err != nil {
		return fmt.Errorf("failed to load renovate job: %w", err)
	}
	if listErr != nil {
		r.logger.Error(listErr, "failed to list RenovateProjects for webhook sync")
	}

	webhook := renovateJob.Spec.Webhook
	if webhook == nil || webhook.Sync == nil {
		return nil
	}
	// A job being deleted keeps no hooks: its cleanup may already have run, and
	// nothing would remove a hook created after it. Like a job with webhook
	// sync turned off, it only has hooks removed.
	keepHooks := webhook.Enabled && webhook.Sync.Enabled && renovateJob.DeletionTimestamp.IsZero()

	current := make([]string, 0, len(projectList.Items))
	for _, p := range projectList.Items {
		current = append(current, p.Spec.Project)
	}
	var desired, removed []string
	if keepHooks {
		desired = current
		removed = removedProjects
	} else {
		removed = append(current, removedProjects...)
	}
	if len(desired) == 0 && len(removed) == 0 {
		return nil
	}

	_, err = r.runWebhookSync(ctx, renovateJob, job, desired, removed, false)
	return err
}

func (r *renovateJobManager) RefreshWebhookAuth(ctx context.Context, effectiveJob *api.RenovateJob) error {
	var projectList api.RenovateProjectList
	if err := r.client.List(ctx, &projectList,
		client.InNamespace(effectiveJob.Namespace),
		client.MatchingLabels{api.LabelRenovateJob: effectiveJob.Name},
	); err != nil {
		return fmt.Errorf("failed to list RenovateProjects for webhook auth refresh: %w", err)
	}

	version, err := r.webhookAuthSecretVersion(ctx, effectiveJob)
	if err != nil {
		return err
	}
	if version == "" {
		// While sync or authentication is off, hooks may be removed or rewritten
		// without a token. Forgetting the recorded versions makes re-enabling
		// push the token again.
		var errs []error
		for i := range projectList.Items {
			p := &projectList.Items[i]
			if _, ok := p.Annotations[api.WebhookAuthSecretVersionAnnotationKey]; !ok {
				continue
			}
			if err := RemoveAnnotation(ctx, r.client, p, api.WebhookAuthSecretVersionAnnotationKey); err != nil {
				errs = append(errs, err)
			}
		}
		if len(errs) > 0 {
			return fmt.Errorf("failed to clear webhook auth secret versions: %w", errors.Join(errs...))
		}
		return nil
	}

	stale := make(map[string]*api.RenovateProject)
	desired := make([]string, 0)
	for i := range projectList.Items {
		p := &projectList.Items[i]
		if p.Annotations[api.WebhookAuthSecretVersionAnnotationKey] == version {
			continue
		}
		stale[p.Spec.Project] = p
		desired = append(desired, p.Spec.Project)
	}
	if len(desired) == 0 {
		return nil
	}

	jobId := RenovateJobIdentifier{Name: effectiveJob.Name, Namespace: effectiveJob.Namespace}
	failed, err := r.runWebhookSync(ctx, effectiveJob, jobId, desired, nil, true)
	if err != nil {
		return err
	}

	var errs []error
	for _, project := range desired {
		if pushErr, ok := failed[project]; ok {
			errs = append(errs, fmt.Errorf("%s: %w", project, pushErr))
			continue
		}
		if err := AddAnnotation(ctx, r.client, stale[project], api.WebhookAuthSecretVersionAnnotationKey, version); err != nil {
			// The push succeeded; it is merely repeated on the next call.
			errs = append(errs, fmt.Errorf("%s: %w", project, err))
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("webhook auth token not pushed to %d of %d projects: %w", len(errs), len(desired), errors.Join(errs...))
	}
	return nil
}

// webhookAuthSecretVersion returns "<uid>/<resourceVersion>" of the Secret
// referenced by spec.webhook.authentication.secretRef, or "" when the job has no
// webhook sync with authentication. The uid catches a Secret that was deleted
// and recreated under the same name; the resourceVersion catches any in-place
// update. A change unrelated to the token (e.g. a label) only costs one
// redundant push. Only metadata is used, so nothing derived from the token is
// recorded on the projects.
func (r *renovateJobManager) webhookAuthSecretVersion(ctx context.Context, effectiveJob *api.RenovateJob) (string, error) {
	webhook := effectiveJob.Spec.Webhook
	if webhook == nil || !webhook.Enabled || webhook.Sync == nil || !webhook.Sync.Enabled ||
		webhook.Authentication == nil || !webhook.Authentication.Enabled || webhook.Authentication.SecretRef == nil {
		return "", nil
	}

	secret := &corev1.Secret{}
	if err := r.client.Get(ctx, client.ObjectKey{
		Name:      webhook.Authentication.SecretRef.Name,
		Namespace: effectiveJob.Namespace,
	}, secret); err != nil {
		return "", fmt.Errorf("failed to get webhook auth secret %s: %w", webhook.Authentication.SecretRef.Name, err)
	}
	return string(secret.UID) + "/" + secret.ResourceVersion, nil
}

func (r *renovateJobManager) CleanupWebhooks(ctx context.Context, job RenovateJobIdentifier) error {
	renovateJob, err := r.loadEffectiveJob(ctx, job.Name, job.Namespace)
	var projectList api.RenovateProjectList
	var listErr error
	if err == nil {
		listErr = r.client.List(ctx, &projectList,
			client.InNamespace(job.Namespace),
			client.MatchingLabels{api.LabelRenovateJob: job.Name},
		)
	}
	if err != nil {
		return fmt.Errorf("failed to load renovate job: %w", err)
	}
	if listErr != nil {
		r.logger.Error(listErr, "failed to list RenovateProjects for webhook cleanup")
	}

	removed := make([]string, 0, len(projectList.Items))
	for _, p := range projectList.Items {
		removed = append(removed, p.Spec.Project)
	}
	if len(removed) == 0 {
		return nil
	}
	_, err = r.runWebhookSync(ctx, renovateJob, job, nil, removed, false)
	return err
}

// runWebhookSync builds the provider client and delivery URL, then runs one
// webhook sync cycle over the given project sets. The error covers setup only;
// per-project ensure failures are returned in the map (a regular sync fails
// open on them, a forced auth-token push records which projects to retry).
func (r *renovateJobManager) runWebhookSync(ctx context.Context, renovateJob *api.RenovateJob, job RenovateJobIdentifier, desired, removed []string, forceAuthToken bool) (map[string]error, error) {
	webhook := renovateJob.Spec.Webhook

	var gitProvider gitProviderClients.GitProviderClient
	var err error
	if webhook != nil && webhook.Sync != nil && webhook.Sync.SecretRef != nil {
		gitProvider, err = r.gitProviderClientFactory.NewClientWithTokenRef(ctx, renovateJob, webhook.Sync.SecretRef)
	} else {
		gitProvider, err = r.gitProviderClientFactory.NewClient(ctx, renovateJob)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to create git provider client: %w", err)
	}

	rawURL, err := webhookURLForJob(renovateJob)
	if err != nil {
		return nil, err
	}
	// Only writes are gated. For a removal the delivery URL is matching input, not
	// a destination, and refusing it would strand exactly the hook that a hostile
	// baseUrl created.
	if len(desired) > 0 {
		if err := r.policy.ValidateDestination(rawURL, "spec.webhook.baseUrl"); err != nil {
			metricStore.IncPolicyDenial(ctx, "destination")
			return nil, fmt.Errorf("refusing to write webhooks: %w", err)
		}
	}
	webhookURL, err := buildWebhookURL(rawURL, job)
	if err != nil {
		return nil, fmt.Errorf("failed to parse webhookURL: %w", err)
	}

	var authToken string
	if len(desired) > 0 && webhook != nil && webhook.Authentication != nil && webhook.Authentication.Enabled && webhook.Authentication.SecretRef != nil {
		tokens, err := r.getRenovateJobTokens(ctx, renovateJob)
		if err != nil {
			return nil, fmt.Errorf("failed to read webhook auth token: %w", err)
		}
		if len(tokens) > 0 {
			authToken = tokens[0]
		}
	}

	opts := webhookSync.Options{
		WebhookURL: webhookURL,
		AuthToken:  authToken,
		// Only a real token can be pushed; without auth the hooks have none.
		ForceAuthToken: forceAuthToken && authToken != "",
	}
	return webhookSync.Sync(ctx, r.logger.WithName("webhook-sync"), gitProvider, opts, desired, removed), nil
}

func webhookURLForJob(renovateJob *api.RenovateJob) (string, error) {
	baseURL := ""
	if renovateJob.Spec.Webhook != nil {
		baseURL = renovateJob.Spec.Webhook.BaseURL
	}
	if baseURL == "" {
		baseURL = config.GetValue("WEBHOOK_BASE_URL")
	}
	if baseURL == "" {
		return "", fmt.Errorf("webhook delivery URL is unknown: set spec.webhook.baseUrl on the RenovateJob, or expose the webhook via the chart's webhook.route/webhook.ingress (WEBHOOK_BASE_URL)")
	}
	platform, _ := utils.GetPlatformAndEndpoint(renovateJob.Spec.Provider)
	path, err := utils.WebhookEndpointPath(platform)
	if err != nil {
		return "", fmt.Errorf("failed to derive webhook URL: %w", err)
	}
	return strings.TrimSuffix(baseURL, "/") + path, nil
}

// buildWebhookURL appends the namespace/job query parameters that the webhook
// server uses to route incoming events to the right RenovateJob.
func buildWebhookURL(rawURL string, job RenovateJobIdentifier) (string, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	q := parsed.Query()
	q.Set("namespace", job.Namespace)
	q.Set("job", job.Name)
	parsed.RawQuery = q.Encode()
	return parsed.String(), nil
}

func (r *renovateJobManager) StreamLogsForProject(ctx context.Context, job RenovateJobIdentifier, project string) (io.ReadCloser, error) {
	rpName := utils.RenovateProjectCRDName(job.Name, project)
	var rp api.RenovateProject
	projectRunning := false
	if err := r.client.Get(ctx, client.ObjectKey{Name: rpName, Namespace: job.Namespace}, &rp); err == nil {
		projectRunning = rp.Status.Status == api.JobStatusRunning
	}

	executorJob, jobErr := GetJobByLabel(ctx, r.client, JobSelector{
		JobType:         ExecutorJobType,
		Namespace:       job.Namespace,
		RenovateJobName: job.Name,
		Project:         project,
	})

	if jobErr == nil {
		stream, err := r.logReader.StreamJobLogs(ctx, executorJob, projectRunning)
		if err == nil {
			return stream, nil
		}
		// Pod is gone — fall through to log store only if the job is not running.
		if projectRunning {
			return nil, fmt.Errorf("failed to get pod logs for running project: %w", err)
		}
	} else if projectRunning {
		return nil, fmt.Errorf("failed to get job for running project: %w", jobErr)
	}

	// Job or pod not available and project is not running — try the log store.
	if logs, ok := r.logStore.Get(job.Namespace, job.Name, project); ok {
		return io.NopCloser(strings.NewReader(logs)), nil
	}

	return nil, fmt.Errorf("logs not available: pod has been cleaned up and no cached logs found")
}

func (r *renovateJobManager) getRenovateJobTokens(ctx context.Context, job *api.RenovateJob) ([]string, error) {
	secret := &corev1.Secret{}
	err := r.client.Get(ctx, client.ObjectKey{
		Name:      job.Spec.Webhook.Authentication.SecretRef.Name,
		Namespace: job.Namespace,
	}, secret)
	if err != nil {
		if apierrors.IsNotFound(err) {
			metricStore.IncSecretResolutionError(ctx, "not_found")
		} else {
			metricStore.IncSecretResolutionError(ctx, "api_error")
		}
		return nil, err
	}

	if err := r.policy.ValidateReferencedSecret(secret); err != nil {
		metricStore.IncPolicyDenial(ctx, "secret_ref")
		return nil, err
	}

	authData, exists := secret.Data[job.Spec.Webhook.Authentication.SecretRef.Key]
	if !exists {
		metricStore.IncSecretResolutionError(ctx, "key_missing")
		return nil, fmt.Errorf("secret key %s not found in secret %s", job.Spec.Webhook.Authentication.SecretRef.Key, job.Spec.Webhook.Authentication.SecretRef.Name)
	}

	return parseWebhookTokens(string(authData)), nil
}

// parseWebhookTokens splits a comma-separated webhook secret into its tokens, dropping empty
// elements. An empty secret value or a stray comma ("tok,", ",tok", "a,,b") would otherwise yield
// an empty token, and an empty token is also an empty HMAC key that anyone can sign with, so it
// must never authenticate a request: a misconfigured secret has to fail closed.
func parseWebhookTokens(raw string) []string {
	var tokens []string
	for token := range strings.SplitSeq(raw, ",") {
		if token != "" {
			tokens = append(tokens, token)
		}
	}
	return tokens
}

// webhookTokenMatches reports whether token equals any configured token, in constant time per
// comparison. An empty token never matches.
func webhookTokenMatches(tokens []string, token string) bool {
	if token == "" {
		return false
	}
	matched := false
	for _, candidate := range tokens {
		if candidate != "" && subtle.ConstantTimeCompare([]byte(candidate), []byte(token)) == 1 {
			matched = true
		}
	}
	return matched
}

func (r *renovateJobManager) IsWebhookTokenValid(ctx context.Context, job RenovateJobIdentifier, token string) (bool, error) {
	renovateJob, err := r.loadEffectiveJob(ctx, job.Name, job.Namespace)
	if err != nil {
		return false, err
	}

	if renovateJob.Spec.Webhook == nil ||
		renovateJob.Spec.Webhook.Authentication == nil ||
		!renovateJob.Spec.Webhook.Authentication.Enabled {
		// Webhook authentication is not enabled
		return false, nil
	}
	tokens, err := r.getRenovateJobTokens(ctx, renovateJob)
	if err != nil {
		return false, err
	}
	return webhookTokenMatches(tokens, token), nil
}

func (r *renovateJobManager) IsWebhookSignatureValid(ctx context.Context, job RenovateJobIdentifier, signature string, body []byte) (bool, error) {
	renovateJob, err := r.loadEffectiveJob(ctx, job.Name, job.Namespace)
	if err != nil {
		return false, err
	}

	if renovateJob.Spec.Webhook == nil ||
		renovateJob.Spec.Webhook.Authentication == nil ||
		!renovateJob.Spec.Webhook.Authentication.Enabled {
		// Webhook authentication is not enabled
		return false, nil
	}

	tokens, err := r.getRenovateJobTokens(ctx, renovateJob)
	if err != nil {
		return false, err
	}
	for _, token := range tokens {
		if token == "" {
			// An empty HMAC key is public knowledge; never accept a signature made with it.
			continue
		}
		expectedSignature := computeHMAC256(body, token)

		if hmac.Equal([]byte(signature), []byte(expectedSignature)) {
			return true, nil
		}
	}

	return false, nil
}

// IsWebhookStandardSignatureValid validates a Standard Webhooks signature against the keys configured for
// the RenovateJob. Standard Webhooks (https://www.standardwebhooks.com/) is a vendor-neutral webhook
// signing scheme implemented by multiple providers — GitLab "signing tokens" among them — so this path is
// not GitLab-specific and works for any compliant sender. The signed content is "{msgID}.{timestamp}.{body}",
// keyed by the HMAC-SHA256 key decoded from each configured secret. The signature header is a space-separated
// list of "v1,<base64>" entries; a match against any entry for any configured key authenticates the request.
// The timestamp must be within standardWebhookTimestampTolerance of now to reject replayed requests.
func (r *renovateJobManager) IsWebhookStandardSignatureValid(ctx context.Context, job RenovateJobIdentifier, msgID, timestamp, signature string, body []byte) (bool, error) {
	renovateJob, err := r.loadEffectiveJob(ctx, job.Name, job.Namespace)
	if err != nil {
		return false, err
	}

	if renovateJob.Spec.Webhook == nil ||
		renovateJob.Spec.Webhook.Authentication == nil ||
		!renovateJob.Spec.Webhook.Authentication.Enabled {
		// Webhook authentication is not enabled
		return false, nil
	}

	if msgID == "" || signature == "" {
		return false, nil
	}
	if !isStandardWebhookTimestampFresh(timestamp, time.Now()) {
		r.logger.V(1).Info("rejecting webhook: signature timestamp outside tolerance", "namespace", job.Namespace, "name", job.Name, "timestamp", timestamp)
		return false, nil
	}

	tokens, err := r.getRenovateJobTokens(ctx, renovateJob)
	if err != nil {
		return false, err
	}

	signedContent := msgID + "." + timestamp + "." + string(body)
	for _, token := range tokens {
		key, ok := decodeStandardWebhookSigningKey(token)
		if !ok {
			continue
		}
		expected := computeStandardWebhookSignature(key, signedContent)
		if matchesAnyStandardWebhookSignature(signature, expected) {
			return true, nil
		}
	}

	return false, nil
}

func (r *renovateJobManager) CancelProjectJob(ctx context.Context, project string, job RenovateJobIdentifier) error {
	executorJob, err := GetJobByLabel(ctx, r.client, JobSelector{
		JobType:         ExecutorJobType,
		Namespace:       job.Namespace,
		Project:         project,
		RenovateJobName: job.Name,
	})
	if err == nil && executorJob != nil {
		if delErr := DeleteJob(ctx, r.client, executorJob); delErr != nil {
			return fmt.Errorf("failed to delete executor job: %w", delErr)
		}
	}

	return r.UpdateProjectStatus(ctx, project, job, &types.RenovateStatusUpdate{
		Status: api.JobStatusCancelled,
	})
}

func (r *renovateJobManager) SetAcceptedCondition(ctx context.Context, job RenovateJobIdentifier, accepted bool, reason string, message string) (bool, error) {
	status := v1.ConditionTrue
	if !accepted {
		status = v1.ConditionFalse
	}

	changed := false
	err := retry.RetryOnConflict(retry.DefaultRetry, func() error {
		renovateJob, err := loadRenovateJob(ctx, job.Name, job.Namespace, r.client)
		if err != nil {
			return err
		}

		condition := v1.Condition{
			Type:               api.ConditionAccepted,
			Status:             status,
			Reason:             reason,
			Message:            message,
			ObservedGeneration: renovateJob.Generation,
		}

		// The reconciler runs on a one-minute requeue, so writing unconditionally
		// would rewrite the status and bump resourceVersion on every tick forever.
		// SetStatusCondition reports whether anything actually changed.
		if !meta.SetStatusCondition(&renovateJob.Status.Conditions, condition) {
			changed = false
			return nil
		}
		if err := r.client.Status().Update(ctx, renovateJob); err != nil {
			return err
		}
		changed = true
		return nil
	})
	return changed, err
}

func (r *renovateJobManager) SetSuspend(ctx context.Context, job RenovateJobIdentifier, suspend bool) error {
	return retry.RetryOnConflict(retry.DefaultRetry, func() error {
		// The raw object: it is patched, so it must not carry an inherited spec.
		renovateJob, err := loadRenovateJob(ctx, job.Name, job.Namespace, r.client)
		if err != nil {
			return err
		}

		// An explicit value would pin the job against later changes to its
		// template, so write one only when inheriting gives the wrong state. A
		// template that cannot be resolved leaves the explicit value, which is safe
		// either way.
		want := &suspend
		if inherited, err := r.inheritedSuspend(ctx, renovateJob); err == nil && inherited == suspend {
			want = nil
		}
		if reflect.DeepEqual(renovateJob.Spec.Suspend, want) {
			return nil
		}

		// An optimistic-lock merge patch carries spec.suspend plus the resourceVersion
		// it was read at, so a concurrent spec change surfaces as a conflict here and
		// gets retried against a fresh read, instead of being silently overwritten.
		patch := client.MergeFromWithOptions(renovateJob.DeepCopy(), client.MergeFromWithOptimisticLock{})
		renovateJob.Spec.Suspend = want
		return r.client.Patch(ctx, renovateJob, patch)
	})
}

// inheritedSuspend is the suspend value the job would have with none of its own.
func (r *renovateJobManager) inheritedSuspend(ctx context.Context, job *api.RenovateJob) (bool, error) {
	bare := job.DeepCopy()
	bare.Spec.Suspend = nil
	effective, err := resolveEffectiveJob(ctx, bare, r.client)
	if err != nil {
		return false, err
	}
	return effective.Spec.GetSuspend(), nil
}

func computeHMAC256(message []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(message)
	expectedMAC := mac.Sum(nil)
	return "sha256=" + fmt.Sprintf("%x", expectedMAC)
}

// standardWebhookTimestampTolerance bounds how far a webhook-timestamp may drift from the current
// time before the request is rejected as a potential replay. Matches the Standard Webhooks default.
const standardWebhookTimestampTolerance = 5 * time.Minute

// decodeStandardWebhookSigningKey returns the raw HMAC key for a Standard Webhooks signing secret. The
// canonical form is "whsec_" + base64(key), as issued by Standard Webhooks senders (GitLab among them).
// A bare value is base64-decoded when possible, otherwise used verbatim as the key.
func decodeStandardWebhookSigningKey(secret string) ([]byte, bool) {
	if secret == "" {
		return nil, false
	}
	if rest, found := strings.CutPrefix(secret, "whsec_"); found {
		decoded, err := base64.StdEncoding.DecodeString(rest)
		if err != nil {
			return nil, false
		}
		return decoded, true
	}
	if decoded, err := base64.StdEncoding.DecodeString(secret); err == nil {
		return decoded, true
	}
	return []byte(secret), true
}

// computeStandardWebhookSignature returns the base64 HMAC-SHA256 of signedContent, without the
// "v1," version prefix.
func computeStandardWebhookSignature(key []byte, signedContent string) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(signedContent))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// matchesAnyStandardWebhookSignature reports whether expected (raw base64) matches any "v1" entry
// in a space-separated webhook-signature header value. Comparison is constant-time.
func matchesAnyStandardWebhookSignature(header, expected string) bool {
	for part := range strings.FieldsSeq(header) {
		version, sig, found := strings.Cut(part, ",")
		if !found || version != "v1" {
			continue
		}
		if hmac.Equal([]byte(sig), []byte(expected)) {
			return true
		}
	}
	return false
}

// isStandardWebhookTimestampFresh reports whether a unix-seconds timestamp is within the replay
// tolerance of now.
func isStandardWebhookTimestampFresh(timestamp string, now time.Time) bool {
	secs, err := strconv.ParseInt(strings.TrimSpace(timestamp), 10, 64)
	if err != nil {
		return false
	}
	delta := now.Sub(time.Unix(secs, 0))
	if delta < 0 {
		delta = -delta
	}
	return delta <= standardWebhookTimestampTolerance
}
