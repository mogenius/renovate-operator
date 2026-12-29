package webhook

import (
	"encoding/json"
	"io"
	"net/http"
	"path"

	"renovate-operator/metricStore"
)

// harborEvent is the part of a Harbor webhook delivery (payload format "Default") the endpoint reads.
type harborEvent struct {
	Type      string `json:"type"`
	EventData struct {
		Repository struct {
			RepoFullName string `json:"repo_full_name"`
		} `json:"repository"`
	} `json:"event_data"`
}

// harborWebhook handles /harbor. A Harbor webhook policy fires for every repository of a
// registry project and names a registry repository, not a Git repository. So the policy URL
// names the project to run, as for /schedule, and optional repository patterns choose which
// pushes trigger it.
func (s *Server) harborWebhook(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	const provider = "harbor"

	query := r.URL.Query()
	project := query.Get("project")
	patterns := query["repository"]
	if project == "" {
		metricStore.IncWebhookRequest(ctx, provider, "rejected")
		s.writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing project query parameter"})
		return
	}
	for _, p := range patterns {
		if _, err := path.Match(p, ""); err != nil {
			metricStore.IncWebhookRequest(ctx, provider, "rejected")
			s.writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid repository pattern: " + p})
			return
		}
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		metricStore.IncWebhookRequest(ctx, provider, "rejected")
		s.writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to read request body"})
		return
	}
	var ev harborEvent
	if err := json.Unmarshal(body, &ev); err != nil {
		metricStore.IncWebhookPayloadDecodeFailure(ctx, provider)
		metricStore.IncWebhookRequest(ctx, provider, "rejected")
		s.writeJSON(w, http.StatusBadRequest, map[string]string{"error": "failed to decode payload"})
		return
	}

	repository := ev.EventData.Repository.RepoFullName
	if ev.Type != "PUSH_ARTIFACT" {
		s.ignore(ctx, w, provider, true, "not a push: "+ev.Type, "project", project, "repository", repository)
		return
	}
	if len(patterns) > 0 && !matchesAny(patterns, repository) {
		s.ignore(ctx, w, provider, true, "repository does not match: "+repository, "project", project)
		return
	}

	s.scheduleProject(ctx, w, r, provider, body, project, query.Get("namespace"), query.Get("job"))
}

// matchesAny reports whether name matches one of the path.Match patterns, which were validated
// before.
func matchesAny(patterns []string, name string) bool {
	for _, p := range patterns {
		if ok, _ := path.Match(p, name); ok {
			return true
		}
	}
	return false
}
