package webhook

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	api "renovate-operator/api/v1alpha1"
	crdmanager "renovate-operator/internal/crdManager"
	"renovate-operator/internal/types"

	"github.com/go-logr/logr"
)

func TestTriggerEventSelection(t *testing.T) {
	editedOnly := &api.WebhookTriggerEvents{PullRequest: []api.PullRequestTriggerEvent{api.PullRequestEdited}}
	withMerged := &api.WebhookTriggerEvents{PullRequest: []api.PullRequestTriggerEvent{api.PullRequestMerged}}
	tests := []struct {
		name          string
		global        *api.WebhookTriggerEvents
		job           *api.WebhookTriggerEvents
		wantTriggered bool
	}{
		{"default: everything triggers", nil, nil, true},
		{"global drops merged", editedOnly, nil, false},
		{"job drops merged", nil, editedOnly, false},
		{"job selects nothing", nil, &api.WebhookTriggerEvents{}, false},
		{"job re-adds merged over global", editedOnly, withMerged, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			job := makeTestRenovateJob("renovate", "job1", "example/repo", "github")
			job.Spec.Webhook.TriggerOnEvent = tt.job

			triggered := false
			server := &Server{
				manager: &mockWebhookManager{
					listRenovateJobsFullFunc: func(ctx context.Context) ([]api.RenovateJob, error) {
						return []api.RenovateJob{job}, nil
					},
					updateProjectStatusFunc: func(ctx context.Context, project string, jobId crdmanager.RenovateJobIdentifier, status *types.RenovateStatusUpdate) error {
						triggered = true
						return nil
					},
				},
				logger:        logr.Discard(),
				triggerEvents: tt.global,
			}

			body, _ := json.Marshal(GitHubEvent{
				Action:      "closed",
				PullRequest: &GitHubPullRequest{Merged: true},
				Repository:  GitHubRepository{FullName: "example/repo"},
			})
			req := httptest.NewRequest(http.MethodPost, "/webhook/v1/github", bytes.NewReader(body))
			req.Header.Set("X-GitHub-Event", "pull_request")
			w := httptest.NewRecorder()
			server.githubWebhook(w, req)

			if triggered != tt.wantTriggered {
				t.Errorf("triggered = %v, want %v (status %d: %s)", triggered, tt.wantTriggered, w.Code, w.Body.String())
			}
		})
	}
}

// Platform endpoints only resolve jobs whose spec.provider names the
// platform, for every event; a job without a provider is never a candidate.
func TestTriggerRequiresMatchingProvider(t *testing.T) {
	tests := []struct {
		name          string
		provider      *api.RenovateProvider
		wantStatus    int
		wantTriggered bool
	}{
		{"matching provider", &api.RenovateProvider{Name: "GitHub"}, http.StatusAccepted, true},
		{"no provider", nil, http.StatusUnauthorized, false},
		{"other provider", &api.RenovateProvider{Name: "gitlab"}, http.StatusUnauthorized, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			job := makeTestRenovateJob("renovate", "job1", "example/repo", "")
			job.Spec.Provider = tt.provider

			triggered := false
			server := &Server{
				manager: &mockWebhookManager{
					listRenovateJobsFullFunc: func(ctx context.Context) ([]api.RenovateJob, error) {
						return []api.RenovateJob{job}, nil
					},
					updateProjectStatusFunc: func(ctx context.Context, project string, jobId crdmanager.RenovateJobIdentifier, status *types.RenovateStatusUpdate) error {
						triggered = true
						return nil
					},
				},
				logger: logr.Discard(),
			}

			body, _ := json.Marshal(GitHubEvent{
				Action:      "closed",
				PullRequest: &GitHubPullRequest{Merged: true},
				Repository:  GitHubRepository{FullName: "example/repo"},
			})
			req := httptest.NewRequest(http.MethodPost, "/webhook/v1/github", bytes.NewReader(body))
			req.Header.Set("X-GitHub-Event", "pull_request")
			w := httptest.NewRecorder()
			server.githubWebhook(w, req)

			if w.Code != tt.wantStatus || triggered != tt.wantTriggered {
				t.Errorf("got status %d, triggered %v; want %d, %v (%s)", w.Code, triggered, tt.wantStatus, tt.wantTriggered, w.Body.String())
			}
		})
	}
}

// Each provider's deliveries map onto the normalized names users configure.
func TestTriggerEventMapping(t *testing.T) {
	pr := &GitHubPullRequest{}
	merged := &GitHubPullRequest{Merged: true}
	issue := &GitHubIssue{}
	giteaPR := &GiteaPullRequest{}
	forgejoPR := &ForgejoPullRequest{}
	bitbucketPR := &BitbucketEvent{PullRequest: &BitbucketPullRequest{}}
	tests := []struct {
		got  webhookEvent
		want string
	}{
		{gitHubEvent(&GitHubEvent{Action: "closed", PullRequest: merged}), "pullRequest.merged"},
		{gitHubEvent(&GitHubEvent{Action: "closed", PullRequest: pr}), "pullRequest.closed"},
		{gitHubEvent(&GitHubEvent{Action: "edited", PullRequest: pr}), "pullRequest.edited"},
		// an edit after the merge still carries merged=true
		{gitHubEvent(&GitHubEvent{Action: "edited", PullRequest: merged}), "pullRequest.edited"},
		{gitHubEvent(&GitHubEvent{Action: "edited", Issue: issue}), "issues.edited"},
		{gitHubEvent(&GitHubEvent{Action: "closed", Issue: issue}), "issues.closed"},
		{checkSuiteEvent("org/repo", "renovate/x", "success"), "checkSuite.succeeded"},

		{gitLabEvent(&GitLabEvent{ObjectKind: "merge_request", ObjectAttributes: ObjectAttributes{Action: "merge"}}), "pullRequest.merged"},
		{gitLabEvent(&GitLabEvent{ObjectKind: "merge_request", ObjectAttributes: ObjectAttributes{Action: "update"}}), "pullRequest.edited"},
		{gitLabEvent(&GitLabEvent{ObjectKind: "issue", ObjectAttributes: ObjectAttributes{Action: "update"}}), "issues.edited"},
		{gitLabEvent(&GitLabEvent{ObjectKind: "push"}), "push.defaultBranch"},

		{giteaEvent("issues", &GiteaEvent{Action: "edited"}), "issues.edited"},
		{giteaEvent("pull_request", &GiteaEvent{Action: "closed", PullRequest: &GiteaPullRequest{Merged: true}}), "pullRequest.merged"},
		{giteaEvent("pull_request", &GiteaEvent{Action: "closed", PullRequest: giteaPR}), "pullRequest.closed"},
		{giteaEvent("pull_request", &GiteaEvent{Action: "reopened", PullRequest: giteaPR}), "pullRequest.reopened"},
		{giteaEvent("pull_request", &GiteaEvent{Action: "edited", PullRequest: giteaPR}), "pullRequest.edited"},
		{giteaEvent("pull_request", &GiteaEvent{Action: "edited", PullRequest: &GiteaPullRequest{Merged: true}}), "pullRequest.edited"},
		{giteaEvent("push", &GiteaEvent{}), "push.defaultBranch"},

		{forgejoEvent("issues", &ForgejoEvent{Action: "edited"}), "issues.edited"},
		{forgejoEvent("pull_request", &ForgejoEvent{Action: "closed", PullRequest: &ForgejoPullRequest{Merged: true}}), "pullRequest.merged"},
		{forgejoEvent("pull_request", &ForgejoEvent{Action: "reopened", PullRequest: forgejoPR}), "pullRequest.reopened"},
		{forgejoEvent("pull_request", &ForgejoEvent{Action: "edited", PullRequest: &ForgejoPullRequest{Merged: true}}), "pullRequest.edited"},
		{forgejoEvent("push", &ForgejoEvent{}), "push.defaultBranch"},

		{bitbucketEvent("pullrequest:fulfilled", bitbucketPR), "pullRequest.merged"},
		{bitbucketEvent("pullrequest:rejected", bitbucketPR), "pullRequest.closed"},
		{bitbucketEvent("pullrequest:updated", bitbucketPR), "pullRequest.edited"},
	}
	for _, tt := range tests {
		if tt.got.event.String() != tt.want {
			t.Errorf("got %s, want %s", tt.got.event, tt.want)
		}
	}
}

// The trigger rules apply to the normalized event, the same on every provider.
func TestWebhookEventIgnoredReason(t *testing.T) {
	const (
		checked   = "<!-- rebase-check -->\n- [x] rebase"
		unchecked = "<!-- rebase-check -->\n- [ ] rebase"
		foreign   = "fixes a typo\n- [x] done"
	)
	pr := func(e api.PullRequestTriggerEvent, body string) webhookEvent {
		return pullRequestEvent("org/repo", e, body)
	}
	issue := func(e api.IssueTriggerEvent, body string) webhookEvent { return issueEvent("org/repo", e, body) }
	tests := []struct {
		name string
		ev   webhookEvent
		want string
	}{
		{"unsupported delivery", unsupportedEvent("org/repo", "unsupported event type: release"), "unsupported event type: release"},
		{"no repository", webhookEvent{event: triggerEvent{pullRequest: api.PullRequestMerged}}, "no repository in payload"},

		{"any merge", pr(api.PullRequestMerged, ""), ""},
		{"edit with checked checkbox", pr(api.PullRequestEdited, checked), ""},
		{"edit without checked checkbox", pr(api.PullRequestEdited, unchecked), "not a valid renovate checkbox change"},
		{"edit of a foreign pull request", pr(api.PullRequestEdited, foreign), "not a valid renovate checkbox change"},
		{"edit without description", pr(api.PullRequestEdited, ""), "no description"},
		{"close of a Renovate pull request", pr(api.PullRequestClosed, unchecked), ""},
		{"close of a foreign pull request", pr(api.PullRequestClosed, foreign), "not a Renovate pull request"},
		{"reopen of a Renovate pull request", pr(api.PullRequestReopened, unchecked), ""},

		{"dashboard edit with checked checkbox", issue(api.IssueEdited, checked), ""},
		{"dashboard edit without checked checkbox", issue(api.IssueEdited, unchecked), "not a valid renovate checkbox change"},
		{"dashboard closed with checked checkbox", issue(api.IssueClosed, checked), ""},
		{"dashboard closed without checked checkbox", issue(api.IssueClosed, unchecked), "not a valid renovate checkbox change"},

		{"push to the default branch", pushEvent("org/repo", "refs/heads/main", "main", false), ""},
		{"push to another branch", pushEvent("org/repo", "refs/heads/renovate/x", "main", false), "push is not to the default branch"},
		{"push of a tag", pushEvent("org/repo", "refs/tags/main", "main", false), "push is not to the default branch"},
		{"branch deletion", pushEvent("org/repo", "refs/heads/main", "main", true), "push deleted the ref"},

		{"check suite succeeded on a renovate branch", checkSuiteEvent("org/repo", "renovate/x", "success"), ""},
		{"check suite neutral on a renovate branch", checkSuiteEvent("org/repo", "renovate/x", "neutral"), ""},
		{"check suite skipped on a renovate branch", checkSuiteEvent("org/repo", "renovate/x", "skipped"), ""},
		{"check suite failed on a renovate branch", checkSuiteEvent("org/repo", "renovate/x", "failure"), "check suite conclusion is not success, neutral or skipped"},
		{"check suite cancelled on a renovate branch", checkSuiteEvent("org/repo", "renovate/x", "cancelled"), "check suite conclusion is not success, neutral or skipped"},
		{"check suite timed out on a renovate branch", checkSuiteEvent("org/repo", "renovate/x", "timed_out"), "check suite conclusion is not success, neutral or skipped"},
		{"check suite needs action on a renovate branch", checkSuiteEvent("org/repo", "renovate/x", "action_required"), "check suite conclusion is not success, neutral or skipped"},
		{"check suite succeeded on another branch", checkSuiteEvent("org/repo", "main", "success"), "check suite is not on a renovate branch"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.ev.ignoredReason(); got != tt.want {
				t.Errorf("ignoredReason() = %q, want %q", got, tt.want)
			}
		})
	}
}
