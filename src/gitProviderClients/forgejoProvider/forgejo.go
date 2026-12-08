package forgejoProvider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	api "renovate-operator/api/v1alpha1"
	"renovate-operator/gitProviderClients"
	"renovate-operator/internal/telemetry"
	"slices"
	"strconv"
	"strings"
)

// ForgejoClient implements GitProviderClient for the Forgejo API.
type ForgejoClient struct {
	Endpoint   string
	Token      string
	HTTPClient *http.Client
	// TriggerEvents are the job's effective webhook trigger events. They
	// decide the subscription of operator-managed hooks.
	TriggerEvents api.WebhookTriggerEvents
}

func NewClient(endpoint, token string) *ForgejoClient {
	return &ForgejoClient{
		Endpoint:   endpoint,
		Token:      token,
		HTTPClient: &http.Client{Transport: telemetry.WrapTransport(http.DefaultTransport)},
	}
}

func (c *ForgejoClient) GetRepositoryInfo(ctx context.Context, project string) (gitProviderClients.RepositoryInfo, error) {
	// Forgejo API: GET /api/v1/repos/{owner}/{repo}

	//trim /api/v1 if it is included in the endpoint, to avoid double /api/v1 in the URL
	endpoint := strings.TrimSuffix(c.Endpoint, "/")
	endpoint = strings.TrimSuffix(endpoint, "/api/v1")

	url := fmt.Sprintf("%s/api/v1/repos/%s", endpoint, project)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return gitProviderClients.RepositoryInfo{}, err
	}
	req.Header.Set("Authorization", "token "+c.Token)
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return gitProviderClients.RepositoryInfo{}, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return gitProviderClients.RepositoryInfo{}, fmt.Errorf("forgejo API returned status %d for %s: %s", resp.StatusCode, project, string(body))
	}

	var repo struct {
		Fork bool `json:"fork"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&repo); err != nil {
		return gitProviderClients.RepositoryInfo{}, fmt.Errorf("failed to decode forgejo API response for %s: %w", project, err)
	}
	// Forgejo has no pending-deletion state.
	return gitProviderClients.RepositoryInfo{Fork: repo.Fork}, nil
}

func (c *ForgejoClient) doRequest(ctx context.Context, method, path string, body io.Reader) (*http.Response, error) {
	//trim /api/v1 if it is included in the endpoint, to avoid double /api/v1 in the URL
	endpoint := strings.TrimSuffix(c.Endpoint, "/")
	endpoint = strings.TrimSuffix(endpoint, "/api/v1")

	reqURL := endpoint + path
	req, err := http.NewRequestWithContext(ctx, method, reqURL, body)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Authorization", "token "+c.Token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return c.HTTPClient.Do(req)
}

// wire format of the Forgejo/Gitea hooks API
type forgejoHook struct {
	ID int64 `json:"id"`
	// Type is required on create; edits leave it empty (it cannot change).
	Type                string            `json:"type,omitempty"`
	Config              forgejoHookConfig `json:"config"`
	Events              []string          `json:"events"`
	AuthorizationHeader string            `json:"authorization_header,omitempty"`
	Active              bool              `json:"active"`
}

type forgejoHookConfig struct {
	URL         string `json:"url"`
	ContentType string `json:"content_type"`
}

// webhookEvents is the subscription for operator-managed hooks: just the base
// issue and pull request events, plus push when the job triggers on it. The
// aggregate names "issues"/"pull_request" would enable every sub-event
// (assign, label, milestone, comment, review, sync), which the operator never
// needs.
func (c *ForgejoClient) webhookEvents() []string {
	if c.pushEvents() {
		return []string{"issues_only", "pull_request_only", "push"}
	}
	return []string{"issues_only", "pull_request_only"}
}

// reportedEvents is how the hooks API reports the webhookEvents subscription
// back: the enabled base flags are listed as "issues"/"pull_request".
func (c *ForgejoClient) reportedEvents() []string {
	if c.pushEvents() {
		return []string{"issues", "pull_request", "push"}
	}
	return []string{"issues", "pull_request"}
}

func (c *ForgejoClient) pushEvents() bool {
	return slices.Contains(c.TriggerEvents.Push, api.PushDefaultBranch)
}

func (c *ForgejoClient) toWebhook(h forgejoHook) gitProviderClients.Webhook {
	return gitProviderClients.Webhook{
		ID:             strconv.FormatInt(h.ID, 10),
		URL:            h.Config.URL,
		Active:         h.Active,
		EventsUpToDate: eventsEqual(h.Events, c.reportedEvents()),
	}
}

// eventsEqual compares two event name lists as sets.
func eventsEqual(actual, expected []string) bool {
	if len(actual) != len(expected) {
		return false
	}
	set := make(map[string]struct{}, len(expected))
	for _, event := range expected {
		set[event] = struct{}{}
	}
	for _, event := range actual {
		if _, ok := set[event]; !ok {
			return false
		}
	}
	return true
}

func (c *ForgejoClient) ListRepoWebhooks(ctx context.Context, project string) ([]gitProviderClients.Webhook, error) {
	var allHooks []gitProviderClients.Webhook
	page := 1
	limit := 50

	for {
		path := fmt.Sprintf("/api/v1/repos/%s/hooks?limit=%d&page=%d", project, limit, page)
		resp, err := c.doRequest(ctx, http.MethodGet, path, nil)
		if err != nil {
			return nil, fmt.Errorf("listing webhooks: %w", err)
		}

		var hooks []forgejoHook
		if err := decodeResponse(resp, &hooks); err != nil {
			return nil, fmt.Errorf("listing webhooks: %w", err)
		}

		if len(hooks) == 0 {
			break
		}
		for _, hook := range hooks {
			allHooks = append(allHooks, c.toWebhook(hook))
		}
		if len(hooks) < limit {
			break
		}
		page++
	}

	return allHooks, nil
}

func (c *ForgejoClient) CreateRepoWebhook(ctx context.Context, project string, opts gitProviderClients.CreateWebhookOptions) (*gitProviderClients.Webhook, error) {
	payload := forgejoHook{
		Type: "forgejo",
		Config: forgejoHookConfig{
			URL:         opts.URL,
			ContentType: "json",
		},
		Events: c.webhookEvents(),
		Active: opts.Active,
	}
	if opts.AuthToken != "" {
		payload.AuthorizationHeader = "Bearer " + opts.AuthToken
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshalling webhook options: %w", err)
	}

	path := fmt.Sprintf("/api/v1/repos/%s/hooks", project)
	resp, err := c.doRequest(ctx, http.MethodPost, path, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("creating webhook: %w", err)
	}

	var hook forgejoHook
	if err := decodeResponse(resp, &hook); err != nil {
		return nil, fmt.Errorf("creating webhook: %w", err)
	}
	result := c.toWebhook(hook)
	return &result, nil
}

func (c *ForgejoClient) UpdateRepoWebhook(ctx context.Context, project string, hookID string, opts gitProviderClients.CreateWebhookOptions) (*gitProviderClients.Webhook, error) {
	payload := forgejoHook{
		Config: forgejoHookConfig{
			URL:         opts.URL,
			ContentType: "json",
		},
		Events: c.webhookEvents(),
		Active: opts.Active,
	}
	if opts.AuthToken != "" {
		payload.AuthorizationHeader = "Bearer " + opts.AuthToken
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshalling webhook options: %w", err)
	}

	path := fmt.Sprintf("/api/v1/repos/%s/hooks/%s", project, hookID)
	resp, err := c.doRequest(ctx, http.MethodPatch, path, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("updating webhook: %w", err)
	}

	var hook forgejoHook
	if err := decodeResponse(resp, &hook); err != nil {
		return nil, fmt.Errorf("updating webhook: %w", err)
	}
	result := c.toWebhook(hook)
	return &result, nil
}

func (c *ForgejoClient) DeleteRepoWebhook(ctx context.Context, project string, hookID string) error {
	path := fmt.Sprintf("/api/v1/repos/%s/hooks/%s", project, hookID)
	resp, err := c.doRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return fmt.Errorf("deleting webhook: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	// A missing webhook is the desired end state, so treat 404 as success.
	// Drain the body first so the connection can be reused (Forgejo returns JSON on 404).
	if resp.StatusCode == http.StatusNotFound {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil
	}
	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(body))
	}
	return nil
}

func decodeResponse(resp *http.Response, target any) error {
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(body))
	}

	return json.NewDecoder(resp.Body).Decode(target)
}
