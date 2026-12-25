package webhook

import (
	"context"
	"net/http"
	"testing"

	api "renovate-operator/api/v1alpha1"
)

func checkSuitePayload(action, headBranch, conclusion string) GitHubCheckSuiteEvent {
	return GitHubCheckSuiteEvent{
		Action:     action,
		CheckSuite: GitHubCheckSuite{HeadBranch: headBranch, Conclusion: conclusion},
		Repository: GitHubRepository{FullName: "example/repo"},
	}
}

func checkSuiteOptedInJob() api.RenovateJob {
	job := plainGitHubJob()
	job.Spec.Webhook.TriggerOnEvent = &api.WebhookTriggerEvents{CheckSuite: []api.CheckSuiteTriggerEvent{api.CheckSuiteSucceeded}}
	return job
}

func TestGitHubCheckSuiteEvent(t *testing.T) {
	withCheckSuite := &api.WebhookTriggerEvents{CheckSuite: []api.CheckSuiteTriggerEvent{api.CheckSuiteSucceeded}}
	gitlabJob := checkSuiteOptedInJob()
	gitlabJob.Spec.Provider = &api.RenovateProvider{Name: "gitlab"}

	tests := []struct {
		name          string
		operatorWide  *api.WebhookTriggerEvents
		job           api.RenovateJob
		payload       GitHubCheckSuiteEvent
		wantStatus    int
		wantScheduled bool
	}{
		{"success on a renovate branch schedules a run", nil, checkSuiteOptedInJob(), checkSuitePayload("completed", "renovate/foo-1.x", "success"), http.StatusAccepted, true},
		{"neutral on a renovate branch schedules a run", nil, checkSuiteOptedInJob(), checkSuitePayload("completed", "renovate/foo-1.x", "neutral"), http.StatusAccepted, true},
		{"skipped on a renovate branch schedules a run", nil, checkSuiteOptedInJob(), checkSuitePayload("completed", "renovate/foo-1.x", "skipped"), http.StatusAccepted, true},
		{"failure is ignored", nil, checkSuiteOptedInJob(), checkSuitePayload("completed", "renovate/foo-1.x", "failure"), http.StatusOK, false},
		{"cancelled is ignored", nil, checkSuiteOptedInJob(), checkSuitePayload("completed", "renovate/foo-1.x", "cancelled"), http.StatusOK, false},
		{"timed out is ignored", nil, checkSuiteOptedInJob(), checkSuitePayload("completed", "renovate/foo-1.x", "timed_out"), http.StatusOK, false},
		{"other branch is ignored", nil, checkSuiteOptedInJob(), checkSuitePayload("completed", "main", "success"), http.StatusOK, false},
		{"requested suite is ignored", nil, checkSuiteOptedInJob(), checkSuitePayload("requested", "renovate/foo-1.x", ""), http.StatusOK, false},
		{"job on the default events is ignored", nil, plainGitHubJob(), checkSuitePayload("completed", "renovate/foo-1.x", "success"), http.StatusOK, false},
		{"push-only job is ignored", nil, optedInJob(), checkSuitePayload("completed", "renovate/foo-1.x", "success"), http.StatusOK, false},
		{"non-GitHub job is ignored", nil, gitlabJob, checkSuitePayload("completed", "renovate/foo-1.x", "success"), http.StatusOK, false},
		{"operator-wide checkSuite schedules a job without a list", withCheckSuite, plainGitHubJob(), checkSuitePayload("completed", "renovate/foo-1.x", "success"), http.StatusAccepted, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var scheduled []string
			server := pushTestServer(tt.job, &scheduled)
			server.triggerEvents = tt.operatorWide
			w := postGitHubEvent(server, "check_suite", tt.payload)

			if w.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d: %s", tt.wantStatus, w.Code, w.Body.String())
			}
			want := []string{}
			if tt.wantScheduled {
				want = []string{"job1:example/repo"}
			}
			if len(scheduled) != len(want) || (len(want) == 1 && scheduled[0] != want[0]) {
				t.Errorf("expected scheduled=%v, got %v", tt.wantScheduled, scheduled)
			}
		})
	}
}

func TestGitHubCheckSuiteEventPrefersOptedInJob(t *testing.T) {
	plain := makeTestRenovateJob("renovate", "plain", "example/repo", "github")
	optedIn := checkSuiteOptedInJob()
	optedIn.Name = "opted-in"
	var scheduled []string
	server := pushTestServer(plain, &scheduled)
	server.manager.(*mockWebhookManager).listRenovateJobsFullFunc = func(ctx context.Context) ([]api.RenovateJob, error) {
		return []api.RenovateJob{plain, optedIn}, nil
	}

	w := postGitHubEvent(server, "check_suite", checkSuitePayload("completed", "renovate/foo-1.x", "success"))
	if w.Code != http.StatusAccepted || len(scheduled) != 1 || scheduled[0] != "opted-in:example/repo" {
		t.Errorf("expected only the opted-in job to be scheduled, got %d and %v", w.Code, scheduled)
	}
}
