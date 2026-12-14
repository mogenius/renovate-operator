# Upgrade notes

Changes in minor releases that alter what an existing install does on `helm upgrade`. Major
version migrations have their own guides (see [the docs index](../README.md#migration)).

## Upgrading from 7.2.0 or earlier: the built-in roles can read and write the operator's resources

The chart now aggregates the operator's resources into the built-in user-facing ClusterRoles. Both
are on by default and do not apply with `rbac.ownNamespaceOnly`:

- **Read** (`rbac.aggregateToView`): `get`/`list`/`watch` on RenovateJobs, RenovateProjects,
  GitHubAppInstallationSets and both job template kinds, for `view`, `edit` and `admin`.
- **Write** (`rbac.aggregateToEdit`): `create`/`update`/`patch`/`delete`/`deletecollection` on
  RenovateJobs, GitHubAppInstallationSets and both job template kinds, plus `patch` on
  RenovateProjects for the schedule annotation trigger, for `edit` and `admin`.

### Literal values in specs become readable

Everyone bound to `view`, `edit` or `admin` in a namespace can then read the full spec of these
resources. Unlike Secrets, literal spec values are not hidden from them, so **before upgrading,
move any credential written directly into a spec to a Secret**. Check in particular:

- `extraEnv[].value`: use `extraEnv[].valueFrom.secretKeyRef` or `extraEnvFrom` instead.
- `renovateConfig.inline`: move tokens and `hostRules` passwords out of the inline config and pass
  them as environment variables from a Secret.

To find candidates across the cluster:

```console
kubectl get renovatejobs,renovatejobtemplates,clusterrenovatejobtemplates -A -o json \
  | jq -r '.items[]
      | select(any(.spec.extraEnv[]?; .value != null) or .spec.renovateConfig.inline != null)
      | "\(.kind) \(.metadata.namespace // "-")/\(.metadata.name)"'
```

This lists every resource that has a literal value; not all of them are credentials.

ClusterRenovateJobTemplates need extra care: any namespace may reference one, and a referencing job
puts the inherited `renovateConfig.inline` into a ConfigMap and `extraEnv[].value` into the pod spec
in its own namespace. With write aggregated into `edit` (below), every namespace editor can read
their values that way, not only users bound to `view` cluster-wide.

If you can't move them yet, set both `rbac.aggregateToView: false` and `rbac.aggregateToEdit: false`.
Turning off only the read aggregation is not enough: the API server returns the full object in the
response to every create, update and patch, so write access alone reveals a spec (an empty patch
does). The operator keeps working either way; only the aggregation into the built-in roles is
dropped.

### Namespace editors can author RenovateJobs

Everyone bound to `edit` or `admin` in a namespace can create and change RenovateJobs there, which
run Renovate with the platform credentials they reference. Much of that is already within `edit`'s
reach in the namespace, but not all of it:
[security.md](../security/security.md#1-restrict-who-can-write-renovatejobs) lists what it adds. Two
items reach other namespaces:

- with Valkey configured, each run receives the operator's Valkey credentials, which open the UI
  session store and every namespace's logs (vector 9);
- a job without webhook authentication can capture deliveries that carry no `namespace`/`job`
  parameters, such as GitHub App webhooks (vector 10).

If teams sharing the cluster should not reach each other, before upgrading either set
`rbac.aggregateToEdit: false` and keep your own Roles, or set `config.forwardCacheToJobs: false` and
enable the [policy engine](../security/security.md#the-policy-engine-is-off-by-default).
