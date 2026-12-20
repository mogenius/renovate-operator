package crdmanager

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	api "renovate-operator/api/v1alpha1"
	"renovate-operator/gitProviderClients"
	"renovate-operator/internal/policy"

	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

// recordingProvider notes which platform calls a sync cycle actually made, so a
// test can distinguish "refused before touching the platform" from "ran anyway".
type recordingProvider struct {
	mu      sync.Mutex
	listed  []string
	created []string
	deleted []string
	updated []string
	hooks   map[string][]gitProviderClients.Webhook
	// updateErr fails UpdateRepoWebhook for the given project.
	updateErr map[string]error
}

func (p *recordingProvider) GetRepositoryInfo(context.Context, string) (gitProviderClients.RepositoryInfo, error) {
	return gitProviderClients.RepositoryInfo{}, nil
}

func (p *recordingProvider) ListRepoWebhooks(_ context.Context, project string) ([]gitProviderClients.Webhook, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.listed = append(p.listed, project)
	return p.hooks[project], nil
}

func (p *recordingProvider) CreateRepoWebhook(_ context.Context, project string, opts gitProviderClients.CreateWebhookOptions) (*gitProviderClients.Webhook, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.created = append(p.created, project)
	return &gitProviderClients.Webhook{ID: "1", URL: opts.URL, Active: true, EventsUpToDate: true}, nil
}

func (p *recordingProvider) UpdateRepoWebhook(_ context.Context, project string, hookID string, opts gitProviderClients.CreateWebhookOptions) (*gitProviderClients.Webhook, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.updateErr[project]; err != nil {
		return nil, err
	}
	p.updated = append(p.updated, project)
	return &gitProviderClients.Webhook{ID: hookID, URL: opts.URL, Active: true, EventsUpToDate: true}, nil
}

func (p *recordingProvider) DeleteRepoWebhook(_ context.Context, project string, _ string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.deleted = append(p.deleted, project)
	return nil
}

type stubFactory struct {
	provider gitProviderClients.GitProviderClient
}

func (f stubFactory) NewClient(context.Context, *api.RenovateJob) (gitProviderClients.GitProviderClient, error) {
	return f.provider, nil
}

func (f stubFactory) NewClientWithTokenRef(context.Context, *api.RenovateJob, *api.RenovateSecretKeyReference) (gitProviderClients.GitProviderClient, error) {
	return f.provider, nil
}

func syncManager(t *testing.T, provider gitProviderClients.GitProviderClient, allowedHosts ...string) *renovateJobManager {
	t.Helper()
	return &renovateJobManager{
		gitProviderClientFactory: stubFactory{provider: provider},
		logger:                   logr.Discard(),
		policy:                   policy.Policy{AllowedHosts: allowedHosts},
	}
}

func TestRunWebhookSyncRefusesWritesToForeignBaseURL(t *testing.T) {
	setBaseURL(t, "")
	provider := &recordingProvider{hooks: map[string][]gitProviderClients.Webhook{}}
	mgr := syncManager(t, provider, "renovate.example.com")

	job := syncJob("forgejo")
	job.Spec.Webhook.BaseURL = "https://attacker.example.net"

	_, err := mgr.runWebhookSync(context.Background(), job, RenovateJobIdentifier{Name: "j", Namespace: "n"}, []string{"org/a"}, nil, false)
	if err == nil {
		t.Fatal("expected the sync to be refused for a non-allowlisted delivery host")
	}
	if !strings.Contains(err.Error(), "attacker.example.net") {
		t.Errorf("expected the denied host in the error, got: %v", err)
	}
	if len(provider.listed) != 0 || len(provider.created) != 0 {
		t.Errorf("expected no platform calls, listed=%v created=%v", provider.listed, provider.created)
	}
}

func TestRunWebhookSyncAllowsWritesToAllowlistedBaseURL(t *testing.T) {
	setBaseURL(t, "")
	provider := &recordingProvider{hooks: map[string][]gitProviderClients.Webhook{}}
	mgr := syncManager(t, provider, "renovate.example.com")

	job := syncJob("forgejo")
	job.Spec.Webhook.BaseURL = "https://renovate.example.com"

	if _, err := mgr.runWebhookSync(context.Background(), job, RenovateJobIdentifier{Name: "j", Namespace: "n"}, []string{"org/a"}, nil, false); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(provider.created) != 1 {
		t.Errorf("expected the hook to be created, created=%v", provider.created)
	}
}

// Removal must not be gated on the delivery host. A hook written under a hostile
// baseUrl is exactly the one that needs deleting, and its URL is matching input
// here rather than somewhere the operator sends anything.
func TestRunWebhookSyncStillRemovesHooksUnderForeignBaseURL(t *testing.T) {
	setBaseURL(t, "")
	deliveryURL := "https://attacker.example.net/webhook/v1/forgejo?job=j&namespace=n"
	provider := &recordingProvider{hooks: map[string][]gitProviderClients.Webhook{
		"org/a": {{ID: "7", URL: deliveryURL, Active: true, EventsUpToDate: true}},
	}}
	mgr := syncManager(t, provider, "renovate.example.com")

	job := syncJob("forgejo")
	job.Spec.Webhook.BaseURL = "https://attacker.example.net"

	if _, err := mgr.runWebhookSync(context.Background(), job, RenovateJobIdentifier{Name: "j", Namespace: "n"}, nil, []string{"org/a"}, false); err != nil {
		t.Fatalf("removal must not be blocked by the destination policy, got %v", err)
	}
	if len(provider.deleted) != 1 {
		t.Errorf("expected the orphaned hook to be deleted, deleted=%v", provider.deleted)
	}
}

// authJob is a RenovateJob whose webhook authentication token is read from an
// arbitrary secret key: the reference that needs the opt-in label.
func authJob(secretName, key string) *api.RenovateJob {
	job := syncJob("forgejo")
	job.Namespace = "default"
	job.Spec.Webhook.Authentication = &api.RenovateWebhookAuth{
		Enabled:   true,
		SecretRef: &api.RenovateSecretKeyReference{Name: secretName, Key: key},
	}
	return job
}

func tokenManager(t *testing.T, secret *corev1.Secret, p policy.Policy) *renovateJobManager {
	t.Helper()
	scheme := runtime.NewScheme()
	if err := api.AddToScheme(scheme); err != nil {
		t.Fatalf("failed to add api scheme: %v", err)
	}
	if err := clientgoscheme.AddToScheme(scheme); err != nil {
		t.Fatalf("failed to add core scheme: %v", err)
	}
	return &renovateJobManager{
		client: fake.NewClientBuilder().WithScheme(scheme).WithObjects(secret).Build(),
		logger: logr.Discard(),
		policy: p,
	}
}

func TestGetRenovateJobTokensRefusesUnlabeledSecret(t *testing.T) {
	secret := &corev1.Secret{
		Name: "db-credentials", Namespace: "default",
		Data: map[string][]byte{"password": []byte("s3cret")},
	}
	mgr := tokenManager(t, secret, policy.Policy{})

	_, err := mgr.getRenovateJobTokens(context.Background(), authJob("db-credentials", "password"))
	if err == nil {
		t.Fatal("expected an arbitrary secret key to be refused without the opt-in label")
	}
	if !strings.Contains(err.Error(), api.LabelAllowRef) {
		t.Errorf("expected the error to name the label to add, got: %v", err)
	}
	if strings.Contains(err.Error(), "s3cret") {
		t.Error("the error must not contain the secret value")
	}
}

func TestGetRenovateJobTokensReadsLabeledSecret(t *testing.T) {
	secret := &corev1.Secret{
		Name:      "webhook-auth",
		Namespace: "default",
		Labels:    map[string]string{api.LabelAllowRef: "true"},
		Data:      map[string][]byte{"token": []byte("first,second")},
	}
	mgr := tokenManager(t, secret, policy.Policy{})

	tokens, err := mgr.getRenovateJobTokens(context.Background(), authJob("webhook-auth", "token"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tokens) != 2 || tokens[0] != "first" || tokens[1] != "second" {
		t.Errorf("expected both comma-separated tokens, got %v", tokens)
	}
}

func TestRunWebhookSyncRefusesWritesToForeignEnvBaseURL(t *testing.T) {
	setBaseURL(t, "https://attacker.example.net")
	provider := &recordingProvider{hooks: map[string][]gitProviderClients.Webhook{}}
	mgr := syncManager(t, provider, "renovate.example.com")

	job := syncJob("forgejo")
	job.Spec.Webhook.BaseURL = ""

	if _, err := mgr.runWebhookSync(context.Background(), job, RenovateJobIdentifier{Name: "j", Namespace: "n"}, []string{"org/a"}, nil, false); err == nil {
		t.Fatal("expected a misconfigured WEBHOOK_BASE_URL to be refused too")
	}
	if len(provider.created) != 0 {
		t.Errorf("expected no hook creation, created=%v", provider.created)
	}
}

const refreshDeliveryURL = "https://renovate.example.com/webhook/v1/forgejo?job=j&namespace=default"

// refreshManager is a manager for job "j" in "default" with a readable webhook
// auth secret and the given projects, each with an up-to-date hook, so only a
// forced push touches them.
func refreshManager(t *testing.T, provider *recordingProvider, projects map[string]string) (*renovateJobManager, *api.RenovateJob, *corev1.Secret) {
	t.Helper()
	setBaseURL(t, "")
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "webhook-auth",
			Namespace: "default",
			UID:       "uid-1",
			Labels:    map[string]string{api.LabelAllowRef: "true"},
		},
		Data: map[string][]byte{"token": []byte("s3cret")},
	}
	mgr := tokenManager(t, secret, policy.Policy{AllowedHosts: []string{"renovate.example.com"}})
	mgr.gitProviderClientFactory = stubFactory{provider: provider}

	provider.hooks = map[string][]gitProviderClients.Webhook{}
	for project, recorded := range projects {
		rp := &api.RenovateProject{
			ObjectMeta: metav1.ObjectMeta{
				Name:      strings.ReplaceAll(project, "/", "-"),
				Namespace: "default",
				Labels:    map[string]string{api.LabelRenovateJob: "j"},
			},
			Spec: api.RenovateProjectSpec{Project: project},
		}
		if recorded != "" {
			rp.Annotations = map[string]string{api.WebhookAuthSecretVersionAnnotationKey: recorded}
		}
		if err := mgr.client.Create(context.Background(), rp); err != nil {
			t.Fatalf("failed to create project %s: %v", project, err)
		}
		provider.hooks[project] = []gitProviderClients.Webhook{{ID: project, URL: refreshDeliveryURL, Active: true, EventsUpToDate: true}}
	}

	job := authJob("webhook-auth", "token")
	job.Name = "j"
	job.Spec.Webhook.BaseURL = "https://renovate.example.com"
	return mgr, job, secret
}

func currentVersion(t *testing.T, mgr *renovateJobManager, job *api.RenovateJob) string {
	t.Helper()
	version, err := mgr.webhookAuthSecretVersion(context.Background(), job)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return version
}

func recordedVersions(t *testing.T, mgr *renovateJobManager) map[string]string {
	t.Helper()
	var list api.RenovateProjectList
	if err := mgr.client.List(context.Background(), &list); err != nil {
		t.Fatalf("failed to list projects: %v", err)
	}
	got := map[string]string{}
	for _, p := range list.Items {
		got[p.Spec.Project] = p.Annotations[api.WebhookAuthSecretVersionAnnotationKey]
	}
	return got
}

func TestWebhookAuthSecretVersionIsSecretMetadataOnly(t *testing.T) {
	mgr, job, _ := refreshManager(t, &recordingProvider{}, nil)

	version := currentVersion(t, mgr, job)
	if !strings.HasPrefix(version, "uid-1/") || version == "uid-1/" {
		t.Fatalf("expected uid/resourceVersion, got %q", version)
	}
	if strings.Contains(version, "s3cret") {
		t.Fatal("the version must not contain the secret value")
	}
}

// Only projects whose recorded version differs from the Secret's are pushed,
// including those that never recorded one (first sighting).
func TestRefreshWebhookAuthPushesOnlyStaleProjects(t *testing.T) {
	provider := &recordingProvider{}
	mgr, job, _ := refreshManager(t, provider, map[string]string{"org/a": "", "org/b": "uid-1/old"})
	// org/c already carries the current version.
	version := currentVersion(t, mgr, job)
	rp := &api.RenovateProject{
		ObjectMeta: metav1.ObjectMeta{
			Name: "org-c", Namespace: "default",
			Labels:      map[string]string{api.LabelRenovateJob: "j"},
			Annotations: map[string]string{api.WebhookAuthSecretVersionAnnotationKey: version},
		},
		Spec: api.RenovateProjectSpec{Project: "org/c"},
	}
	if err := mgr.client.Create(context.Background(), rp); err != nil {
		t.Fatalf("failed to create project: %v", err)
	}
	provider.hooks["org/c"] = []gitProviderClients.Webhook{{ID: "c", URL: refreshDeliveryURL, Active: true, EventsUpToDate: true}}

	if err := mgr.RefreshWebhookAuth(context.Background(), job); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	slices.Sort(provider.updated)
	if !slices.Equal(provider.updated, []string{"org/a", "org/b"}) {
		t.Fatalf("expected only the stale projects to be pushed, got %v", provider.updated)
	}
	for project, got := range recordedVersions(t, mgr) {
		if got != version {
			t.Errorf("expected %s to record %q, got %q", project, version, got)
		}
	}
}

// A project whose push failed keeps its old version and is the only one
// retried; the others are not pushed again.
func TestRefreshWebhookAuthRetriesOnlyFailedProjects(t *testing.T) {
	provider := &recordingProvider{updateErr: map[string]error{"org/b": fmt.Errorf("rate limited")}}
	mgr, job, _ := refreshManager(t, provider, map[string]string{"org/a": "", "org/b": ""})
	version := currentVersion(t, mgr, job)

	err := mgr.RefreshWebhookAuth(context.Background(), job)
	if err == nil || !strings.Contains(err.Error(), "org/b") {
		t.Fatalf("expected the failed push to org/b to be reported, got %v", err)
	}
	if got := recordedVersions(t, mgr); got["org/a"] != version || got["org/b"] != "" {
		t.Fatalf("expected only org/a to record the version, got %v", got)
	}

	provider.updateErr = nil
	provider.updated = nil
	if err := mgr.RefreshWebhookAuth(context.Background(), job); err != nil {
		t.Fatalf("unexpected error on retry: %v", err)
	}
	if !slices.Equal(provider.updated, []string{"org/b"}) {
		t.Fatalf("expected only org/b to be retried, got %v", provider.updated)
	}
}

// Rotating the Secret makes every project stale again.
func TestRefreshWebhookAuthRepushesAfterRotation(t *testing.T) {
	provider := &recordingProvider{}
	mgr, job, secret := refreshManager(t, provider, map[string]string{"org/a": "", "org/b": ""})
	if err := mgr.RefreshWebhookAuth(context.Background(), job); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	provider.updated = nil
	if err := mgr.RefreshWebhookAuth(context.Background(), job); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(provider.updated) != 0 {
		t.Fatalf("expected no push while the Secret is unchanged, got %v", provider.updated)
	}

	secret.Data["token"] = []byte("rotated")
	if err := mgr.client.Update(context.Background(), secret); err != nil {
		t.Fatalf("failed to rotate secret: %v", err)
	}
	if err := mgr.RefreshWebhookAuth(context.Background(), job); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	slices.Sort(provider.updated)
	if !slices.Equal(provider.updated, []string{"org/a", "org/b"}) {
		t.Fatalf("expected every project to be pushed after a rotation, got %v", provider.updated)
	}
}

// Without authentication nothing is pushed, and recorded versions are cleared
// so that re-enabling it pushes the token again.
func TestRefreshWebhookAuthClearsVersionsWithoutAuthentication(t *testing.T) {
	provider := &recordingProvider{}
	mgr, job, _ := refreshManager(t, provider, map[string]string{"org/a": "uid-1/old", "org/b": ""})
	job.Spec.Webhook.Authentication.Enabled = false

	if err := mgr.RefreshWebhookAuth(context.Background(), job); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(provider.listed) != 0 || len(provider.updated) != 0 {
		t.Fatalf("expected no platform calls, listed=%v updated=%v", provider.listed, provider.updated)
	}
	var list api.RenovateProjectList
	if err := mgr.client.List(context.Background(), &list); err != nil {
		t.Fatalf("failed to list projects: %v", err)
	}
	for _, p := range list.Items {
		if _, ok := p.Annotations[api.WebhookAuthSecretVersionAnnotationKey]; ok {
			t.Errorf("expected the recorded version on %s to be cleared", p.Spec.Project)
		}
	}
}

// A regular sync keeps failing open: drift is corrected on the next cycle, and
// the per-project failures are only informational.
func TestRunWebhookSyncRegularSyncFailsOpen(t *testing.T) {
	provider := &recordingProvider{updateErr: map[string]error{"org/a": fmt.Errorf("rate limited")}}
	mgr, job, _ := refreshManager(t, provider, map[string]string{"org/a": ""})
	provider.hooks["org/a"][0].Active = false

	failed, err := mgr.runWebhookSync(context.Background(), job, RenovateJobIdentifier{Name: "j", Namespace: "default"}, []string{"org/a"}, nil, false)
	if err != nil {
		t.Fatalf("a regular sync must fail open, got: %v", err)
	}
	if failed["org/a"] == nil {
		t.Fatalf("expected the failure to be reported per project, got %v", failed)
	}
}

// A discovery of a live job creates the missing hook and removes only the
// dropped project's. One of a job being deleted creates none and removes them
// all.
func TestSyncWebhooksOfADeletingJobOnlyRemovesHooks(t *testing.T) {
	for name, tt := range map[string]struct {
		deleting bool
		want     string
	}{
		"live job":          {false, "created [org/unhooked], deleted [org/gone]"},
		"job being deleted": {true, "created [], deleted [org/gone org/hooked]"},
	} {
		t.Run(name, func(t *testing.T) {
			provider := &recordingProvider{}
			mgr, job, _ := refreshManager(t, provider, map[string]string{"org/hooked": "", "org/unhooked": ""})
			delete(provider.hooks, "org/unhooked")
			provider.hooks["org/gone"] = []gitProviderClients.Webhook{{ID: "gone", URL: refreshDeliveryURL, Active: true, EventsUpToDate: true}}
			job.Finalizers = []string{api.FinalizerWebhookCleanup}
			if err := mgr.client.Create(context.Background(), job); err != nil {
				t.Fatalf("failed to create job: %v", err)
			}
			if tt.deleting {
				if err := mgr.client.Delete(context.Background(), job); err != nil {
					t.Fatalf("failed to delete job: %v", err)
				}
			}

			jobID := RenovateJobIdentifier{Name: job.Name, Namespace: job.Namespace}
			if err := mgr.SyncWebhooks(context.Background(), jobID, []string{"org/gone"}); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			slices.Sort(provider.created)
			slices.Sort(provider.deleted)
			if got := fmt.Sprintf("created %v, deleted %v", provider.created, provider.deleted); got != tt.want {
				t.Errorf("%s, want %s", got, tt.want)
			}
		})
	}
}
