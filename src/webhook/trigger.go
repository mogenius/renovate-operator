package webhook

import (
	"context"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"

	api "renovate-operator/api/v1alpha1"
	"renovate-operator/internal/types"
	"renovate-operator/metricStore"
)

// Every provider endpoint that schedules a project run (pull request, issue,
// push and check suite events) goes through the same path: a
// provider-specific parser translates the delivery into a webhookEvent, and
// handleTrigger decides, finds the owning job, checks its trigger events and
// schedules the project.
// Parsers only translate platform payloads; every rule about which deliveries
// trigger a run lives in webhookEvent.ignoredReason.

// webhookEvent is a webhook delivery normalized across providers.
type webhookEvent struct {
	// project is the repository path, e.g. "org/repo".
	project string
	// event is the normalized event, e.g. pullRequest.merged. Unset when the
	// parser could not map the delivery (see unsupported).
	event triggerEvent
	// unsupported is why the parser could not map the delivery to an event,
	// e.g. an event type or action the operator does not handle.
	unsupported string

	// body is the pull request or issue description after the event.
	body string

	// ref is the full ref a push updated, e.g. "refs/heads/main".
	ref string
	// defaultBranch is the repository's default branch, e.g. "main".
	defaultBranch string
	// deleted is true when the push deleted the ref.
	deleted bool

	// headBranch is the branch a check suite ran on, e.g. "renovate/foo-1.x".
	headBranch string
	// conclusion is the outcome of a completed check suite, e.g. "success".
	conclusion string
}

// ignoredReason returns why the delivery does not trigger a run, or "" when
// it may (subject to the owning job's trigger events).
func (e webhookEvent) ignoredReason() string {
	switch {
	case e.unsupported != "":
		return e.unsupported
	case e.project == "":
		return "no repository in payload"
	case e.event.push != "":
		return e.pushIgnoredReason()
	case e.event.checkSuite != "":
		return e.checkSuiteIgnoredReason()
	case e.event.pullRequest != "":
		return e.pullRequestIgnoredReason()
	default:
		return e.issueIgnoredReason()
	}
}

// pushIgnoredReason: only a push to the default branch triggers. Pushes to
// other branches (including Renovate's own branches), tags and branch
// deletions are ignored.
func (e webhookEvent) pushIgnoredReason() string {
	if e.deleted {
		return "push deleted the ref"
	}
	if e.defaultBranch == "" || e.ref != "refs/heads/"+e.defaultBranch {
		return "push is not to the default branch"
	}
	return ""
}

// renovateBranchPrefix is Renovate's default branchPrefix.
const renovateBranchPrefix = "renovate/"

// checkSuiteIgnoredReason: only a green check suite on a Renovate branch
// triggers, so Renovate can automerge the branch whose CI just passed. Like
// Renovate, neutral and skipped count as green.
func (e webhookEvent) checkSuiteIgnoredReason() string {
	switch e.conclusion {
	case "success", "neutral", "skipped":
	default:
		return "check suite conclusion is not success, neutral or skipped"
	}
	if !strings.HasPrefix(e.headBranch, renovateBranchPrefix) {
		return "check suite is not on a renovate branch"
	}
	return ""
}

// pullRequestIgnoredReason: any merge triggers, since it may change what
// Renovate sees. Closing or reopening triggers for Renovate's own pull
// requests; an edit only when it ticked a Renovate checkbox.
func (e webhookEvent) pullRequestIgnoredReason() string {
	if e.event.pullRequest == api.PullRequestMerged {
		return ""
	}
	if e.body == "" {
		return "no description"
	}
	switch e.event.pullRequest {
	case api.PullRequestClosed, api.PullRequestReopened:
		if !isRenovateContent(e.body) {
			return "not a Renovate pull request"
		}
	default:
		if !verifyRenovateDescriptionChange(e.body) {
			return "not a valid renovate checkbox change"
		}
	}
	return ""
}

// issueIgnoredReason: an issue event triggers only for the Dependency
// Dashboard with a ticked Renovate checkbox.
func (e webhookEvent) issueIgnoredReason() string {
	if e.body == "" {
		return "no description"
	}
	if !verifyRenovateDescriptionChange(e.body) {
		return "not a valid renovate checkbox change"
	}
	return ""
}

// unsupportedEvent is a delivery the parser cannot map to an event.
func unsupportedEvent(project, reason string) webhookEvent {
	return webhookEvent{project: project, unsupported: reason}
}

// triggerParser decodes a delivery. event is the value of the provider's
// event header, "" for providers that name the event in the payload. An error
// means the body could not be decoded.
type triggerParser func(event string, body []byte) (webhookEvent, error)

// triggerEvent is a platform event normalized across providers, e.g.
// pullRequest/merged for a merged GitLab merge request.
type triggerEvent struct {
	pullRequest api.PullRequestTriggerEvent
	issue       api.IssueTriggerEvent
	push        api.PushTriggerEvent
	checkSuite  api.CheckSuiteTriggerEvent
}

func (e triggerEvent) String() string {
	switch {
	case e.pullRequest != "":
		return "pullRequest." + string(e.pullRequest)
	case e.push != "":
		return "push." + string(e.push)
	case e.checkSuite != "":
		return "checkSuite." + string(e.checkSuite)
	}
	return "issues." + string(e.issue)
}

// triggers reports whether ev triggers job, given its effective spec.
func (s *Server) triggers(job *api.RenovateJob, ev triggerEvent) bool {
	operatorWide := api.DefaultWebhookTriggerEvents()
	if s.triggerEvents != nil {
		operatorWide = *s.triggerEvents
	}
	allowed := job.Spec.Webhook.TriggerEvents(operatorWide)
	return (ev.pullRequest != "" && slices.Contains(allowed.PullRequest, ev.pullRequest)) ||
		(ev.issue != "" && slices.Contains(allowed.Issues, ev.issue)) ||
		(ev.push != "" && slices.Contains(allowed.Push, ev.push)) ||
		(ev.checkSuite != "" && slices.Contains(allowed.CheckSuite, ev.checkSuite))
}

// serveTrigger reads a delivery whose event is named by eventHeader (""
// when the payload names it) and hands it to handleTrigger.
func (s *Server) serveTrigger(w http.ResponseWriter, r *http.Request, provider, eventHeader string, parse triggerParser) {
	ctx := r.Context()

	var event string
	if eventHeader != "" {
		event = r.Header.Get(eventHeader)
		if event == "" {
			metricStore.IncWebhookRequest(ctx, provider, "rejected")
			s.writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing " + eventHeader + " header"})
			return
		}
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		metricStore.IncWebhookRequest(ctx, provider, "rejected")
		s.writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to read request body"})
		return
	}

	s.handleTrigger(ctx, w, r, provider, event, body, parse)
}

// handleTrigger schedules a run for the project of a delivery when the
// delivery is a trigger event and the job owning the project triggers on it.
func (s *Server) handleTrigger(ctx context.Context, w http.ResponseWriter, r *http.Request, provider, event string, body []byte, parse triggerParser) {
	ev, err := parse(event, body)
	if err != nil {
		metricStore.IncWebhookPayloadDecodeFailure(ctx, provider)
		metricStore.IncWebhookRequest(ctx, provider, "rejected")
		s.logger.Error(err, "failed to decode webhook payload. Not processing.", "provider", provider, "event", event)
		s.writeJSON(w, http.StatusBadRequest, map[string]string{"error": "failed to decode payload"})
		return
	}
	// Push and check suite subscriptions are often broader than the jobs
	// that opted in (e.g. a GitHub App delivering every repository's pushes),
	// so these events are resolved against opted-in jobs only and are not
	// answered as failures.
	optIn := ev.event.push != "" || ev.event.checkSuite != ""

	if reason := ev.ignoredReason(); reason != "" {
		s.ignore(ctx, w, provider, optIn, reason, "event", event, "repository", ev.project)
		return
	}

	namespace := r.URL.Query().Get("namespace")
	jobName := r.URL.Query().Get("job")

	// Only jobs whose spec.provider names this endpoint's provider are
	// candidates: a project path alone does not identify a repository across
	// platforms.
	jobs := providerJobs{jobLister: s.manager, provider: provider}
	if optIn {
		// Filtering after resolution, as for the other events, would drop a
		// push or check suite when a job that does not trigger on it owns
		// the same project as one that does.
		jobs.event = ev.event
		jobs.triggers = s.triggers
	}
	checker := buildAuthCheckerFromRequest(r, body, s.manager)
	jobId, job, err := FindAndAuthenticateJob(ctx, jobs, namespace, jobName, ev.project, checker)
	if optIn && errors.Is(err, ErrNoMatchingJob) {
		reason := "no renovate job that triggers on " + ev.event.String() + " owns the repository"
		s.ignore(ctx, w, provider, true, reason, "repository", ev.project)
		return
	}
	if err != nil {
		s.recordResolverAuthFailure(ctx, provider, err, signatureWasUsed(r))
		metricStore.IncWebhookRequest(ctx, provider, "rejected")
		s.logger.Info("webhook resolve failed", "provider", provider, "event", event, "project", ev.project, "error", err)
		s.handleResolverError(w, err)
		return
	}
	if !s.triggers(job, ev.event) {
		reason := "trigger event disabled: " + ev.event.String()
		s.ignore(ctx, w, provider, false, reason, "renovateJob", job.Name, "namespace", job.Namespace)
		return
	}

	s.logger.Info("received webhook event", "provider", provider, "event", ev.event.String(), "repository", ev.project, "priority", 1)
	err = s.manager.UpdateProjectStatus(ctx, ev.project, jobId, &types.RenovateStatusUpdate{
		Status:   api.JobStatusScheduled,
		Priority: 1,
	})
	if s.handleUpdateProjectStatusError(w, err, ev.project, jobId.Name, jobId.Namespace) {
		metricStore.IncWebhookRequest(ctx, provider, "rejected")
		return
	}

	metricStore.IncWebhookRequest(ctx, provider, "accepted")
	s.writeJSON(w, http.StatusAccepted, map[string]string{"message": "renovate job scheduled", "repository": ev.project})
}

// ignore answers a delivery that does not trigger a run. Ignored pushes and
// check suites are logged verbosely only: every push to any branch and every
// check suite reaches the endpoint.
func (s *Server) ignore(ctx context.Context, w http.ResponseWriter, provider string, quiet bool, reason string, keysAndValues ...any) {
	metricStore.IncWebhookRequest(ctx, provider, "ignored")
	logger := s.logger
	if quiet {
		logger = logger.V(1)
	}
	logger.Info("ignoring webhook event", append([]any{"provider", provider, "reason", reason}, keysAndValues...)...)
	s.writeJSON(w, http.StatusOK, map[string]string{"message": "event ignored", "reason": reason})
}

// pullRequestEvent normalizes a pull/merge request event; body is the
// description after the event.
func pullRequestEvent(project string, event api.PullRequestTriggerEvent, body string) webhookEvent {
	return webhookEvent{project: project, event: triggerEvent{pullRequest: event}, body: body}
}

// issueEvent normalizes an issue event; body is the description after the
// event.
func issueEvent(project string, event api.IssueTriggerEvent, body string) webhookEvent {
	return webhookEvent{project: project, event: triggerEvent{issue: event}, body: body}
}

// pushEvent normalizes a push to ref.
func pushEvent(project, ref, defaultBranch string, deleted bool) webhookEvent {
	return webhookEvent{
		project:       project,
		event:         triggerEvent{push: api.PushDefaultBranch},
		ref:           ref,
		defaultBranch: defaultBranch,
		deleted:       deleted,
	}
}

// checkSuiteEvent normalizes a completed check suite on headBranch.
func checkSuiteEvent(project, headBranch, conclusion string) webhookEvent {
	return webhookEvent{
		project:    project,
		event:      triggerEvent{checkSuite: api.CheckSuiteSucceeded},
		headBranch: headBranch,
		conclusion: conclusion,
	}
}

// isZeroSHA reports whether sha is the all-zero object id that GitLab, Gitea
// and Forgejo send as the "after" commit of a ref deletion.
func isZeroSHA(sha string) bool {
	return sha != "" && strings.Trim(sha, "0") == ""
}

// providerJobs narrows job resolution, before a job is picked, to jobs whose
// spec.provider is provider and, when triggers is set, that trigger on event.
type providerJobs struct {
	jobLister
	provider string
	event    triggerEvent
	triggers func(*api.RenovateJob, triggerEvent) bool
}

func (p providerJobs) ListEffectiveRenovateJobsFull(ctx context.Context) ([]api.RenovateJob, error) {
	jobs, err := p.jobLister.ListEffectiveRenovateJobsFull(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]api.RenovateJob, 0, len(jobs))
	for _, job := range jobs {
		if job.Spec.Provider.Is(p.provider) && (p.triggers == nil || p.triggers(&job, p.event)) {
			out = append(out, job)
		}
	}
	return out, nil
}
