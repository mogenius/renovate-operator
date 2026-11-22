package crdmanager

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"testing"

	api "renovate-operator/api/v1alpha1"
	gitProviderClientFactory "renovate-operator/gitProviderClients/factory"
	"renovate-operator/internal/policy"

	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

// A sync cycle through the real factory writes the push event to managed GitHub
// hooks only while the job's effective trigger events include push.
func TestRunWebhookSyncSubscribesPushOnlyWhenItTriggers(t *testing.T) {
	setBaseURL(t, "https://renovate.example.com")

	var written []string
	github := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte("[]"))
			return
		}
		var hook struct {
			Events []string `json:"events"`
		}
		_ = json.NewDecoder(r.Body).Decode(&hook)
		written = hook.Events
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":1}`))
	}))
	defer github.Close()
	githubURL, _ := url.Parse(github.URL)

	scheme := runtime.NewScheme()
	if err := clientgoscheme.AddToScheme(scheme); err != nil {
		t.Fatalf("failed to add core scheme: %v", err)
	}
	secret := &corev1.Secret{
		Name: "renovate-secret", Namespace: "n",
		Data: map[string][]byte{"RENOVATE_TOKEN": []byte("token")},
	}
	p := policy.Policy{AllowedHosts: []string{"renovate.example.com", githubURL.Hostname()}}
	k8s := fake.NewClientBuilder().WithScheme(scheme).WithObjects(secret).Build()

	withPush := api.WebhookTriggerEvents{Push: []api.PushTriggerEvent{api.PushDefaultBranch}}
	withoutPush := api.WebhookTriggerEvents{Issues: []api.IssueTriggerEvent{api.IssueEdited}}
	tests := []struct {
		name         string
		operatorWide api.WebhookTriggerEvents
		job          *api.WebhookTriggerEvents
		wantEvents   []string
	}{
		{"default leaves push out", api.DefaultWebhookTriggerEvents(), nil, []string{"issues", "pull_request"}},
		{"job selects push", api.DefaultWebhookTriggerEvents(), &withPush, []string{"issues", "pull_request", "push"}},
		{"operator-wide push applies to a job without a list", withPush, nil, []string{"issues", "pull_request", "push"}},
		{"job list without push overrides operator-wide push", withPush, &withoutPush, []string{"issues", "pull_request"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mgr := &renovateJobManager{
				gitProviderClientFactory: gitProviderClientFactory.NewGitProviderClientFactory(k8s, p, tt.operatorWide),
				logger:                   logr.Discard(),
				policy:                   p,
			}
			job := syncJob("github")
			job.Namespace = "n"
			job.Spec.SecretRef = "renovate-secret"
			job.Spec.Provider.Endpoint = github.URL
			job.Spec.Webhook.TriggerOnEvent = tt.job

			written = nil
			if _, err := mgr.runWebhookSync(context.Background(), job, RenovateJobIdentifier{Name: "j", Namespace: "n"}, []string{"org/a"}, nil, false); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			slices.Sort(written)
			if !slices.Equal(written, tt.wantEvents) {
				t.Errorf("expected events %v, got %v", tt.wantEvents, written)
			}
		})
	}
}
