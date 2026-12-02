# Valkey

The operator uses Valkey as an optional shared datastore. When configured, it enables:

- **Session storage** — persists authenticated sessions across operator replicas and restarts (required for multi-replica deployments)
- **Renovate cache** — forwards a Redis-compatible cache URL to each Renovate executor job, allowing Renovate to reuse dependency metadata between runs
- **Log storage** — retains the last run's log output per project, queryable through the UI (alternative to the in-memory store)

Without Valkey, sessions are stored in cookies (or in process memory with `auth.sessionStore: memory`, see [Session Security](../configuration/auth.md#session-security)), no cache is forwarded to jobs, and log storage falls back to `memory` or `disabled`.

## Database assignment

The operator uses three logical Valkey databases, each serving a distinct purpose:

| Usage                | DB (host-based) | Purpose                                       |
|----------------------|-----------------|-----------------------------------------------|
| `UsageSessionStore`  | 0               | Session encryption store                      |
| `UsageRenovateCache` | 1               | Renovate job cache forwarded to executor jobs |
| `UsageRenovateLogs`  | 2               | Log storage for completed Renovate runs       |

### Predefined URL with explicit database

When `VALKEY_URL` includes an explicit database index, the operator treats that index as the **base** and adds each usage as an offset. This allows pointing at any starting database without conflicting with other workloads on the same Valkey instance.

Example — `VALKEY_URL=redis://valkey:6379/5`:

| Usage                | Resulting DB |
|----------------------|--------------|
| `UsageSessionStore`  | 5 (5 + 0)    |
| `UsageRenovateCache` | 6 (5 + 1)    |
| `UsageRenovateLogs`  | 7 (5 + 2)    |

If `VALKEY_URL` has no database component (e.g. `redis://valkey:6379`), the base is `0` and databases `0`, `1`, `2` are used — the same as the host-based default.

## Configuration

Valkey is configured via environment variables (or the equivalent Helm values):

| Environment variable           | Helm value                                    | Default    | Description                                                                                                       |
|--------------------------------|-----------------------------------------------|------------|-------------------------------------------------------------------------------------------------------------------|
| `VALKEY_URL`                   | `externalKeyValueStore.existingSecret.urlKey` | `""`       | Full connection URL, e.g. `redis://user:password@valkey:6379/0`. Takes precedence over all host-based variables.  |
| `VALKEY_HOST`                  | `externalKeyValueStore.host` or `.existingSecret.hostKey` | `""` | Valkey hostname. Used when `VALKEY_URL` is not set.                                                          |
| `VALKEY_PORT`                  | `externalKeyValueStore.port` or `.existingSecret.portKey` | `6379` | Valkey port. Used when `VALKEY_URL` is not set.                                                            |
| `VALKEY_USERNAME`              | `externalKeyValueStore.username` or `.existingSecret.usernameKey` | `""` | Valkey ACL username. Used when `VALKEY_URL` is not set. Omit to authenticate as the `default` user. |
| `VALKEY_PASSWORD`              | `externalKeyValueStore.existingSecret.passwordKey` | `""`  | Valkey password. Used when `VALKEY_URL` is not set. Only available via secret.                                    |
| `VALKEY_TLS`                   | `externalKeyValueStore.useTls`                | `false`    | Connect with TLS (`rediss://`). Used when `VALKEY_URL` is not set; a URL carries its own scheme.                  |
| `VALKEY_CLUSTER`               | `externalKeyValueStore.cluster`               | `false`    | Connect to a cluster (`redis+cluster://`). Used when `VALKEY_URL` is not set; a URL carries its own scheme.       |
| `VALKEY_FORWARD_CACHE_TO_JOBS` | `config.forwardCacheToJobs`                   | `true`     | Forward the Renovate cache URL to executor jobs. Requires Valkey to be configured.                                |
| `LOG_STORE_MODE`               | `config.logStorage.mode`                      | `disabled` | Log storage backend: `disabled`, `memory`, `valkey`, or `s3` (see [S3 Object Storage](./s3.md)).                  |

Host, port, and username can each be set as a clear Helm value or sourced from the secret; the secret key wins when both are set. The password (and the full URL) can only be provided via secret.

The server certificate of a TLS-enabled Valkey must chain to a publicly trusted CA — there is currently no option to supply a custom CA bundle. Note that the executor jobs receive the same URL, so Renovate's containers must be able to verify the certificate too.

When forwarding is enabled, every dispatched Kubernetes Job gets its own Secret (`redis-forward-secret-<random>`, labeled `app.kubernetes.io/component=renovate-valkey-cache`) carrying the cache URL from the operator's current configuration. The Secret is owned by the Job, so Kubernetes garbage collection deletes it when the Job is cleaned up. Setting that owner reference requires `delete` on secrets under OpenShift's `OwnerReferencesPermissionEnforcement`, which the chart's RBAC grants. To propagate rotated Valkey credentials, restart the operator (it reads its own configuration at startup); the next run of each job then receives the new credentials.

## Deploying with the bundled Helm chart

The chart includes an optional single-node Valkey instance (via the [official Valkey Helm chart](https://github.com/valkey-io/valkey-helm)):

```yaml
valkey:
  enabled: true
```

### Sizing

The bundled instance ships with a memory limit and a matching `maxmemory`, so Valkey evicts keys before Kubernetes OOM-kills the container. The defaults for the other containers the chart runs are in [Sizing](./sizing.md). Without persistence, an OOM kill can lose sessions and cache entries.

| Helm value                               | Default                       |
|------------------------------------------|-------------------------------|
| `valkey.resources.requests`              | `cpu: 50m`, `memory: 128Mi`   |
| `valkey.resources.limits`                | `memory: 256Mi` (no CPU limit) |
| `valkey.initResources.requests`          | `cpu: 10m`, `memory: 32Mi`    |
| `valkey.initResources.limits`            | `memory: 64Mi`                |
| `valkey.extraConfig` → `maxmemory`        | `192mb` (~75% of the limit)   |
| `valkey.extraConfig` → `maxmemory-policy` | `volatile-lru`                |

The init container only writes `valkey.conf` and exits, but it needs resources of its own: a namespace with a `ResourceQuota` on requests or limits rejects the whole pod if any container, init included, sets none. The same applies to the Prometheus exporter sidecar: with `valkey.metrics.enabled` in such a namespace, also set `valkey.metrics.exporter.resources`.

`maxmemory` stays below the container limit because Valkey needs memory beyond its data for fragmentation, client buffers and replication. `volatile-lru` evicts the least recently used key that has an expiry. Every key the operator writes has one (sessions 24 hours, stored logs 30 days, see [Personal data](./personal-data.md)), and so does every key Renovate writes to its cache. When memory runs out, the least recently used cache entries and logs go first, instead of writes failing.

What fills the memory, roughly from largest to smallest:

- **Stored logs** (`config.logStorage.mode: valkey`): one entry per project holding its last run's log, base64-encoded (about 4/3 of the raw size). Executor jobs log at `debug` level, so a large repository's log can be several megabytes.
- **Renovate cache** (`config.forwardCacheToJobs`): package lookup results and release metadata, which grows with the number of distinct dependencies across all repositories.
- **Sessions**: a few kilobytes each, one per signed-in browser.

Raise the limit and `maxmemory` together, keeping the ~75% ratio. `extraConfig` replaces the default as a whole, so repeat the policy line:

```yaml
valkey:
  resources:
    requests:
      memory: 512Mi
    limits:
      memory: 1Gi
  extraConfig: |
    maxmemory 768mb
    maxmemory-policy volatile-lru
```

To see whether the instance is close to its limit, compare `used_memory` with `maxmemory` and watch `evicted_keys` in `valkey-cli INFO memory` / `INFO stats`, or enable `valkey.metrics` for the Prometheus exporter. A steadily climbing `evicted_keys` means the cache is turning over before Renovate can reuse it.

External instances are not affected by these values; size them with the same considerations.

## Connecting to an external instance

An external Redis-protocol-compatible store (Redis, Valkey, …) is configured via the top-level `externalKeyValueStore` value, which takes precedence over the bundled instance. The connection is active when `host` or `existingSecret.name` is set.

To provide the full connection URL via an existing Kubernetes secret:

```yaml
externalKeyValueStore:
  existingSecret:
    name: "my-valkey-secret"
    urlKey: "valkey-url"
```

The secret must contain the full connection URL under the configured key:

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: my-valkey-secret
stringData:
  valkey-url: "redis://user:yourpassword@valkey.example.com:6379/0"
```

When `urlKey` is set, all other `externalKeyValueStore` values are ignored.

### Credentials in separate secret fields

When the credentials arrive as separate secret fields rather than a ready-made URL — for example the [Aiven operator](https://aiven.github.io/aiven-operator/)'s `ServiceUser` secret with its `SERVICEUSER_*` keys — configure the fields individually and the operator constructs the connection URL. Each of host, port, and username can come from the secret (`existingSecret.{param}Key`) or be set as a clear value (`{param}`); the password can only come from the secret:

```yaml
externalKeyValueStore:
  useTls: true
  existingSecret:
    name: my-valkey-serviceuser
    hostKey: SERVICEUSER_HOST
    portKey: SERVICEUSER_PORT
    usernameKey: SERVICEUSER_USERNAME
    passwordKey: SERVICEUSER_PASSWORD
```

## High availability

To connect to a Valkey (or Redis) cluster, either set `externalKeyValueStore.cluster: true` alongside the host-based settings, or provide the URL via `urlKey` with the `redis+cluster://` scheme (`rediss+cluster://` for TLS):

```yaml
stringData:
  valkey-url: "redis+cluster://user:yourpassword@valkey-cluster.example.com:6379"
```

Cluster mode only supports database `0`, so the [database assignment](#database-assignment) above doesn't apply: sessions, the Renovate cache and logs all share database `0`. Their key prefixes don't collide. The URL is forwarded to Renovate unchanged, and Renovate [supports](https://docs.renovatebot.com/self-hosted-configuration/#redisurl) the same scheme.
