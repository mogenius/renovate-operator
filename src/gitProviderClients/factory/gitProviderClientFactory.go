package gitProviderClientFactory

import (
	"context"
	"fmt"
	"net/http"
	api "renovate-operator/api/v1alpha1"
	"renovate-operator/gitProviderClients"
	"renovate-operator/gitProviderClients/bitbucketProvider"
	"renovate-operator/gitProviderClients/forgejoProvider"
	"renovate-operator/gitProviderClients/giteaProvider"
	"renovate-operator/gitProviderClients/githubProvider"
	"renovate-operator/gitProviderClients/gitlabProvider"
	"renovate-operator/github"
	"renovate-operator/internal/policy"
	"renovate-operator/internal/telemetry"
	"renovate-operator/internal/utils"
	"renovate-operator/metricStore"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type GitProviderClientFactory interface {
	// NewClient creates a GitProviderClient for the given RenovateJob by reading
	// platform credentials from the referenced Kubernetes secret.
	NewClient(ctx context.Context, job *api.RenovateJob) (gitProviderClients.GitProviderClient, error)
	// NewClientWithTokenRef creates a GitProviderClient authenticated with the
	// token stored at the given secret key reference instead of the job's
	// platform credentials. If the reference's key is empty, the common
	// Renovate token key names are tried.
	NewClientWithTokenRef(ctx context.Context, job *api.RenovateJob, ref *api.RenovateSecretKeyReference) (gitProviderClients.GitProviderClient, error)
}

type gitProviderClientFactory struct {
	client client.Client
	policy policy.Policy
	// operator-wide trigger events for jobs that leave
	// spec.webhook.triggerOnEvent unset
	triggerEvents api.WebhookTriggerEvents
}

func NewGitProviderClientFactory(c client.Client, p policy.Policy, triggerEvents api.WebhookTriggerEvents) GitProviderClientFactory {
	return &gitProviderClientFactory{client: c, policy: p, triggerEvents: triggerEvents}
}

// NewClientFactory creates a ClientFactory that reads platform credentials from
// the Kubernetes secret referenced by the RenovateJob and returns the appropriate
// platform client.
func (f *gitProviderClientFactory) NewClient(ctx context.Context, job *api.RenovateJob) (gitProviderClients.GitProviderClient, error) {

	platform, endpoint := utils.GetPlatformAndEndpoint(job.Spec.Provider)
	if platform == "" {
		return nil, fmt.Errorf("skipForks requires a provider to be configured")
	}

	// Checked before the token is read, so a denied endpoint never causes a
	// credential to be loaded into memory.
	if err := f.validateEndpoint(ctx, endpoint); err != nil {
		return nil, err
	}

	token, err := readToken(ctx, f.client, job, platform)
	if err != nil {
		return nil, fmt.Errorf("failed to read platform token for fork filtering: %w", err)
	}

	return buildClient(platform, endpoint, token, job.Spec.Webhook.TriggerEvents(f.triggerEvents))
}

func (f *gitProviderClientFactory) NewClientWithTokenRef(ctx context.Context, job *api.RenovateJob, ref *api.RenovateSecretKeyReference) (gitProviderClients.GitProviderClient, error) {

	platform, endpoint := utils.GetPlatformAndEndpoint(job.Spec.Provider)
	if platform == "" {
		return nil, fmt.Errorf("a provider must be configured")
	}

	if ref == nil || ref.Name == "" {
		return nil, fmt.Errorf("secret reference must have a name")
	}

	if err := f.validateEndpoint(ctx, endpoint); err != nil {
		return nil, err
	}

	secret := &corev1.Secret{}
	err := f.client.Get(ctx, client.ObjectKey{
		Name:      ref.Name,
		Namespace: job.Namespace,
	}, secret)
	if err != nil {
		return nil, fmt.Errorf("failed to get secret %s: %w", ref.Name, err)
	}

	if err := f.policy.ValidateReferencedSecret(secret); err != nil {
		metricStore.IncPolicyDenial(ctx, "secret_ref")
		return nil, err
	}

	var token string
	if ref.Key != "" {
		val, ok := secret.Data[ref.Key]
		if !ok || len(val) == 0 {
			return nil, fmt.Errorf("secret key %s not found in secret %s", ref.Key, ref.Name)
		}
		token = string(val)
	} else {
		token, err = tokenFromSecret(secret, ref.Name)
		if err != nil {
			return nil, err
		}
	}

	return buildClient(platform, endpoint, token, job.Spec.Webhook.TriggerEvents(f.triggerEvents))
}

// validateEndpoint bounds the host the platform client will authenticate to. An
// empty endpoint is left to the platform client, which supplies its own default.
func (f *gitProviderClientFactory) validateEndpoint(ctx context.Context, endpoint string) error {
	if endpoint == "" {
		return nil
	}
	if err := f.policy.ValidateDestination(endpoint, "spec.provider.endpoint"); err != nil {
		metricStore.IncPolicyDenial(ctx, "destination")
		return err
	}
	return nil
}

// buildClient creates the platform client. triggerEvents are the job's
// effective webhook trigger events; each provider derives the subscription of
// its operator-managed hooks from them.
func buildClient(platform, endpoint, token string, triggerEvents api.WebhookTriggerEvents) (gitProviderClients.GitProviderClient, error) {

	httpClient := &http.Client{
		Timeout:   10 * time.Second,
		Transport: telemetry.WrapTransport(http.DefaultTransport),
	}

	switch platform {
	case "github":
		return &githubProvider.GitHubClient{Endpoint: endpoint, Token: token, HTTPClient: httpClient, TriggerEvents: triggerEvents}, nil
	case "gitlab":
		return &gitlabProvider.GitLabClient{Endpoint: endpoint, Token: token, HTTPClient: httpClient, TriggerEvents: triggerEvents}, nil
	case "gitea":
		return &giteaProvider.GiteaClient{Endpoint: endpoint, Token: token, HTTPClient: httpClient, TriggerEvents: triggerEvents}, nil
	case "forgejo":
		return &forgejoProvider.ForgejoClient{Endpoint: endpoint, Token: token, HTTPClient: httpClient, TriggerEvents: triggerEvents}, nil
	case "bitbucket":
		return &bitbucketProvider.BitbucketClient{Endpoint: endpoint, Token: token, HTTPClient: httpClient}, nil
	default:
		return nil, fmt.Errorf("skipForks is not supported for platform %q", platform)
	}

}

// readToken reads the platform API token from the Kubernetes secret referenced
// by the RenovateJob. It checks common key names used by Renovate.
func readToken(ctx context.Context, c client.Client, job *api.RenovateJob, platform string) (string, error) {

	secretName := job.Spec.SecretRef

	if job.Spec.GithubAppReference != nil && platform == "github" {
		secretName = github.GetNameForGithubAppSecret(job)
	}

	if secretName == "" {
		return "", fmt.Errorf("secretRef must be set when skipForks is enabled")
	}

	secret := &corev1.Secret{}
	err := c.Get(ctx, client.ObjectKey{
		Name:      secretName,
		Namespace: job.Namespace,
	}, secret)
	if err != nil {
		return "", fmt.Errorf("failed to get secret %s: %w", secretName, err)
	}

	return tokenFromSecret(secret, secretName)
}

// WellKnownTokenKeys are the secret keys Renovate and the operator recognize
// as platform tokens, in order of preference.
var WellKnownTokenKeys = []string{"RENOVATE_TOKEN", "GITHUB_COM_TOKEN", "GITLAB_TOKEN", "BITBUCKET_TOKEN", "GITEA_TOKEN", "FORGEJO_TOKEN"}

// tokenFromSecret extracts a platform token from a secret by trying the common
// token key names used by Renovate, in order of preference.
func tokenFromSecret(secret *corev1.Secret, secretName string) (string, error) {
	for _, key := range WellKnownTokenKeys {
		if val, ok := secret.Data[key]; ok && len(val) > 0 {
			return string(val), nil
		}
	}

	return "", fmt.Errorf("no platform token found in secret %s (expected one of: %s)", secretName, strings.Join(WellKnownTokenKeys, ", "))
}
