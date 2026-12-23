# Init Containers

The Renovate Operator allows you to define `spec.initContainers` on `RenovateJob`, `RenovateJobTemplate`, and `ClusterRenovateJobTemplate` resources. Each entry is a standard Kubernetes container specification that runs to completion before the main Renovate container starts.

## Behavior

- **Applies to both discovery and executor Jobs:** Both discovery pods (`discovery` container) and per-project execution pods (`renovate` container) run the configured `initContainers`.
- **Self-contained:** `spec.extraVolumeMounts`, `spec.extraEnv`, `spec.extraEnvFrom`, `spec.secretRef`, and `spec.githubAppReference` are **not** automatically injected into init containers. Declare any `volumeMounts`, `env`, or `envFrom` on the init container itself (referencing `spec.extraVolumes` or `tmp`).
- **Reserved names:** Init container names must be unique and must not be `discovery` or `renovate` (the main containers' names); the CRD rejects both.
- **Templates & limits:** Capped at 64 entries. Setting `initContainers` on a `RenovateJob` replaces the template's list; see [Shared Templates](shared-templates.md).

## Examples

### Volume Seeding `/opt/containerbase` with `readOnlyRootFilesystem: true`

When `readOnlyRootFilesystem: true` is enabled, dynamic tool installs (`installTools`) fail on `/opt/containerbase`, while mounting an empty `emptyDir` directly there masks pre-installed tools like `git`. Seed a shared `emptyDir` at a staging path (`/mnt/containerbase`) in an init container, then mount it at `/opt/containerbase` in the main container:

```yaml
apiVersion: renovate-operator.mogenius.com/v1alpha1
kind: RenovateJob
metadata:
  name: renovate-readonly-seeded
  namespace: renovate-operator
spec:
  schedule: "0 * * * *"
  image: renovate/renovate:43.104.11
  secretRef: renovate-secret
  parallelism: 1
  securityContext:
    container:
      readOnlyRootFilesystem: true
  extraVolumes:
    - name: containerbase
      emptyDir: {}
  extraVolumeMounts:
    - name: containerbase
      mountPath: /opt/containerbase
  initContainers:
    - name: seed-containerbase
      image: renovate/renovate:43.104.11
      command: ["/bin/sh", "-c"]
      args: ["find /opt/containerbase -mindepth 1 -maxdepth 1 -exec cp -a {} /mnt/containerbase/ \\;"]
      securityContext:
        readOnlyRootFilesystem: true
      volumeMounts:
        - name: containerbase
          mountPath: /mnt/containerbase
```

> **Note:** Mount the shared `emptyDir` at a separate path like `/mnt/containerbase` in the init container so it doesn't mask `/opt/containerbase`, and copy the directory's children rather than `/opt/containerbase/.` (which fails with `Operation not permitted` on the root-owned `emptyDir` mount point when running as non-root).

### Fetching Short-Lived Credentials

You can also use an init container to obtain short-lived tokens for internal package registries or custom authentication flows and write them to a shared `emptyDir` volume mounted into the main container:

```yaml
apiVersion: renovate-operator.mogenius.com/v1alpha1
kind: RenovateJob
metadata:
  name: renovate-with-token-init
  namespace: renovate-operator
spec:
  schedule: "0 * * * *"
  image: renovate/renovate:43.104.11
  secretRef: renovate-secret
  parallelism: 1
  extraVolumes:
    - name: registry-auth
      emptyDir:
        medium: Memory
  extraVolumeMounts:
    - name: registry-auth
      mountPath: /var/run/registry-auth
      readOnly: true
  initContainers:
    - name: fetch-registry-token
      image: registry.internal/tools/token-helper:v1
      command: ["/bin/sh", "-c"]
      args: ["fetch-token > /var/run/registry-auth/token"]
      securityContext:
        readOnlyRootFilesystem: true
      volumeMounts:
        - name: registry-auth
          mountPath: /var/run/registry-auth
```

## Security & Policy

- **Hardened defaults:** Each init container's `securityContext` merges over the operator's hardened defaults (UID/GID `12021` unless `openshift: true`, `runAsNonRoot: true`, `RuntimeDefault` seccomp, `allowPrivilegeEscalation: false`, all capabilities dropped).
- **Rejected by the CRD:** `privileged: true` and `allowPrivilegeEscalation: true` are rejected by the CRD regardless of `policy.enabled`.
- **Policy engine:** When `policy.enabled: true`, `policy.allowedImages` and `policy.allowRootUser` apply to `initContainers` as well. See [Security](../security/security.md).