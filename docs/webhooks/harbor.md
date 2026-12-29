# Harbor Webhook Integration

The Harbor endpoint triggers a Renovate run when an artifact is pushed to a [Harbor](https://goharbor.io/) registry, for example a new Helm chart version that a GitOps repository consumes.

A Harbor webhook policy is set per Harbor project and fires on every push to any repository in it. It can't be narrowed to some repositories. The endpoint does that instead: the policy URL lists the registry repositories that count, and pushes to other repositories are ignored.

## Configuration

Enable the webhook on the RenovateJob that owns the Git repository to run, with authentication:

```yaml
apiVersion: renovate-operator.mogenius.com/v1alpha1
kind: RenovateJob
metadata:
  name: my-renovate-job
  namespace: renovate-operator
spec:
  # ... other configuration ...
  webhook:
    enabled: true
    authentication:
      enabled: true
      secretRef:
        name: renovate-webhook-token
        key: token
```

### Harbor webhook policy

1. In the Harbor project, open **Webhooks** → **New Webhook**
2. Select the event type **Artifact pushed**
3. Set **Notify Type** to `http` and **Payload Format** to `Default`
4. Set the **Endpoint URL**, naming the Git repository to run and the registry repositories that trigger it:

   ```
   https://your-webhook-host/webhook/v1/harbor?job=my-renovate-job&namespace=renovate-operator&project=my-org%2Fgitops&repository=my-project%2Fhelm%2F*
   ```

5. If using authentication, set **Auth Header** to `Bearer <your webhook token>`. Harbor sends it verbatim as the `Authorization` header.

Harbor names a registry repository, not a Git repository, so the endpoint can't find the project from the payload. The `project` query parameter names it, as for the [generic `/schedule` endpoint](./webhook.md).

### Query parameters

| Parameter    | Required | Description                                                                                                                                  |
| :----------- | :------: | :------------------------------------------------------------------------------------------------------------------------------------------- |
| `project`    |   yes    | Git repository to run, URL-encoded (`my-org%2Fgitops`).                                                                                       |
| `repository` |    no    | Pattern for the pushed registry repository, matched against `<harbor project>/<repository>`. Repeat it for several patterns. Without one, every push triggers a run. |
| `namespace`  |    no    | Kubernetes namespace to restrict the job search to.                                                                                           |
| `job`        |    no    | Name of the RenovateJob to restrict the job search to.                                                                                        |

Patterns use Go's [`path.Match`](https://pkg.go.dev/path#Match) syntax: `*` matches within one path segment and doesn't cross `/`. `my-project/helm/*` matches `my-project/helm/web` but not `my-project/helm/web/extra`. An invalid pattern is rejected with `400 Bad Request`.

## Responses

| Delivery                                       | Response                                                              |
| :--------------------------------------------- | :-------------------------------------------------------------------- |
| a push to a matching repository                | `200 OK`, the project is scheduled                                    |
| a push to another repository, or another event | `200 OK` with `"message": "event ignored"` and the reason             |
| a wrong or missing token                       | `401 Unauthorized`                                                    |
| a missing `project` or an invalid pattern      | `400 Bad Request`                                                     |

Ignored deliveries are answered with `200 OK` so Harbor doesn't record them as failed. They are counted in the webhook request metric with the result `ignored`.
