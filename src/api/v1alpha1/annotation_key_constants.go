// This file should be kept consistent with the annotations documented in
// docs/annotation-triggers.md, which is the user-facing contract for the trigger
// keys below.

package v1alpha1

// Annotations the operator stamps on the Kubernetes Jobs it creates.
const (
	// ProjectAnnotationKey stores the original project name, which may contain
	// characters a label value cannot carry.
	ProjectAnnotationKey = GroupName + "/project"
	// ScheduleAfterDiscoveryAnnotationKey marks a discovery Job whose result should
	// schedule all non-running projects. Set for cron-triggered discovery; omitted
	// for UI-triggered discovery, which only refreshes the project list.
	ScheduleAfterDiscoveryAnnotationKey = GroupName + "/schedule-after-discovery"
	// ProcessedAnnotationKey is stamped on a Job once its result has been fully
	// processed, so informer resyncs skip it instead of re-processing.
	ProcessedAnnotationKey = GroupName + "/processed"
	// DryRunAnnotationKey marks an executor Job that runs Renovate as a dry run. Its
	// result is kept in the logs only and does not replace the project's status data
	// or metrics, which describe the project's real runs.
	DryRunAnnotationKey = GroupName + "/dry-run"
	// BaseBranchAnnotationKey holds the custom base branch an executor Job was asked to
	// run against, so the result can be checked against the branches Renovate processed.
	BaseBranchAnnotationKey = GroupName + "/base-branch"
)

// RenovateConfigMapAnnotationKey marks a RenovateJob whose inline renovate config
// the operator has synced into a ConfigMap.
const RenovateConfigMapAnnotationKey = GroupName + "/renovate-config-configmap"

// Annotations users apply to a RenovateJob to trigger a run. The operator removes
// each one once it has acted on it.
const (
	// TriggerDiscoveryAnnotationKey starts a discovery run when set to "true".
	TriggerDiscoveryAnnotationKey = GroupName + "/discovery"
	// TriggerScheduleAllAnnotationKey sets all non-running projects to Scheduled
	// when set to "true".
	TriggerScheduleAllAnnotationKey = GroupName + "/schedule-all"
	// TriggerScheduleAnnotationKey sets the listed non-running projects to
	// Scheduled. Its value is a comma-separated list of project names.
	TriggerScheduleAnnotationKey = GroupName + "/schedule"
)

// WebhookAuthSecretVersionAnnotationKey records, on a RenovateProject,
// "<uid>/<resourceVersion>" of the webhook auth Secret whose token the operator
// last pushed to that project's repository hook. The token is write-only on
// every platform, so a change of the Secret's version is the only drift signal
// that survives a rotation; tracking it per project means a failed push is
// retried for that project alone. Only Secret metadata is stored, never a value
// derived from the token. Managed by the operator; it is not a user trigger.
const WebhookAuthSecretVersionAnnotationKey = GroupName + "/webhook-auth-secret-version"

// TokenExpiresAtAnnotationKey records an RFC3339 expiry on a Secret holding a
// generated GitHub App token, so it can be renewed before it lapses.
const TokenExpiresAtAnnotationKey = GroupName + "/token-expires-at"

// TriggerResyncAnnotationKey makes a GitHubAppInstallationSet list its
// installations again when set to any non-empty value. The operator removes it
// once the sync has run, unless it was set again during the sync.
const TriggerResyncAnnotationKey = GroupName + "/resync"

// SuspendedByInstallationAnnotationKey marks a RenovateJob a
// GitHubAppInstallationSet suspended because its installation is suspended, so
// only that suspend is released when the installation is unsuspended.
const SuspendedByInstallationAnnotationKey = GroupName + "/suspended-by-installation"

// SharedInstallationsAnnotationKey records on a GitHubAppInstallationSet's
// hostRules Secret which installations its tokens were minted for, as a sorted,
// comma-separated list of id=login pairs. A different selection rebuilds the
// Secret before its tokens expire.
const SharedInstallationsAnnotationKey = GroupName + "/shared-installations"

// UnsharedInstallationsAnnotationKey records on a hostRules Secret the selected
// installations whose token failed to mint, in the format of
// SharedInstallationsAnnotationKey, so every reconcile retries them.
const UnsharedInstallationsAnnotationKey = GroupName + "/unshared-installations"
