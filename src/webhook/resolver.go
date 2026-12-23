package webhook

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	api "renovate-operator/api/v1alpha1"
	crdmanager "renovate-operator/internal/crdManager"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
)

// ErrNoMatchingJob is returned when no RenovateJob matches the namespace/job/project filters.
var ErrNoMatchingJob = errors.New("no matching renovate job found")

// ErrAuthenticationFailed is returned when candidates were found but none passed authentication.
var ErrAuthenticationFailed = errors.New("authentication failed")

// ErrCredentialCheckFailed is returned when no candidate could be checked, e.g. because its
// webhook secret could not be read. A definite mismatch on any candidate is ErrAuthenticationFailed.
var ErrCredentialCheckFailed = errors.New("credential check failed")

// AuthChecker validates a credential against a specific RenovateJob.
type AuthChecker func(ctx context.Context, jobId crdmanager.RenovateJobIdentifier) (bool, error)

type jobLister interface {
	// Effective specs: a job's webhook block may be inherited from a template.
	ListEffectiveRenovateJobsFull(ctx context.Context) ([]api.RenovateJob, error)
	GetProjectsForRenovateJob(ctx context.Context, job crdmanager.RenovateJobIdentifier) ([]crdmanager.RenovateProjectStatus, error)
}

type credentialValidator interface {
	IsWebhookTokenValid(ctx context.Context, job crdmanager.RenovateJobIdentifier, token string) (bool, error)
	IsWebhookSignatureValid(ctx context.Context, job crdmanager.RenovateJobIdentifier, signature string, body []byte) (bool, error)
	IsWebhookStandardSignatureValid(ctx context.Context, job crdmanager.RenovateJobIdentifier, msgID, timestamp, signature string, body []byte) (bool, error)
}

// FindAndAuthenticateJob discovers which RenovateJob owns project and authenticates the request.
//
// namespace and jobName are optional filters; pass empty string to skip each filter.
// The function lists all RenovateJobs, applies filters, then tries to authenticate against each
// candidate: jobs with authentication disabled pass automatically; jobs with authentication enabled
// require checker to return true. Returns the first authenticated candidate and its effective spec
// (the stored spec if its templateRef can't be resolved).
//
// Returns ErrNoMatchingJob when no job matches the filters, ErrAuthenticationFailed when
// candidates exist but none pass authentication, ErrCredentialCheckFailed when every check errored.
func FindAndAuthenticateJob(
	ctx context.Context,
	manager jobLister,
	namespace string,
	jobName string,
	project string,
	checker AuthChecker,
) (crdmanager.RenovateJobIdentifier, *api.RenovateJob, error) {
	jobs, err := manager.ListEffectiveRenovateJobsFull(ctx)
	if err != nil {
		return crdmanager.RenovateJobIdentifier{}, nil, err
	}

	candidates := filterCandidates(ctx, manager, jobs, namespace, jobName, project)
	if len(candidates) == 0 {
		return crdmanager.RenovateJobIdentifier{}, nil, ErrNoMatchingJob
	}

	var checkErrs []error
	mismatched := false
	for i := range candidates {
		job := candidates[i]
		id := crdmanager.RenovateJobIdentifier{Name: job.Name, Namespace: job.Namespace}

		if job.Spec.Webhook.Authentication == nil || !job.Spec.Webhook.Authentication.Enabled {
			return id, &job, nil
		}
		if checker == nil {
			continue
		}
		ok, err := checker(ctx, id)
		if err != nil {
			checkErrs = append(checkErrs, fmt.Errorf("%s/%s: %w", id.Namespace, id.Name, err))
			continue
		}
		if !ok {
			mismatched = true
			continue
		}
		return id, &job, nil
	}

	return crdmanager.RenovateJobIdentifier{}, nil, authFailure(checkErrs, mismatched)
}

// authFailure builds the error for a request no candidate authenticated. The check errors
// are wrapped either way so their cause reaches the log.
func authFailure(checkErrs []error, mismatched bool) error {
	if len(checkErrs) == 0 {
		return ErrAuthenticationFailed
	}
	sentinel := ErrCredentialCheckFailed
	if mismatched {
		sentinel = ErrAuthenticationFailed
	}
	return fmt.Errorf("%w: %w", sentinel, errors.Join(checkErrs...))
}

type jobGetter interface {
	// Effective spec: a job's webhook block may be inherited from a template.
	GetRenovateJob(ctx context.Context, name string, namespace string) (*api.RenovateJob, error)
}

// AuthenticateJobForAllProjects authenticates a request against the RenovateJob
// namespace/jobName, looked up exactly. Its webhook must be enabled and, unlike
// FindAndAuthenticateJob, must have authentication enabled, since one request reaches every
// project of the job. Returns ErrNoMatchingJob, ErrAuthenticationFailed or ErrCredentialCheckFailed.
func AuthenticateJobForAllProjects(
	ctx context.Context,
	manager jobGetter,
	namespace string,
	jobName string,
	checker AuthChecker,
) (crdmanager.RenovateJobIdentifier, error) {
	job, err := manager.GetRenovateJob(ctx, jobName, namespace)
	if apierrors.IsNotFound(err) {
		return crdmanager.RenovateJobIdentifier{}, ErrNoMatchingJob
	}
	if err != nil {
		return crdmanager.RenovateJobIdentifier{}, err
	}
	if job.Spec.Webhook == nil || !job.Spec.Webhook.Enabled {
		return crdmanager.RenovateJobIdentifier{}, ErrNoMatchingJob
	}
	if job.Spec.Webhook.Authentication == nil || !job.Spec.Webhook.Authentication.Enabled {
		return crdmanager.RenovateJobIdentifier{}, fmt.Errorf("%w: %s/%s has webhook authentication disabled", ErrAuthenticationFailed, namespace, jobName)
	}
	if checker == nil {
		return crdmanager.RenovateJobIdentifier{}, ErrAuthenticationFailed
	}

	id := crdmanager.RenovateJobIdentifier{Name: jobName, Namespace: namespace}
	ok, err := checker(ctx, id)
	if err != nil {
		return crdmanager.RenovateJobIdentifier{}, fmt.Errorf("%w: %s/%s: %w", ErrCredentialCheckFailed, namespace, jobName, err)
	}
	if !ok {
		return crdmanager.RenovateJobIdentifier{}, ErrAuthenticationFailed
	}
	return id, nil
}

func filterCandidates(ctx context.Context, manager jobLister, jobs []api.RenovateJob, namespace, jobName, project string) []api.RenovateJob {
	out := make([]api.RenovateJob, 0, len(jobs))
	for _, job := range jobs {
		if namespace != "" && job.Namespace != namespace {
			continue
		}
		if jobName != "" && job.Name != jobName {
			continue
		}
		if job.Spec.Webhook == nil || !job.Spec.Webhook.Enabled {
			continue
		}
		jobId := crdmanager.RenovateJobIdentifier{Name: job.Name, Namespace: job.Namespace}
		projects, err := manager.GetProjectsForRenovateJob(ctx, jobId)
		if err != nil || !hasProjectInList(projects, project) {
			continue
		}
		out = append(out, job)
	}
	return out
}

func hasProjectInList(projects []crdmanager.RenovateProjectStatus, project string) bool {
	for _, p := range projects {
		if p.Name == project {
			return true
		}
	}
	return false
}

// signatureWasUsed reports whether an HMAC signature header was the credential that
// buildAuthCheckerFromRequest would actually use for this request. It mirrors that
// function's precedence: a bearer/X-Gitlab-Token token takes priority over a
// signature header, so a signature is only "used" when no token header is present.
// This lets callers attribute an authentication failure to a signature mismatch.
func signatureWasUsed(r *http.Request) bool {
	if r.Header.Get("Authorization") != "" || r.Header.Get("X-Gitlab-Token") != "" {
		return false
	}
	return r.Header.Get("X-Hub-Signature-256") != "" || r.Header.Get("X-Forgejo-Signature") != ""
}

// buildAuthCheckerFromRequest extracts auth credentials from request headers and returns
// an AuthChecker that validates them against a RenovateJob. Returns nil if no credential is present.
func buildAuthCheckerFromRequest(r *http.Request, body []byte, manager credentialValidator) AuthChecker {
	// Standard Webhooks signature (https://www.standardwebhooks.com/) — a vendor-neutral scheme used by
	// GitLab signing tokens among others; prefer the cryptographic signature when present.
	if sig := r.Header.Get("Webhook-Signature"); sig != "" {
		msgID := r.Header.Get("Webhook-Id")
		timestamp := r.Header.Get("Webhook-Timestamp")
		b := body
		return func(ctx context.Context, jobId crdmanager.RenovateJobIdentifier) (bool, error) {
			return manager.IsWebhookStandardSignatureValid(ctx, jobId, msgID, timestamp, sig, b)
		}
	}

	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		authHeader = r.Header.Get("X-Gitlab-Token")
	}
	if authHeader != "" {
		token := authHeader
		if strings.HasPrefix(authHeader, "Bearer ") {
			parts := strings.SplitN(authHeader, " ", 2)
			// Trim only the ASCII whitespace HTTP allows around a value: strings.TrimSpace would also strip
			// Unicode whitespace and turn "Bearer <U+00A0>" into an empty token.
			token = strings.Trim(parts[1], " \t")
		}
		t := token
		return func(ctx context.Context, jobId crdmanager.RenovateJobIdentifier) (bool, error) {
			return manager.IsWebhookTokenValid(ctx, jobId, t)
		}
	}

	signature := r.Header.Get("X-Hub-Signature-256")
	if signature == "" {
		// Bitbucket signs with sha256 but sends the WebSub-style header name
		signature = r.Header.Get("X-Hub-Signature")
	}
	if signature == "" {
		signature = r.Header.Get("X-Forgejo-Signature")
	}
	if signature == "" {
		signature = r.Header.Get("X-Gitea-Signature")
	}
	if signature != "" {
		sig := signature
		b := body
		return func(ctx context.Context, jobId crdmanager.RenovateJobIdentifier) (bool, error) {
			return manager.IsWebhookSignatureValid(ctx, jobId, sig, b)
		}
	}

	return nil
}
