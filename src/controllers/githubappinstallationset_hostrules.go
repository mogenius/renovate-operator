package controllers

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	api "renovate-operator/api/v1alpha1"
	"renovate-operator/github"
	"renovate-operator/internal/utils"

	corev1 "k8s.io/api/core/v1"
	k8serrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

// hostRulesRenewBefore is how long before the earliest token expiry the shared
// hostRules are minted anew, the same margin EnsureToken applies to a
// RenovateJob's own token.
const hostRulesRenewBefore = 30 * time.Minute

// hostRulesLifetimeWithoutTokens stands in for the expiry when no installation
// is shared, so an empty selection is not listed again on every reconcile.
const hostRulesLifetimeWithoutTokens = time.Hour

// ensureHostRules converges the set's hostRules Secret. Disabled hostRules
// empty it. Otherwise the Secret is created with an empty config first, so
// generated RenovateJobs can always mount it, and the tokens of the selected
// installations are minted when the Secret is missing, its earliest token
// expires within hostRulesRenewBefore, listed selects other installations than
// the Secret holds, or a previous mint failed. listed is the installation
// listing of this reconcile, nil without a sync; the installations are then
// listed only when the tokens need renewing. Installations that fail to mint
// are left out and reported.
func (r *GitHubAppInstallationSetReconciler) ensureHostRules(ctx context.Context, set *api.GitHubAppInstallationSet, creds *appCredentials, listed []github.AppInstallation, installations []api.GitHubAppInstallationStatus) error {
	if !set.Spec.HostRules.IsEnabled() {
		return r.emptyHostRulesSecret(ctx, set)
	}

	name := github.GetNameForGithubAppHostRulesSecret(set.Name)
	existing := &corev1.Secret{}
	err := r.K8sClient.Get(ctx, client.ObjectKey{Name: name, Namespace: set.Namespace}, existing)
	switch {
	case k8serrors.IsNotFound(err):
		existing = nil
	case err != nil:
		return fmt.Errorf("getting hostRules secret %s: %w", name, err)
	case !metav1.IsControlledBy(existing, set):
		return fmt.Errorf("hostRules secret %s exists and is not owned by this GitHubAppInstallationSet", name)
	}
	if existing == nil {
		if err := r.writeHostRulesSecret(ctx, set, []byte(github.EmptyHostRulesConfig), nil, installations); err != nil {
			return err
		}
	} else if !installationConfigsPresent(existing, installations) {
		// A RenovateJob mounts the config of its installation; Renovate exits
		// when the file is missing.
		if err := r.writeHostRulesSecret(ctx, set, existing.Data[github.HostRulesConfigFileKey], nil, installations); err != nil {
			return err
		}
	}

	stale := existing == nil || !hostRulesFresh(existing, time.Now())
	retry := existing != nil && existing.Annotations[api.UnsharedInstallationsAnnotationKey] != ""
	_, endpoint := utils.GetPlatformAndEndpoint(set.Spec.RenovateProvider())
	if listed == nil {
		if !stale && !retry {
			return nil
		}
		listed, err = r.Installations.ListInstallations(ctx, creds.appID, creds.pem, endpoint)
		if err != nil {
			return fmt.Errorf("listing installations for hostRules: %w", err)
		}
	}

	shared := sharedInstallations(listed, set.Spec.HostRules.Installations)
	selection := sharedInstallationsValue(shared)
	if !stale && !retry && existing.Annotations[api.SharedInstallationsAnnotationKey] == selection {
		return nil
	}

	// Fresh tokens are kept, so a retry mints only the missing ones.
	var reusable map[string]string
	expiresAt := time.Now().Add(hostRulesLifetimeWithoutTokens)
	if !stale {
		accounts := make([]string, 0, len(shared))
		for _, inst := range shared {
			accounts = append(accounts, inst.Account)
		}
		reusable = github.HostRulesConfigTokens(endpoint, existing.Data[github.HostRulesConfigFileKey], accounts)
		if len(reusable) > 0 {
			expiresAt, _ = time.Parse(time.RFC3339, existing.Annotations[api.TokenExpiresAtAnnotationKey])
		}
	}

	tokens := make([]github.InstallationToken, 0, len(shared))
	var unshared []github.AppInstallation
	var mintErrs []error
	minted := 0
	for _, inst := range shared {
		if token, ok := reusable[inst.Account]; ok {
			tokens = append(tokens, github.InstallationToken{Account: inst.Account, Token: token})
			continue
		}
		token, exp, err := r.Tokens.MintInstallationToken(creds.appID, strconv.FormatInt(inst.ID, 10), creds.pem, endpoint)
		if err != nil {
			unshared = append(unshared, inst)
			mintErrs = append(mintErrs, fmt.Errorf("minting hostRules token for installation %d (%s): %w", inst.ID, inst.Account, err))
			continue
		}
		tokens = append(tokens, github.InstallationToken{Account: inst.Account, Token: token})
		if (minted == 0 && len(reusable) == 0) || exp.Before(expiresAt) {
			expiresAt = exp
		}
		minted++
	}

	// Nothing could be minted: the previous Secret stays, its tokens may still
	// be valid.
	if len(shared) > 0 && minted == 0 && len(reusable) == 0 {
		return errors.Join(mintErrs...)
	}

	config, err := github.BuildHostRulesConfig(endpoint, tokens)
	if err != nil {
		return err
	}
	annotations := map[string]string{
		api.TokenExpiresAtAnnotationKey:        expiresAt.UTC().Format(time.RFC3339),
		api.SharedInstallationsAnnotationKey:   selection,
		api.UnsharedInstallationsAnnotationKey: sharedInstallationsValue(unshared),
	}
	if err := r.writeHostRulesSecret(ctx, set, config, annotations, installations); err != nil {
		return err
	}
	log.FromContext(ctx).Info("minted shared hostRules tokens", "secret", name, "installations", len(tokens), "minted", minted, "unshared", len(unshared), "expiresAt", expiresAt)
	return errors.Join(mintErrs...)
}

// writeHostRulesSecret creates or updates the set's hostRules Secret: config,
// and per installation config without the installation's own rule. An empty
// annotation value removes the annotation.
func (r *GitHubAppInstallationSetReconciler) writeHostRulesSecret(ctx context.Context, set *api.GitHubAppInstallationSet, config []byte, annotations map[string]string, installations []api.GitHubAppInstallationStatus) error {
	_, endpoint := utils.GetPlatformAndEndpoint(set.Spec.RenovateProvider())
	data := map[string][]byte{github.HostRulesConfigFileKey: config}
	for _, inst := range installations {
		own, err := github.HostRulesConfigWithout(endpoint, config, inst.Account)
		if err != nil {
			return fmt.Errorf("building hostRules config of installation %d: %w", inst.ID, err)
		}
		data[github.InstallationHostRulesConfigKey(strconv.FormatInt(inst.ID, 10))] = own
	}
	secret := &corev1.Secret{}
	secret.Name = github.GetNameForGithubAppHostRulesSecret(set.Name)
	secret.Namespace = set.Namespace
	_, err := controllerutil.CreateOrUpdate(ctx, r.K8sClient, secret, func() error {
		if secret.Labels == nil {
			secret.Labels = map[string]string{}
		}
		secret.Labels[api.LabelAppManagedBy] = api.LabelValueManagedBy
		secret.Labels[api.LabelAppComponent] = api.LabelValueComponentGitHubAppHostRules
		secret.Labels[api.LabelInstallationSet] = set.Name
		if secret.Annotations == nil {
			secret.Annotations = map[string]string{}
		}
		for key, value := range annotations {
			if value == "" {
				delete(secret.Annotations, key)
			} else {
				secret.Annotations[key] = value
			}
		}
		secret.Data = data
		return controllerutil.SetControllerReference(set, secret, r.K8sClient.Scheme())
	})
	if err != nil {
		return fmt.Errorf("ensuring hostRules secret %s: %w", secret.Name, err)
	}
	return nil
}

// emptyHostRulesSecret drops the shared tokens and the bookkeeping that would
// keep them from being minted anew. The Secret is emptied rather than deleted,
// since the operator may not delete Secrets; it goes with the set through its
// owner reference. It keeps the empty config, so pods mounting it still start.
func (r *GitHubAppInstallationSetReconciler) emptyHostRulesSecret(ctx context.Context, set *api.GitHubAppInstallationSet) error {
	secret := &corev1.Secret{}
	key := client.ObjectKey{Name: github.GetNameForGithubAppHostRulesSecret(set.Name), Namespace: set.Namespace}
	if err := r.K8sClient.Get(ctx, key, secret); err != nil {
		return client.IgnoreNotFound(err)
	}
	if !metav1.IsControlledBy(secret, set) {
		return nil
	}
	_, expiring := secret.Annotations[api.TokenExpiresAtAnnotationKey]
	_, selected := secret.Annotations[api.SharedInstallationsAnnotationKey]
	_, unshared := secret.Annotations[api.UnsharedInstallationsAnnotationKey]
	if !expiring && !selected && !unshared && hostRulesEmpty(secret) {
		return nil
	}
	delete(secret.Annotations, api.TokenExpiresAtAnnotationKey)
	delete(secret.Annotations, api.SharedInstallationsAnnotationKey)
	delete(secret.Annotations, api.UnsharedInstallationsAnnotationKey)
	// Every key stays, so pods mounting an installation's config still start.
	for key := range secret.Data {
		secret.Data[key] = []byte(github.EmptyHostRulesConfig)
	}
	secret.Data[github.HostRulesConfigFileKey] = []byte(github.EmptyHostRulesConfig)
	if err := r.K8sClient.Update(ctx, secret); err != nil {
		return fmt.Errorf("revoking hostRules secret %s: %w", key.Name, err)
	}
	log.FromContext(ctx).Info("revoked shared hostRules", "secret", key.Name)
	return nil
}

// hostRulesEmpty reports whether every config in the Secret is empty.
func hostRulesEmpty(secret *corev1.Secret) bool {
	if _, ok := secret.Data[github.HostRulesConfigFileKey]; !ok {
		return false
	}
	for _, config := range secret.Data {
		if string(config) != github.EmptyHostRulesConfig {
			return false
		}
	}
	return true
}

// installationConfigsPresent reports whether the Secret holds the config of
// every installation.
func installationConfigsPresent(secret *corev1.Secret, installations []api.GitHubAppInstallationStatus) bool {
	for _, inst := range installations {
		if _, ok := secret.Data[github.InstallationHostRulesConfigKey(strconv.FormatInt(inst.ID, 10))]; !ok {
			return false
		}
	}
	return true
}

// hostRulesFresh reports whether the Secret holds a config whose earliest
// token is valid for longer than hostRulesRenewBefore.
func hostRulesFresh(secret *corev1.Secret, now time.Time) bool {
	if len(secret.Data[github.HostRulesConfigFileKey]) == 0 {
		return false
	}
	expiresAt, err := time.Parse(time.RFC3339, secret.Annotations[api.TokenExpiresAtAnnotationKey])
	if err != nil {
		return false
	}
	return expiresAt.Sub(now) > hostRulesRenewBefore
}

// sharedInstallations selects the installations whose tokens are shared, from
// every installation of the App. Suspended installations cannot mint tokens.
func sharedInstallations(installations []github.AppInstallation, filter *api.GitHubAppInstallationFilter) []github.AppInstallation {
	var result []github.AppInstallation
	for _, inst := range installations {
		if inst.Suspended || !installationMatches(inst, filter) {
			continue
		}
		result = append(result, inst)
	}
	slices.SortFunc(result, func(a, b github.AppInstallation) int {
		return cmp.Compare(a.ID, b.ID)
	})
	return result
}

// sharedInstallationsValue renders the selection as recorded in
// api.SharedInstallationsAnnotationKey. The login is part of it, since a
// renamed account needs a new matchHost.
func sharedInstallationsValue(installations []github.AppInstallation) string {
	parts := make([]string, 0, len(installations))
	for _, inst := range installations {
		parts = append(parts, strconv.FormatInt(inst.ID, 10)+"="+inst.Account)
	}
	return strings.Join(parts, ",")
}
