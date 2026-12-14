# Annotation Triggers

Annotation triggers let you imperatively kick off actions on a `RenovateJob` or `RenovateProject` without waiting for the next scheduled cron run. Set an annotation on the resource and the operator picks it up on the next reconcile loop (within ~1 minute), executes the action, and removes the annotation — making each trigger a one-shot command.

Setting an annotation needs `patch` on the resource. With the chart's defaults, everyone bound to
the built-in `edit` or `admin` role in a namespace has it on both kinds there
(`rbac.aggregateToEdit`, see [Security](../security/security.md#1-restrict-who-can-write-renovatejobs)).

> **Why annotations instead of labels?**
> Kubernetes label values cannot contain slashes (`/`), which makes them incompatible with typical project names like `org/repo`. Annotations have no such restriction.

## RenovateJob triggers

| Annotation                                    | Value                   | Effect                                              |
| --------------------------------------------- | ----------------------- | --------------------------------------------------- |
| `renovate-operator.mogenius.com/discovery`    | `"true"`                | Starts a discovery run to refresh the project list  |
| `renovate-operator.mogenius.com/schedule-all` | `"true"`                | Sets all non-running projects to `Scheduled`        |
| `renovate-operator.mogenius.com/schedule`     | `"org/repo1,org/repo2"` | Sets the listed non-running projects to `Scheduled` |

Multiple triggers can be set simultaneously on a `RenovateJob` — the operator processes all of them in a single reconcile.

## RenovateProject triggers

| Annotation                                | Value    | Effect                                      |
| ----------------------------------------- | -------- | ------------------------------------------- |
| `renovate-operator.mogenius.com/schedule` | `"true"` | Sets this project to `Scheduled` immediately |

This is the per-project equivalent of the `schedule` trigger on `RenovateJob`. It is useful when you want to re-run Renovate for a single repository without affecting the rest of the projects under the same job.

## Schedule a single project immediately (RenovateProject)

Marks one specific project as `Scheduled` so the executor dispatches it on the next tick (within 10 seconds). The project must already exist as a `RenovateProject` resource (i.e. it has been discovered). If the project is currently `Running` the status update is still applied — the executor will pick it up after the running job completes.

```sh
kubectl annotate renovateproject <name> -n <namespace> \
  renovate-operator.mogenius.com/schedule=true
```

The annotation is removed once the status update succeeds. To find the `RenovateProject` name for a given repository:

```sh
kubectl get renovateproject -n <namespace> -l renovate-operator.mogenius.com/renovatejob=<job-name>
```

## Trigger a discovery run

Useful when you have added repositories to your Git platform and want the operator to pick them up immediately rather than waiting for the next scheduled cron run.

```sh
kubectl annotate renovatejob <name> -n <namespace> \
  renovate-operator.mogenius.com/discovery=true
```

The operator starts a discovery job, which runs Renovate in autodiscover mode and reconciles the resulting project list into the `RenovateJob` status. The annotation is removed once the job is created successfully. While the `RenovateJob` is [suspended](../operations/suspend.md), the annotation is left in place and the discovery runs once the job is resumed.

## Schedule all projects immediately

Marks every non-running project as `Scheduled` so the executor dispatches them on the next tick (within 10 seconds). Projects that are currently `Running` are left untouched.

```sh
kubectl annotate renovatejob <name> -n <namespace> \
  renovate-operator.mogenius.com/schedule-all=true
```

## Schedule specific projects

Marks a comma-separated list of projects as `Scheduled`. Only projects already present in the `RenovateJob` status are affected — projects not yet discovered are silently skipped. Projects that are currently `Running` are also skipped.

```sh
kubectl annotate renovatejob <name> -n <namespace> \
  "renovate-operator.mogenius.com/schedule=org/repo1,org/repo2"
```

Whitespace around commas is trimmed, so `"org/repo1, org/repo2"` works too.

## Webhook auth token rotation

The webhook auth token is write-only on the Git platform, so the operator cannot detect a rotated value by comparing hook configuration. Instead, each `RenovateProject` records the `uid` and `resourceVersion` of the Secret referenced by `spec.webhook.authentication.secretRef` as of the last successful push to its hook, in the `renovate-operator.mogenius.com/webhook-auth-secret-version` annotation. On every reconcile of the `RenovateJob`, the current token is pushed to the hook of each project whose recorded version differs from the Secret's, and the new version is recorded on the projects whose push succeeded. Only Secret metadata is stored, nothing derived from the token.

In practice this means rotating the secret is all you have to do:

```sh
kubectl patch secret <secret-name> -n <namespace> -p '{"stringData": {"token": "<new-token>"}}'
```

No annotation is needed. Within about a minute (the regular reconcile interval) the operator notices the change and re-applies the token to all hooks. Details:

- A project whose push fails keeps its old version and is retried on the next reconcile, without pushing to the other projects again.
- A project without a recorded version gets the token pushed once, so hooks created before this mechanism existed, or before authentication was turned on, are brought up to date. This includes newly discovered projects, whose freshly created hook receives one redundant update.
- Any other change to the Secret, such as a new label, also triggers a push; that is harmless.
- While webhook sync or authentication is disabled, the recorded versions are removed, so re-enabling pushes the token again.

The annotation is managed entirely by the operator — do not set or edit it yourself. Reading the secret only needs a plain `get`, so the chart's restricted Secret RBAC is sufficient.

## Combining triggers

All three can be set at once. The operator handles them in this order: discovery → schedule-all → schedule.

```sh
kubectl annotate renovatejob <name> -n <namespace> \
  renovate-operator.mogenius.com/discovery=true \
  renovate-operator.mogenius.com/schedule-all=true
```

This is useful when you want to refresh the project list **and** immediately queue everything that was already known.

## Overwriting an existing annotation

If you set the same trigger twice before the operator has processed the first one, use `--overwrite`:

```sh
kubectl annotate renovatejob <name> -n <namespace> \
  renovate-operator.mogenius.com/schedule-all=true \
  --overwrite
```

## Behaviour on failure

If an action fails (for example, a discovery job cannot be created because one is already running), the annotation is **not removed**. The operator logs the error and retries on the next reconcile (~1 minute). Once the action succeeds, the annotation is removed automatically.
