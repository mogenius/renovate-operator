# Extra Volumes

The Renovate Operator allows you to mount additional volumes in the Renovate job pods. This is useful for providing custom configuration files, credentials, or other resources that Renovate needs to access.

## Scratch Volume

By default, the operator automatically creates and mounts a volume named `tmp` to `/tmp` in all Renovate job pods. This volume is used as Renovate's working directory (`RENOVATE_BASE_DIR`).

The scratch volume can be customized via the `scratchVolume` field:

```yaml
spec:
  scratchVolume:
    # Set to false to disable the scratch volume entirely
    enabled: true
    # Override the mount path (RENOVATE_BASE_DIR will be set to this path)
    path: /tmp
    # Use a tmpfs (in-memory) emptyDir
    medium: Memory
    # Cap the size of the emptyDir
    sizeLimit: 1Gi
    # Or use a generic ephemeral volume (medium and sizeLimit are ignored when set)
    ephemeral:
      volumeClaimTemplate:
        spec:
          accessModes: [ReadWriteOnce]
          storageClassName: fast
          resources:
            requests:
              storage: 5Gi
```

All fields are optional. When `scratchVolume` is omitted or `enabled` is not set to `false`, a default `emptyDir` volume is created at `/tmp`.

## Adding Extra Volumes

You can add additional volumes and volume mounts to your `RenovateJob` using the `extraVolumes` and `extraVolumeMounts` fields in the spec.

### Example: Mounting a ConfigMap with Renovate Configuration

> [!IMPORTANT] For Renovate configuration files, prefer the first-class
> [`spec.renovateConfig`](renovate-config.md) field.

This example shows how to mount a ConfigMap containing a custom Renovate configuration file:

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: renovate-config
  namespace: renovate-operator
data:
  config.js: |
    module.exports = {
      platform: 'gitlab',
      gitAuthor: 'Renovate Bot <renovate@example.com>',
      onboarding: false,
      requireConfig: 'optional',
      // Add your custom Renovate configuration here
    };
---
apiVersion: renovate-operator.mogenius.com/v1alpha1
kind: RenovateJob
metadata:
  name: renovate-with-config
  namespace: renovate-operator
spec:
  schedule: "0 * * * *"
  image: renovate/renovate:43.104.11
  secretRef: "renovate-secret"
  parallelism: 1
  extraVolumes:
    - name: renovate-config
      configMap:
        name: renovate-config
  extraVolumeMounts:
    - name: renovate-config
      mountPath: /config
  extraEnv:
    - name: RENOVATE_CONFIG_FILE
      value: /config/config.js
```

## Important Notes

- **`hostPath` volumes are rejected.** The API server refuses a RenovateJob that declares one, and
  no operator setting re-enables it: mounting the node's filesystem would hand the pod every
  credential on that node. Use `configMap`, `secret`, `emptyDir`, a PVC or a generic ephemeral volume
  instead. See [security.md](../security/security.md).
- `extraVolumes` and `extraVolumeMounts` are capped at 64 entries each.
- The volume name in `extraVolumes` must match the name referenced in `extraVolumeMounts`.
- Both discovery jobs and renovate execution jobs will have the same extra volumes mounted.
- The default `tmp` volume is always present unless `scratchVolume.enabled` is set to `false`.
- Make sure the `mountPath` in your volume mount does not conflict with existing paths used by Renovate.

## Use Cases

Common use cases for extra volumes include:

- **Custom Renovate configuration files** — mount a `config.js` or JSON config file
- **SSH keys** — provide authentication for private repositories
- **Custom CA certificates** — trust additional certificate authorities
- **Plugin or preset files** — provide custom Renovate plugins or shared presets
- **Cache directories** — speed up renovate runs with persistent caching
- **Volume seeding** — pair an `emptyDir` with [`spec.initContainers`](init-containers.md) to populate `/opt/containerbase` when `readOnlyRootFilesystem: true` is enabled

## Troubleshooting

If your volume mount is not working:

1. Check that the ConfigMap/Secret exists in the same namespace as the RenovateJob.
2. Verify the volume name matches between `extraVolumes` and `extraVolumeMounts`.
3. Check the operator logs for any errors related to pod creation.
4. Use `kubectl describe pod <renovate-pod-name>` to see volume mount details.
5. Ensure file permissions are correct when mounting secrets (use `defaultMode`).
