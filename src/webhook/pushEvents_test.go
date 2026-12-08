package webhook

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	api "renovate-operator/api/v1alpha1"
)

const zeroSHA = "0000000000000000000000000000000000000000"

// postPush delivers a push for example/repo (default branch main) to the
// endpoint of provider, in that platform's payload format.
func postPush(server *Server, provider, ref, after string) *httptest.ResponseRecorder {
	var payload map[string]any
	var header, value string
	var handler http.HandlerFunc
	switch provider {
	case "gitlab":
		payload = map[string]any{
			"object_kind": "push",
			"ref":         ref,
			"after":       after,
			"project":     map[string]any{"path_with_namespace": "example/repo", "default_branch": "main"},
		}
		header, value, handler = "X-Gitlab-Event", "Push Hook", server.gitLabWebhook
	case "gitea", "forgejo":
		payload = map[string]any{
			"ref":        ref,
			"after":      after,
			"repository": map[string]any{"full_name": "example/repo", "default_branch": "main"},
		}
		header, value, handler = "X-Gitea-Event", "push", server.giteaWebhook
		if provider == "forgejo" {
			header, handler = "X-Forgejo-Event", server.forgejoWebhook
		}
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/webhook/v1/"+provider, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(header, value)
	w := httptest.NewRecorder()
	handler(w, req)
	return w
}

func providerJob(provider string, push bool) api.RenovateJob {
	job := makeTestRenovateJob("renovate", "job1", "example/repo")
	job.Spec.Provider = &api.RenovateProvider{Name: provider}
	if push {
		job.Spec.Webhook.TriggerOnEvent = &api.WebhookTriggerEvents{Push: []api.PushTriggerEvent{api.PushDefaultBranch}}
	}
	return job
}

func TestPushEventOtherProviders(t *testing.T) {
	const after = "1111111111111111111111111111111111111111"
	for _, provider := range []string{"gitlab", "gitea", "forgejo"} {
		tests := []struct {
			name          string
			job           api.RenovateJob
			ref, after    string
			wantStatus    int
			wantScheduled bool
		}{
			{"default branch schedules a run", providerJob(provider, true), "refs/heads/main", after, http.StatusAccepted, true},
			{"other branch is ignored", providerJob(provider, true), "refs/heads/renovate/foo-1.x", after, http.StatusOK, false},
			{"tag is ignored", providerJob(provider, true), "refs/tags/main", after, http.StatusOK, false},
			{"branch deletion is ignored", providerJob(provider, true), "refs/heads/main", zeroSHA, http.StatusOK, false},
			{"job on the default events is ignored", providerJob(provider, false), "refs/heads/main", after, http.StatusOK, false},
			{"job of another provider is ignored", providerJob("github", true), "refs/heads/main", after, http.StatusOK, false},
		}
		for _, tt := range tests {
			t.Run(provider+"/"+tt.name, func(t *testing.T) {
				var scheduled []string
				server := pushTestServer(tt.job, &scheduled)
				w := postPush(server, provider, tt.ref, tt.after)

				if w.Code != tt.wantStatus {
					t.Errorf("expected status %d, got %d: %s", tt.wantStatus, w.Code, w.Body.String())
				}
				if got := len(scheduled) == 1; got != tt.wantScheduled || len(scheduled) > 1 {
					t.Errorf("expected scheduled=%v, got %v", tt.wantScheduled, scheduled)
				}
			})
		}
	}
}

func TestIsZeroSHA(t *testing.T) {
	for sha, want := range map[string]bool{
		zeroSHA: true,
		"0000000000000000000000000000000000000000000000000000000000000000": true,
		"": false,
		"1111111111111111111111111111111111111111": false,
	} {
		if got := isZeroSHA(sha); got != want {
			t.Errorf("isZeroSHA(%q) = %v, want %v", sha, got, want)
		}
	}
}
