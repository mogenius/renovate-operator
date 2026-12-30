# Webhook API — triggering Renovate runs

The Webhook API allows external systems (for example CI/CD pipelines, Git hooks, or automation tools)
to trigger Renovate runs managed by this operator. Use it to start a run for a specific project on demand.

Security note: treat the webhook endpoint as sensitive. Prefer HTTPS, restrict the ingress host,
and use authentication (bearer tokens) in production.

## Prerequisites

Ensure the webhook feature is enabled when installing the operator via Helm. Example values:

```yaml
webhook:
  enabled: true
  ingress:
    enabled: true
    host: webhook.example.com
    path: /webhook
```

Make sure the ingress host resolves and (ideally) serves TLS.

`webhook.ingress.path` and `webhook.route.path` set the path matched by the webhook
`Ingress`/`HTTPRoute`. Both default to `/`, which sends every path on the host to the
webhook server. Set them to `/webhook` (or your own prefix) to expose only the webhook
endpoints. The value is normalized: `webhook/` and `/webhook/` both become `/webhook`.

### Serving webhooks on the UI host

Instead of a separate webhook host, set `webhook.unifiedWebhookHost: true` to serve the webhook
endpoints from the UI server, reachable through the UI `ingress`/`route`:

```yaml
basePath: /renovate   # optional

webhook:
  enabled: true
  unifiedWebhookHost: true
```

The endpoints are then at `https://<ui-host><basePath>/webhook/v1/<provider>`
(e.g. `https://example.com/renovate/webhook/v1/github`). They are also still answered at
`/webhook/v1/<provider>` without the base path, for setups that route that path themselves.
In this mode no standalone webhook server runs, so `webhook.port`, `webhook.ingress` and
`webhook.route` are unused; the chart rejects enabling `webhook.ingress` or `webhook.route`
together with `unifiedWebhookHost`. The auto-derived `WEBHOOK_BASE_URL` includes the base path;
a `webhook.baseUrl` override must include it too.

## Enable the webhook on a RenovateJob

Add the `webhook` section to the `RenovateJob` spec to enable webhook-triggered runs for that job.

### Example: enable webhook (no authentication)

```yaml
apiVersion: renovate-operator.mogenius.com/v1alpha1
kind: RenovateJob
metadata:
  name: renovate-unsecure
  namespace: renovate-operator
spec:
  schedule: "0 * * * *"
  discoveryFilters:
    - "Group1/*"
  image: renovate/renovate:43.104.11
  secretRef: "renovate-secret"
  parallelism: 1
  webhook:
    enabled: true
```

Trigger a run for a specific project using curl (URL-encode the project path):

```sh
curl -X POST \
  "http://webhook.example.com/webhook/v1/schedule?project=yourOrg%2FyourProject"
```

The operator will find the RenovateJob that has this project in its status and schedule it.
You can also scope the lookup with optional `namespace` and `job` parameters:

```sh
curl -X POST \
  "http://webhook.example.com/webhook/v1/schedule?job=renovate-unsecure&namespace=renovate-operator&project=yourOrg%2FyourProject"
```

### Example: enable webhook with authentication

Create a secret containing a bearer token:

> [!IMPORTANT]
> If you want to create multiple tokens for one RenovateJob separate them using a `,`
> kubectl create secret generic -n renovate-operator renovate-api --from-literal=token=TOKEN1,TOKEN2

```sh
kubectl create secret generic -n renovate-operator renovate-api --from-literal=token=YOUR_TOKEN_HERE
```

Reference the secret in the `RenovateJob`:

```yaml
apiVersion: renovate-operator.mogenius.com/v1alpha1
kind: RenovateJob
metadata:
  name: renovate-secure
  namespace: renovate-operator
spec:
  schedule: "0 * * * *"
  discoveryFilters:
    - "Group1/*"
  image: renovate/renovate:43.104.11
  secretRef: "renovate-secret"
  parallelism: 1
  webhook:
    enabled: true
    authentication:
      enabled: true
      secretRef:
        name: renovate-api
        key: token
---
apiVersion: v1
kind: Secret
metadata:
  name: renovate-api
  namespace: renovate-operator
  labels:
    renovate-operator.mogenius.com/allow-ref: "true"
stringData:
  token: your-webhook-token
```

Call the webhook passing the token in the Authorization header:

```sh
curl -X POST \
  "https://webhook.example.com/webhook/v1/schedule?project=yourOrg%2FyourProject" \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

## Trigger every project of a job

Add `all=true` to schedule every project of one RenovateJob in a single call, the same way the
UI's "Trigger All" button does. A typical caller is the release pipeline of a shared library: once
the new version is published, it asks Renovate to look at every repository that may depend on it.

```sh
curl -X POST \
  "https://webhook.example.com/webhook/v1/schedule?all=true&job=renovate-secure&namespace=renovate-operator" \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

- `job` and `namespace` are required and name the RenovateJob exactly; `project` must not be set.
- The job must have webhook authentication enabled. On a job without it, the request is rejected
  with `401 Unauthorized`, so an unauthenticated endpoint cannot be used to start every run of a job.
- Every project that is not currently running is scheduled at the same priority as a single
  `/schedule` call. A project that is running is left alone, as it is for a single call; its next
  scheduled run picks up the change.
- A `200 OK` means the projects were queued. They start as the job's `parallelism` allows, and
  not at all while the job is suspended.
- On `500 Internal Server Error` some projects may already be queued. Repeating the request is safe.

## Job resolution

All webhook endpoints (`/schedule`, `/github`, `/gitlab`, `/forgejo`, `/gitea`) use the same resolution logic to find the target RenovateJob:

1. List all RenovateJobs with `webhook.enabled: true`.
2. For the platform endpoints (`/github`, `/gitlab`, `/forgejo`, `/gitea`, `/bitbucket`), keep only
   jobs whose `spec.provider.name` (possibly inherited from a template) is that platform.
   `/schedule` does not apply this filter.
3. Filter by `namespace` and `job` query parameters if provided.
4. Filter to jobs that have the incoming project in their discovered project list.
5. If authentication is enabled on a job, validate the request credential against it.
6. The first job that passes authentication (or has authentication disabled) is used.

`/schedule?all=true` does not search: it uses the job named by `namespace` and `job`, as described in
[Trigger every project of a job](#trigger-every-project-of-a-job).

If multiple jobs match, authentication is tried on each — the first to authenticate wins. If none authenticate, the request is rejected with `401 Unauthorized`. If the credential could not be checked against any of them, for example because the webhook secret could not be read, the request fails with `500 Internal Server Error` and is counted as a `secret_error`, not as a failed signature. If no job contains the project at all, the request is rejected with `404 Not Found`.

Providing `namespace` and `job` narrows the search and is useful when multiple RenovateJobs could own the same project.

## Run-again checkbox in the Dependency Dashboard

The GitHub, GitLab, Gitea and Forgejo webhooks schedule a run when a checkbox in the Dependency
Dashboard is ticked. Self-hosted Renovate does not add a "run again" checkbox to the dashboard on its
own, so add one through the dashboard footer. The `<!-- manual job -->` marker is what the webhook
recognises:

```yaml
apiVersion: renovate-operator.mogenius.com/v1alpha1
kind: RenovateJob
metadata:
  name: my-renovate-job
  namespace: renovate-operator
spec:
  # ... other configuration ...
  extraEnv:
    - name: RENOVATE_DEPENDENCY_DASHBOARD
      value: '{"footer": "- [ ] <!-- manual job -->Check this box to trigger a request for Renovate to run again on this repository"}'
```

Older Renovate versions read the footer from `RENOVATE_DEPENDENCY_DASHBOARD_FOOTER` instead. Newer
versions still accept it but log `env config has been migrated into dependencyDashboard` on every run.

## Choosing which events trigger a run

By default every supported pull request and issue event schedules a run; push and check suite
events are opt-in.
Events are grouped by kind; GitLab merge requests count as `pullRequest`:

| Event                   | Fires when                                                                                       | Platforms                         |
| ----------------------- | ------------------------------------------------------------------------------------------------ | --------------------------------- |
| `pullRequest: edited`   | a Renovate checkbox is ticked in the PR/MR description                                           | all                               |
| `pullRequest: merged`   | any PR/MR is merged                                                                              | all                               |
| `pullRequest: closed`   | a Renovate PR is closed without merging                                                          | GitHub, Gitea, Forgejo, Bitbucket |
| `pullRequest: reopened` | a Renovate PR is reopened                                                                        | Gitea, Forgejo                    |
| `issues: edited`        | a checkbox is ticked in the Dependency Dashboard                                                 | GitHub, GitLab, Gitea, Forgejo    |
| `issues: closed`        | the Dependency Dashboard is closed with a checkbox ticked                                        | GitHub                            |
| `push: defaultBranch`   | a commit is pushed to the repository's default branch (opt-in)                                   | GitHub, GitLab, Gitea, Forgejo    |
| `checkSuite: succeeded` | a check suite completes successfully on a Renovate branch (opt-in)                               | GitHub                            |

`push` and `checkSuite` are never part of the default, because selecting them also subscribes the
webhooks managed by [webhook sync](sync.md) to push or check suite events. See
[Push events](#push-events-opt-in) and [Check suite events](#check-suite-events-opt-in).

To change this for the whole operator, set the Helm value `webhook.triggerOnEvent` (environment
variable `WEBHOOK_TRIGGER_ON_EVENT`, as JSON). Left unset, every pull request and issue event
triggers, but no push or check suite event; `{}` turns off every platform event:

```yaml
webhook:
  triggerOnEvent:
    pullRequest:
      - edited
    issues:
      - edited
```

A RenovateJob (or template) can set its own list with `spec.webhook.triggerOnEvent`. When set, it
replaces the operator-wide list as a whole: a kind left out triggers on nothing, and
`triggerOnEvent: {}` turns off every platform event for the job. Calls to `/webhook/v1/schedule` are
not affected.

```yaml
spec:
  webhook:
    enabled: true
    triggerOnEvent:
      pullRequest:
        - edited
        - merged
      issues:
        - edited
```

Events filtered out this way are answered with `200 OK` and a reason such as
`"trigger event disabled: pullRequest.merged"`.

### Push events (opt-in)

A RenovateJob can also run Renovate for a project when a commit is pushed to the project's
default branch, for example a direct push that changes `renovate.json` or a dependency file. Merged
pull requests already trigger a run; this covers pushes that do not go through a pull request.
Supported on GitHub, GitLab, Gitea and Forgejo. Bitbucket Cloud push payloads do not name the
repository's default branch, so Bitbucket does not handle push events.

Select `push: defaultBranch` in the job's `triggerOnEvent` list, together with the other events the
job should keep:

```yaml
spec:
  webhook:
    enabled: true
    triggerOnEvent:
      pullRequest: [edited, merged, closed, reopened]
      issues: [edited, closed]
      push: [defaultBranch]
```

To enable it for every job that does not set its own list, add `push: [defaultBranch]` to the Helm
value `webhook.triggerOnEvent` instead.

When webhook sync is enabled, the operator adds push events to the webhooks it manages for a job
whose trigger events include `push`, and removes them again when they no longer do. For manually
configured webhooks, subscribe to push events yourself (see the platform pages).

Only pushes to the repository's default branch schedule a run. Pushes to other branches (including
Renovate's own `renovate/*` branches), tags, and branch deletions are ignored. Matching, the
`namespace` and `job` query parameters, and authentication work as for the checkbox events, but
only jobs whose trigger events include `push` are candidates. A push that
no such job owns is acknowledged with `200 OK`, so a subscription broader than the opted-in jobs
does not produce failed deliveries.

Merging a pull request into the default branch also pushes to it. With both `pullRequest: merged`
and `push: defaultBranch` selected, a merge delivers both events; they arrive together and usually
schedule a single run. When Renovate itself pushes to the default branch (for example with
`automergeType: branch`), that push triggers another run too.

### Check suite events (opt-in)

Renovate automerges a branch only during a run, once the branch's checks are green, and at most one
branch per target branch per run. Without a trigger, an update whose CI passes after a run waits for
the next scheduled run. With `checkSuite: succeeded` selected, a GitHub check suite that completes
successfully on a Renovate branch schedules a run, so Renovate can automerge the branch right away.
Supported on GitHub only.

```yaml
spec:
  webhook:
    enabled: true
    triggerOnEvent:
      pullRequest: [edited, merged, closed, reopened]
      issues: [edited, closed]
      checkSuite: [succeeded]
```

To enable it for every job that does not set its own list, add `checkSuite: [succeeded]` to the Helm
value `webhook.triggerOnEvent` instead.

Only `check_suite` deliveries with action `completed` and conclusion `success`, `neutral` or
`skipped` (the conclusions Renovate counts as green) whose head branch starts with `renovate/`,
Renovate's default `branchPrefix`, schedule a run. Other conclusions, other branches (including
Renovate branches with a custom `branchPrefix`) and `check_run` deliveries are ignored. CI that
reports commit statuses instead of checks does not trigger a run. The run itself still checks
whether every check on the branch is green, so a suite that completes while others are pending
costs a run that merges nothing. A project that is already scheduled stays scheduled, and a suite
that completes mid-run adds a single follow-up run.

When webhook sync is enabled, the operator adds check suite events to the webhooks it manages for a
job whose trigger events include `checkSuite`, and removes them again when they no longer do. As for
push events, only jobs whose trigger events include `checkSuite` are candidates, and a check suite no
such job owns is acknowledged with `200 OK`.

## Notes and best practices

- Prefer HTTPS for the webhook ingress and restrict access to trusted networks when possible.
- Use single-purpose tokens and rotate them periodically.
- The `project` parameter should be URL-encoded (for example `group/repo` becomes `group%2Frepo`).
- Projects must have been discovered at least once before webhooks can trigger them — the operator matches the incoming project name against the job's discovered project list.
- A trigger for a project that is already running is not lost: the project is queued again, at the trigger's priority, as soon as that run ends. This covers the merge events Renovate's own automerge sends while it is still running. Several triggers during one run add a single follow-up run, and cancelling the run drops it. A one-off run with its own options (custom base branch, dry run, debug) requested from the UI during a run is still ignored.
