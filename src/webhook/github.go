package webhook

import (
	"encoding/json"
	"io"
	"net/http"

	api "renovate-operator/api/v1alpha1"
	"renovate-operator/metricStore"
)

type GitHubEvent struct {
	Action      string             `json:"action"`
	PullRequest *GitHubPullRequest `json:"pull_request,omitempty"`
	Issue       *GitHubIssue       `json:"issue,omitempty"`
	Repository  GitHubRepository   `json:"repository"`
}

type GitHubPullRequest struct {
	ID     int    `json:"id"`
	Merged bool   `json:"merged"`
	Number int    `json:"number"`
	Body   string `json:"body"`
}

type GitHubIssue struct {
	ID     int    `json:"id"`
	Number int    `json:"number"`
	Body   string `json:"body"`
}

type GitHubRepository struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	FullName string `json:"full_name"`
}

// GitHubPushEvent is the payload of a GitHub "push" webhook event.
type GitHubPushEvent struct {
	// Ref is the full ref that was pushed, e.g. "refs/heads/main".
	Ref string `json:"ref"`
	// Deleted is true when the push deleted the ref.
	Deleted    bool                 `json:"deleted"`
	Repository GitHubPushRepository `json:"repository"`
}

// GitHubPushRepository is the repository object of a push payload.
type GitHubPushRepository struct {
	FullName      string `json:"full_name"`
	DefaultBranch string `json:"default_branch"`
}

// GitHubCheckSuiteEvent is the payload of a GitHub "check_suite" webhook
// event.
type GitHubCheckSuiteEvent struct {
	Action     string           `json:"action"`
	CheckSuite GitHubCheckSuite `json:"check_suite"`
	Repository GitHubRepository `json:"repository"`
}

// GitHubCheckSuite is the check suite object of a check_suite payload.
type GitHubCheckSuite struct {
	// HeadBranch is the branch the suite ran on, e.g. "renovate/foo-1.x".
	HeadBranch string `json:"head_branch"`
	// Conclusion is set once the suite completed, e.g. "success".
	Conclusion string `json:"conclusion"`
}

func (s *Server) githubWebhook(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	const provider = "github"

	body, err := io.ReadAll(r.Body)
	if err != nil {
		metricStore.IncWebhookRequest(ctx, provider, "rejected")
		s.writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to read request body"})
		return
	}

	event := r.Header.Get("X-GitHub-Event")
	switch event {
	case "repository":
		s.githubRepositoryEvent(ctx, w, r, body)
		return
	case githubEventInstallation, githubEventInstallationRepositories:
		s.githubInstallationWebhook(w, r, body, event)
		return
	}
	s.handleTrigger(ctx, w, r, provider, event, body, parseGitHubTrigger)
}

// parseGitHubTrigger is the triggerParser for GitHub deliveries.
func parseGitHubTrigger(event string, body []byte) (webhookEvent, error) {
	if event == "push" {
		var payload GitHubPushEvent
		if err := json.Unmarshal(body, &payload); err != nil {
			return webhookEvent{}, err
		}
		return pushEvent(payload.Repository.FullName, payload.Ref, payload.Repository.DefaultBranch, payload.Deleted), nil
	}
	if event == "check_suite" {
		var payload GitHubCheckSuiteEvent
		if err := json.Unmarshal(body, &payload); err != nil {
			return webhookEvent{}, err
		}
		ev := checkSuiteEvent(payload.Repository.FullName, payload.CheckSuite.HeadBranch, payload.CheckSuite.Conclusion)
		if payload.Action != "completed" {
			// still a check suite event, so it is ignored as quietly as
			// the completed ones that do not trigger
			ev.unsupported = "check suite action is not completed"
		}
		return ev, nil
	}

	var payload GitHubEvent
	if err := json.Unmarshal(body, &payload); err != nil {
		return webhookEvent{}, err
	}
	return gitHubEvent(&payload), nil
}

// gitHubEvent translates a pull request or issue delivery.
func gitHubEvent(payload *GitHubEvent) webhookEvent {
	project := payload.Repository.FullName
	if payload.Action != "edited" && payload.Action != "closed" {
		return unsupportedEvent(project, "event action is not edited or closed")
	}
	closed := payload.Action == "closed"

	switch {
	case payload.PullRequest != nil:
		event := api.PullRequestEdited
		if closed {
			// later edits of a merged pull request carry merged=true too,
			// so only its close counts as the merge
			event = api.PullRequestClosed
			if payload.PullRequest.Merged {
				event = api.PullRequestMerged
			}
		}
		return pullRequestEvent(project, event, payload.PullRequest.Body)
	case payload.Issue != nil:
		event := api.IssueEdited
		if closed {
			event = api.IssueClosed
		}
		return issueEvent(project, event, payload.Issue.Body)
	default:
		return unsupportedEvent(project, "event is neither pull request nor issue")
	}
}
