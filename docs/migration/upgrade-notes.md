# Upgrade notes

Changes in minor releases that alter what an existing install does on `helm upgrade`. Major
version migrations have their own guides (see [the docs index](../README.md#migration)).

## After 7.2.0: namespace viewers can read the operator's resources

The chart now aggregates read access (`get`/`list`/`watch`) on RenovateJobs, RenovateProjects,
GitHubAppInstallationSets and both job template kinds into the built-in `view` ClusterRole, and
through it into `edit` and `admin`. This is on by default (`rbac.aggregateToView: true`) and does
not apply with `rbac.ownNamespaceOnly`.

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

If you can't move them yet, set `rbac.aggregateToView: false`. The operator keeps working; only the
aggregation into the built-in roles is dropped. Write access is never aggregated, see
[security.md](../security/security.md).
