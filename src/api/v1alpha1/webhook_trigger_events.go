package v1alpha1

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
)

// PullRequestTriggerEvent is a pull/merge request event that can trigger a
// Renovate run. Platforms that lack an event never send it.
// +kubebuilder:validation:Enum=edited;merged;closed;reopened
type PullRequestTriggerEvent string

const (
	// a Renovate checkbox was ticked in the description
	PullRequestEdited PullRequestTriggerEvent = "edited"
	// any pull/merge request was merged
	PullRequestMerged PullRequestTriggerEvent = "merged"
	// a Renovate pull/merge request was closed without merging
	PullRequestClosed PullRequestTriggerEvent = "closed"
	// a Renovate pull request was reopened (Gitea, Forgejo)
	PullRequestReopened PullRequestTriggerEvent = "reopened"
)

// IssueTriggerEvent is an issue (Dependency Dashboard) event that can trigger
// a Renovate run.
// +kubebuilder:validation:Enum=edited;closed
type IssueTriggerEvent string

const (
	// a checkbox was ticked in the Dependency Dashboard
	IssueEdited IssueTriggerEvent = "edited"
	// the Dependency Dashboard was closed with a checkbox ticked (GitHub)
	IssueClosed IssueTriggerEvent = "closed"
)

// PushTriggerEvent is a push event that can trigger a Renovate run (GitHub,
// GitLab, Gitea, Forgejo; Bitbucket push payloads lack the default branch).
// +kubebuilder:validation:Enum=defaultBranch
type PushTriggerEvent string

const (
	// a commit was pushed to the repository's default branch
	PushDefaultBranch PushTriggerEvent = "defaultBranch"
)

// CheckSuiteTriggerEvent is a CI check suite event that can trigger a
// Renovate run (GitHub).
// +kubebuilder:validation:Enum=succeeded
type CheckSuiteTriggerEvent string

const (
	// a check suite completed successfully on a Renovate branch
	CheckSuiteSucceeded CheckSuiteTriggerEvent = "succeeded"
)

// WebhookTriggerEvents selects the platform events that trigger a Renovate
// run. An omitted list triggers on none of its events.
type WebhookTriggerEvents struct {
	// +optional
	PullRequest []PullRequestTriggerEvent `json:"pullRequest,omitempty"`
	// +optional
	Issues []IssueTriggerEvent `json:"issues,omitempty"`
	// +optional
	Push []PushTriggerEvent `json:"push,omitempty"`
	// +optional
	CheckSuite []CheckSuiteTriggerEvent `json:"checkSuite,omitempty"`
}

var (
	allPullRequestTriggerEvents = []PullRequestTriggerEvent{PullRequestEdited, PullRequestMerged, PullRequestClosed, PullRequestReopened}
	allIssueTriggerEvents       = []IssueTriggerEvent{IssueEdited, IssueClosed}
	allPushTriggerEvents        = []PushTriggerEvent{PushDefaultBranch}
	allCheckSuiteTriggerEvents  = []CheckSuiteTriggerEvent{CheckSuiteSucceeded}
)

// DefaultWebhookTriggerEvents returns every pull request and issue event, the
// behavior before triggers became configurable. Push and check suite events
// are opt-in: webhook sync subscribes managed hooks to them only when they are
// selected, so a default including them would rewrite every existing hook on
// upgrade.
func DefaultWebhookTriggerEvents() WebhookTriggerEvents {
	return WebhookTriggerEvents{
		PullRequest: slices.Clone(allPullRequestTriggerEvents),
		Issues:      slices.Clone(allIssueTriggerEvents),
	}
}

// ParseWebhookTriggerEvents reads the WEBHOOK_TRIGGER_ON_EVENT value, a JSON
// object such as {"pullRequest":["edited"],"issues":["edited"]}. Empty means
// DefaultWebhookTriggerEvents.
func ParseWebhookTriggerEvents(value string) (WebhookTriggerEvents, error) {
	if value == "" {
		return DefaultWebhookTriggerEvents(), nil
	}
	// a pointer, so the JSON literal null is told apart from {}
	var events *WebhookTriggerEvents
	dec := json.NewDecoder(strings.NewReader(value))
	dec.DisallowUnknownFields()
	err := dec.Decode(&events)
	if err == nil && events == nil {
		err = errors.New("got null")
	}
	if err == nil && dec.Decode(&struct{}{}) != io.EOF {
		err = errors.New("unexpected data after the JSON object")
	}
	if err != nil {
		return WebhookTriggerEvents{}, fmt.Errorf(`expected a JSON object like {"pullRequest":["edited"],"issues":["edited"]}: %w`, err)
	}
	return *events, events.Validate()
}

// Validate rejects unknown event names. The CRD enforces the same through its
// enums; this covers the WEBHOOK_TRIGGER_ON_EVENT environment variable.
func (e WebhookTriggerEvents) Validate() error {
	for _, ev := range e.PullRequest {
		if !slices.Contains(allPullRequestTriggerEvents, ev) {
			return fmt.Errorf("unknown pullRequest event %q, expected one of %v", ev, allPullRequestTriggerEvents)
		}
	}
	for _, ev := range e.Issues {
		if !slices.Contains(allIssueTriggerEvents, ev) {
			return fmt.Errorf("unknown issues event %q, expected one of %v", ev, allIssueTriggerEvents)
		}
	}
	for _, ev := range e.Push {
		if !slices.Contains(allPushTriggerEvents, ev) {
			return fmt.Errorf("unknown push event %q, expected one of %v", ev, allPushTriggerEvents)
		}
	}
	for _, ev := range e.CheckSuite {
		if !slices.Contains(allCheckSuiteTriggerEvents, ev) {
			return fmt.Errorf("unknown checkSuite event %q, expected one of %v", ev, allCheckSuiteTriggerEvents)
		}
	}
	return nil
}

// TriggerEvents returns the events that trigger a run for a job with this
// webhook block: its own triggerOnEvent when set, otherwise operatorWide.
func (w *RenovateWebhook) TriggerEvents(operatorWide WebhookTriggerEvents) WebhookTriggerEvents {
	if w == nil || w.TriggerOnEvent == nil {
		return operatorWide
	}
	return *w.TriggerOnEvent
}
