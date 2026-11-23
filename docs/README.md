# Documentation

- [Getting Started](./getting-started.md) — install the operator and run your first RenovateJob

## Platforms

Platform-specific credential and provider setup.

| Guide                                                     |                                                                    |
| --------------------------------------------------------- | ------------------------------------------------------------------ |
| [GitHub — PAT](./platforms/github-pat.md)                 | Personal access token setup                                        |
| [GitHub — App (Native)](./platforms/github-app-native.md) | GitHub App with built-in token management                          |
| [GitHub — App (ESO)](./platforms/github-app-eso.md)       | GitHub App with External Secrets Operator                          |
| [GitHub — App (Every Installation)](./platforms/github-app-installation-set.md) | One RenovateJob per installation of a GitHub App |
| [GitHub — App Setup](./platforms/github-app-setup.md)     | Creating a GitHub App                                              |
| [GitLab](./platforms/gitlab.md)                           | PAT-based setup                                                    |
| [Other platforms](./platforms/generic.md)                 | Azure DevOps, Bitbucket, Gitea, Forgejo, and others via `extraEnv` |

## Configuration

RenovateJob and Operator Settings to customize your experience.

| Guide                                                       |                                                             |
| ----------------------------------------------------------- | ----------------------------------------------------------- |
| [Autodiscovery](./configuration/autodiscovery.md)             | Filters, topics, fork and pending-deletion exclusion        |
| [Shared Templates](./configuration/shared-templates.md)       | Inherit common RenovateJob config from a template           |
| [Authentication](./configuration/auth.md)                     | OIDC, GitHub OAuth, access control                          |
| [Renovate Configuration](./configuration/renovate-config.md)  | Inline or ConfigMap-based Renovate config file              |
| [Scheduling](./configuration/scheduling.md)                   | Node selectors, affinity, tolerations, priority classes     |
| [Extra Volumes](./configuration/extra-volumes.md)             | Mounting ConfigMaps, Secrets, and ephemeral scratch volumes |
| [Init Containers](./configuration/init-containers.md)         | Running init containers before discovery and executor pods  |
| [Image Pull Secrets](./configuration/image-pull-secrets.md)   | Private registry authentication                             |
| [Base Path](./configuration/base-path.md)                     | Serving the UI under a sub-path                             |
| [Timezone](./configuration/timezone.md)                       | Per-schedule `CRON_TZ=` prefix and global `TZ` env var     |

## Self-Service

Letting repository owners and development teams use renovate as a service.

| Guide                                                        |                                                              |
| ------------------------------------------------------------ | ------------------------------------------------------------ |
| [Self-Service Onboarding](./self-service/overview.md)        | Topic-based onboarding and multi-tenant RenovateJob creation |
| [Annotation Triggers](./self-service/annotation-triggers.md) | On-demand discovery and scheduling via `kubectl annotate`    |

## Webhooks

Triggering Renovate runs on repository events.

| Guide                                        |                                                     |
| -------------------------------------------- | --------------------------------------------------- |
| [Generic Webhook API](./webhooks/webhook.md) | Platform-agnostic trigger endpoint                  |
| [Automatic Webhook Sync](./webhooks/sync.md) | Operator-managed webhooks after every discovery run |
| [GitHub](./webhooks/github.md)               |                                                     |
| [GitLab](./webhooks/gitlab.md)               |                                                     |
| [Gitea](./webhooks/gitea.md)                 |                                                     |
| [Forgejo](./webhooks/forgejo.md)             |                                                     |
| [Bitbucket](./webhooks/bitbucket.md)         |                                                     |

## Operations

Day-2 concerns: observability, storage, and cost allocation.

| Guide                                                      |                                            |
| ---------------------------------------------------------- | ------------------------------------------ |
| [Metrics](./operations/metrics.md)                         | Prometheus metrics and alerting rules      |
| [PR Activity](./operations/pr-activity.md)                 | Tracking open PRs, log issues and their categories, and the With Issues filter |
| [Valkey / Redis](./operations/valkey.md)                   | Session storage, log storage, and caching  |
| [S3 Object Storage](./operations/s3.md)                    | Log archival and Renovate cache forwarding |
| [Pod Label Templates](./operations/pod-label-templates.md) | Templated labels for cost allocation       |
| [Suspending a RenovateJob](./operations/suspend.md)        | Pausing runs without stopping the operator |
| [Personal Data](./operations/personal-data.md)             | What is stored where, and for how long     |
| [Custom Branch Runs](./operations/custom-branch-runs.md)  | One-off run against a branch to test a config change |

## Security

| Guide                              |                                            |
| ---------------------------------- | ------------------------------------------ |
| [Security](./security/security.md) | Trust model, attack vectors, policy engine |

## Migration

| Guide                                         |                                                       |
| --------------------------------------------- | ----------------------------------------------------- |
| [v5 → v6](./migration/migration-v5-to-v6.md)  | Policy engine and access control changes              |
| [Upgrade notes](./migration/upgrade-notes.md) | Minor-release changes that need action before upgrade |

## Design

Research and plans for features that are not (fully) built yet.

| Document                                                        |                                                          |
| --------------------------------------------------------------- | -------------------------------------------------------- |
| [Stat badge refinements](./design/stat-badge-refinements.md)    | Narrowing every dashboard badge the way With Issues is   |
