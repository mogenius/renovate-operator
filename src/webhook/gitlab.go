package webhook

import (
	"encoding/json"
	"net/http"

	api "renovate-operator/api/v1alpha1"
)

type GitLabEvent struct {
	ObjectKind       string           `json:"object_kind"`
	EventType        string           `json:"event_type"`
	Project          Project          `json:"project"`
	ObjectAttributes ObjectAttributes `json:"object_attributes"`
	Changes          Changes          `json:"changes"`
	// Ref and After are set on push events (object_kind "push"); After is
	// all zeros when the push deleted the branch.
	Ref   string `json:"ref"`
	After string `json:"after"`
}

type Project struct {
	ID                int    `json:"id"`
	Name              string `json:"name"`
	Namespace         string `json:"namespace"`
	PathWithNamespace string `json:"path_with_namespace"`
	DefaultBranch     string `json:"default_branch"`
}

type ObjectAttributes struct {
	ID     int    `json:"id"`
	Action string `json:"action"`
}

type Changes struct {
	Description ChangeDescription `json:"description"`
}

type ChangeDescription struct {
	Previous string `json:"previous"`
	Current  string `json:"current"`
}

func (s *Server) gitLabWebhook(w http.ResponseWriter, r *http.Request) {
	s.serveTrigger(w, r, "gitlab", "", parseGitLabTrigger)
}

// parseGitLabTrigger is the triggerParser for GitLab deliveries. GitLab names
// the event in the payload (object_kind), so the header value is unused.
func parseGitLabTrigger(_ string, body []byte) (webhookEvent, error) {
	var payload GitLabEvent
	if err := json.Unmarshal(body, &payload); err != nil {
		return webhookEvent{}, err
	}
	return gitLabEvent(&payload), nil
}

// gitLabEvent translates a delivery by its object_kind.
func gitLabEvent(payload *GitLabEvent) webhookEvent {
	project := payload.Project.PathWithNamespace
	action := payload.ObjectAttributes.Action
	switch payload.ObjectKind {
	case "push":
		return pushEvent(project, payload.Ref, payload.Project.DefaultBranch, isZeroSHA(payload.After))

	case "merge_request":
		if action == "merge" {
			return pullRequestEvent(project, api.PullRequestMerged, "")
		}
		if action != "update" {
			return unsupportedEvent(project, "event action is not update")
		}
		return pullRequestEvent(project, api.PullRequestEdited, payload.Changes.Description.Current)

	case "issue":
		if action != "update" {
			return unsupportedEvent(project, "event action is not update")
		}
		return issueEvent(project, api.IssueEdited, payload.Changes.Description.Current)

	default:
		return unsupportedEvent(project, "object kind is not merge_request, issue or push")
	}
}
