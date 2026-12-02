# Sizing

The chart sets CPU and memory requests and a memory limit on the operator, its CRD install hook and the bundled Valkey, so they are scheduled as Burstable rather than BestEffort, fit into namespaces with a `ResourceQuota`, and are OOM-killed on their own limit instead of taking memory from the rest of the node. There are no CPU limits, so nothing is throttled.

| Container                         | Helm value      | Requests                  | Memory limit |
|-----------------------------------|-----------------|---------------------------|--------------|
| Operator                          | `resources`     | `cpu: 50m`, `memory: 128Mi` | `512Mi`      |
| CRD install hook (`crd.mode: hook`) | `crd.resources` | `cpu: 10m`, `memory: 64Mi`  | `128Mi`      |
| Bundled Valkey (`valkey.enabled`)   | `valkey.resources` | `cpu: 50m`, `memory: 128Mi` | `256Mi`, with `maxmemory 192mb` |
| Valkey init container             | `valkey.initResources` | `cpu: 10m`, `memory: 32Mi` | `64Mi` |

Helm merges an override into these defaults key by key, so setting only `requests` keeps the default memory limit. Set a key to `null` to drop it, or the whole value to `null` to render the container without resources:

```yaml
resources:
  requests:
    cpu: 100m
    memory: 256Mi
  limits:
    memory: 1Gi     # or `limits: null` to run without a memory limit
```

The bundled Valkey also caps its own data below the container limit and evicts expiring keys first; see [Valkey sizing](./valkey.md#sizing) for what fills it and how to raise both together.

## Operator

An idle operator with a handful of RenovateJobs uses around 50Mi. Its memory grows with:

- **Batch Jobs in the watched scope.** The operator caches every Job it can see, not only its own. With the default RBAC that is every Job in the cluster; `rbac.watchNamespace` or `rbac.ownNamespaceOnly` narrows the scope to one namespace. On clusters running many CronJobs or CI Jobs, this can be the largest share.
- **RenovateJobs and projects.** Each RenovateJob and each discovered project is cached, including its status.
- **The in-memory log store** (`config.logStorage.mode: memory`). The operator keeps the last run's log of every project in process, with no expiry: projects that were removed keep their log until the operator restarts. Executor jobs log at `debug` level, so a single log can be several megabytes. For more than a few dozen projects, use [Valkey](./valkey.md) or [S3](./s3.md) instead, which expire logs and keep them out of the operator.
- **The in-memory session store** (`auth.sessionStore: memory`): a few kilobytes per signed-in browser.

If the operator is OOM-killed (`kubectl describe pod` shows `Reason: OOMKilled` under `Last State`), raise `resources.limits.memory`. The [metrics](./metrics.md) endpoint exposes the Go runtime's `process_resident_memory_bytes` and `go_memstats_heap_inuse_bytes` to size it from.

## CRD install hook

The hook runs `kubectl apply` once per install and upgrade, so its defaults are small. They mainly exist because a namespace with a `ResourceQuota` rejects pods that set no requests, which would fail the install before the operator starts. With `crd.mode: template` or `crd.install: false`, no hook runs and `crd.resources` is unused.

## Renovate jobs

Executor and discovery jobs take their resources from the RenovateJob (or its [template](../configuration/shared-templates.md)), `spec.resources`; the chart sets no default for them. Without `spec.resources`, they run as BestEffort and are the first pods evicted under node pressure. In a namespace with a `ResourceQuota` on requests or limits, Kubernetes refuses to create them at all and the RenovateJob never runs, so set `spec.resources` on every RenovateJob or template used there. Renovate's memory use depends on the repository and its package managers, and `parallelism` multiplies it. Renovate's working directory is an `emptyDir` with no size limit unless `spec.scratchVolume.sizeLimit` is set (see [Extra Volumes](../configuration/extra-volumes.md)).
