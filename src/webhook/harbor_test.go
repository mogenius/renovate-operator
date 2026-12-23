package webhook

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	api "renovate-operator/api/v1alpha1"
	crdmanager "renovate-operator/internal/crdManager"
	"renovate-operator/internal/types"

	"github.com/go-logr/logr"
	"github.com/gorilla/mux"
)

func harborPayload(eventType, repoFullName string) string {
	return `{"type":"` + eventType + `","occur_at":1766334000,"operator":"robot$ci","event_data":{` +
		`"resources":[{"digest":"sha256:0000","tag":"1.2.3","resource_url":"harbor.example.com/` + repoFullName + `:1.2.3"}],` +
		`"repository":{"name":"` + repoFullName[strings.Index(repoFullName, "/")+1:] + `","namespace":"apps","repo_full_name":"` + repoFullName + `","repo_type":"private"}}}`
}

func TestHarborWebhook(t *testing.T) {
	const token = "s3cret"
	const base = "/webhook/v1/harbor?job=job1&namespace=ns1&project=org%2Frepo"

	tests := []struct {
		name          string
		url           string
		body          string
		authorization string
		wantStatus    int
		wantScheduled bool
		wantIgnored   bool
	}{
		{
			name:          "push to a matching repository schedules the project",
			url:           base + "&repository=apps%2Fhelm%2F*",
			body:          harborPayload("PUSH_ARTIFACT", "apps/helm/web"),
			authorization: "Bearer " + token,
			wantStatus:    http.StatusOK,
			wantScheduled: true,
		},
		{
			name:          "push to another repository is ignored",
			url:           base + "&repository=apps%2Fhelm%2F*",
			body:          harborPayload("PUSH_ARTIFACT", "apps/web"),
			authorization: "Bearer " + token,
			wantStatus:    http.StatusOK,
			wantIgnored:   true,
		},
		{
			name:          "a later pattern can match",
			url:           base + "&repository=apps%2Fhelm%2F*&repository=apps%2Fweb",
			body:          harborPayload("PUSH_ARTIFACT", "apps/web"),
			authorization: "Bearer " + token,
			wantStatus:    http.StatusOK,
			wantScheduled: true,
		},
		{
			name:          "without a pattern every push schedules the project",
			url:           base,
			body:          harborPayload("PUSH_ARTIFACT", "apps/web"),
			authorization: "Bearer " + token,
			wantStatus:    http.StatusOK,
			wantScheduled: true,
		},
		{
			name:          "an event other than a push is ignored",
			url:           base,
			body:          harborPayload("DELETE_ARTIFACT", "apps/helm/web"),
			authorization: "Bearer " + token,
			wantStatus:    http.StatusOK,
			wantIgnored:   true,
		},
		{
			name:          "wrong token",
			url:           base,
			body:          harborPayload("PUSH_ARTIFACT", "apps/helm/web"),
			authorization: "Bearer wrong",
			wantStatus:    http.StatusUnauthorized,
		},
		{
			name:          "missing project",
			url:           "/webhook/v1/harbor?job=job1&namespace=ns1",
			body:          harborPayload("PUSH_ARTIFACT", "apps/helm/web"),
			authorization: "Bearer " + token,
			wantStatus:    http.StatusBadRequest,
		},
		{
			name:          "invalid pattern",
			url:           base + "&repository=apps%2F%5B",
			body:          harborPayload("PUSH_ARTIFACT", "apps/helm/web"),
			authorization: "Bearer " + token,
			wantStatus:    http.StatusBadRequest,
		},
		{
			name:          "payload that is not JSON",
			url:           base,
			body:          "not json",
			authorization: "Bearer " + token,
			wantStatus:    http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var scheduled []string
			mockManager := &mockWebhookManager{
				listRenovateJobsFullFunc: func(ctx context.Context) ([]api.RenovateJob, error) {
					return []api.RenovateJob{makeTestAuthRenovateJob("ns1", "job1")}, nil
				},
				isWebhookTokenValidFunc: func(ctx context.Context, job crdmanager.RenovateJobIdentifier, got string) (bool, error) {
					return got == token, nil
				},
				updateProjectStatusFunc: func(ctx context.Context, project string, jobId crdmanager.RenovateJobIdentifier, status *types.RenovateStatusUpdate) error {
					if status.Status != api.JobStatusScheduled {
						t.Errorf("expected status Scheduled, got %s", status.Status)
					}
					scheduled = append(scheduled, project)
					return nil
				},
			}
			router := mux.NewRouter()
			RegisterWebhookRoutes(router, &Server{manager: mockManager, logger: logr.Discard()})

			req := httptest.NewRequest(http.MethodPost, tt.url, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			if tt.authorization != "" {
				req.Header.Set("Authorization", tt.authorization)
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d: %s", tt.wantStatus, w.Code, w.Body.String())
			}
			if tt.wantScheduled != (len(scheduled) == 1 && scheduled[0] == "org/repo") {
				t.Errorf("expected scheduled=%v, got %v", tt.wantScheduled, scheduled)
			}
			if ignored := strings.Contains(w.Body.String(), "event ignored"); ignored != tt.wantIgnored {
				t.Errorf("expected ignored=%v, got body %s", tt.wantIgnored, w.Body.String())
			}
		})
	}
}
