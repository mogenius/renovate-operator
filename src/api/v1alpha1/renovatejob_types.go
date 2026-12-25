// Package v1alpha1 contains API Schema definitions for the renovate v1alpha1 API group
// +kubebuilder:object:generate=true
// +groupName=renovate-operator.mogenius.com
package v1alpha1

import (
	"maps"
	"strings"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// RenovateJobSpec defines the desired state of RenovateJob
// +kubebuilder:validation:XValidation:rule="!has(self.githubAppReference) || !has(self.provider) || self.provider.name.lowerAscii() == 'github'",message="githubAppReference requires provider.name github"
type RenovateJobSpec struct {
	// TemplateRef inherits shared configuration from a RenovateJobTemplate (in the
	// same namespace) or a cluster-scoped ClusterRenovateJobTemplate. Fields set on
	// this RenovateJob override the template's per field; fields left unset are
	// inherited. A templateRef set on a template itself is ignored: templates do not
	// nest.
	// +optional
	TemplateRef *RenovateJobTemplateRef `json:"templateRef,omitempty"`
	// Cron schedule in standard cron format. Required, but may be inherited from
	// templateRef, so it can be left unset here.
	// +optional
	Schedule string `json:"schedule,omitempty"`
	// If true, the operator starts no new run for this RenovateJob: the schedule
	// does not fire, discovery is refused and queued projects are not dispatched.
	// Runs already in progress finish. Projects queued meanwhile, by webhooks,
	// the UI or annotation triggers, stay Scheduled and run once it is resumed.
	// A pointer so an unset value inherits from templateRef while an explicit false overrides an inherited true.
	// +optional
	Suspend *bool `json:"suspend,omitempty"`
	// Renovate Docker image to use. Required, but may be inherited from templateRef,
	// so it can be left unset here.
	// +optional
	Image string `json:"image,omitempty"`
	// Renovate Provider Information to fill "RENOVATE_ENDPOINT" and "RENOVATE_PLATFORM" environment variables in the renovate container.
	// Required, but may be inherited from templateRef, so it can be left unset here.
	// +optional
	Provider *RenovateProvider `json:"provider,omitempty"`
	// Filter to select which projects to process, will be concatenated using , separator
	DiscoveryFilters []string `json:"discoveryFilters,omitempty"`
	// Topics to discover projects from, will be concatenated using , separator
	DiscoverTopics []string `json:"discoverTopics,omitempty"`
	// If true, forked repositories discovered during autodiscovery will be excluded by querying the platform API.
	// A pointer so an unset value inherits from templateRef while an explicit false overrides an inherited true.
	// +optional
	SkipForks *bool `json:"skipForks,omitempty"`
	// If true, repositories marked for delayed deletion (pending deletion) will be excluded by querying the platform API. Only GitLab exposes this state.
	// A pointer so an unset value inherits from templateRef while an explicit false overrides an inherited true.
	// +optional
	SkipPendingDeletion *bool `json:"skipPendingDeletion,omitempty"`
	// Reference to the secret containing the renovate config
	SecretRef string `json:"secretRef,omitempty"`
	// Renovate configuration file for the job pods
	// +optional
	RenovateConfig *RenovateJobConfig `json:"renovateConfig,omitempty"`
	// Additional environment variables to set in the renovate container
	ExtraEnv []corev1.EnvVar `json:"extraEnv,omitempty"`
	// Additional environment variable sources to set in the renovate container
	ExtraEnvFrom []corev1.EnvFromSource `json:"extraEnvFrom,omitempty"`
	// Maximum number of projects to process in parallel. Required, but may be
	// inherited from templateRef, so it can be left unset here.
	// +optional
	Parallelism int32 `json:"parallelism,omitempty"`
	// Resource requirements for the renovate container
	Resources corev1.ResourceRequirements `json:"resources,omitempty"`
	// Node selector for scheduling the resulting pod
	NodeSelector map[string]string `json:"nodeSelector,omitempty"`
	// Affinity settings for scheduling the resulting pod
	Affinity *corev1.Affinity `json:"affinity,omitempty"`
	// Tolerations for scheduling the resulting pod
	Tolerations []corev1.Toleration `json:"tolerations,omitempty"`
	// Topology spread constraints for scheduling the resulting pod
	TopologySpreadConstraints []corev1.TopologySpreadConstraint `json:"topologySpreadConstraints,omitempty"`
	// PriorityClassName for the resulting pod, used to set the pod's scheduling priority.
	// +optional
	PriorityClassName string `json:"priorityClassName,omitempty"`
	// Settings for the serviceaccount the renovate pod should use
	ServiceAccount *RenovateJobServiceAccount `json:"serviceAccount,omitempty"`
	// Metadata that shall be applied to the resulting pod
	Metadata *RenovateJobMetadata `json:"metadata,omitempty"`
	// Security context for the resulting pod and container
	SecurityContext *RenovateJobSecurityContext `json:"securityContext,omitempty"`
	// Configuration for webhooks to trigger renovate runs
	Webhook *RenovateWebhook `json:"webhook,omitempty"`
	// Additional volumes to mount in the renovate pods.
	// hostPath is rejected: it would give the pod the node's filesystem
	// +kubebuilder:validation:MaxItems=64
	// +kubebuilder:validation:XValidation:rule="self.all(v, !has(v.hostPath))",message="hostPath volumes are not allowed on RenovateJob pods"
	ExtraVolumes []corev1.Volume `json:"extraVolumes,omitempty"`
	// Additional volume mounts for the renovate pods
	// +kubebuilder:validation:MaxItems=64
	ExtraVolumeMounts []corev1.VolumeMount `json:"extraVolumeMounts,omitempty"`
	// Init containers to run before the main renovate container in discovery and executor pods.
	// privileged and allowPrivilegeEscalation are rejected: both hand the pod a route off the node.
	// Names must be unique and must not be renovate or discovery, the main containers' names.
	// +optional
	// +listType=map
	// +listMapKey=name
	// +kubebuilder:validation:MaxItems=64
	// +kubebuilder:validation:XValidation:rule="self.all(c, c.name != 'renovate' && c.name != 'discovery')",message="initContainers must not be named renovate or discovery"
	// +kubebuilder:validation:XValidation:rule="self.all(c, !has(c.securityContext) || !has(c.securityContext.privileged) || !c.securityContext.privileged)",message="privileged initContainers are not allowed on RenovateJob pods"
	// +kubebuilder:validation:XValidation:rule="self.all(c, !has(c.securityContext) || !has(c.securityContext.allowPrivilegeEscalation) || !c.securityContext.allowPrivilegeEscalation)",message="allowPrivilegeEscalation is not allowed on RenovateJob initContainers"
	InitContainers []corev1.Container `json:"initContainers,omitempty"`
	// Image pull secrets for the renovate pods
	ImagePullSecrets []corev1.LocalObjectReference `json:"imagePullSecrets,omitempty"`
	// Image pull policy for the renovate containers. Defaults to the Kubernetes default
	// (Always for :latest or untagged images, IfNotPresent otherwise)
	// +kubebuilder:validation:Enum=Always;Never;IfNotPresent
	// +optional
	ImagePullPolicy corev1.PullPolicy `json:"imagePullPolicy,omitempty"`
	// DNS Policy for the renovate pods
	DNSPolicy corev1.DNSPolicy `json:"dnsPolicy,omitempty"`
	// Access control for this RenovateJob in the web UI when authentication is
	// enabled. If empty or not set, the job is hidden from all users.
	// +optional
	Access *RenovateJobAccess `json:"access,omitempty"`
	// Configuration for the scratch volume
	// +optional
	ScratchVolume *RenovateJobScratchVolume `json:"scratchVolume,omitempty"`
	// Reference to a Github App for authentication, this will automatically mount a secret with
	// RENOVATE_TOKEN
	GithubAppReference *GithubAppReference `json:"githubAppReference,omitempty"`
	// RuntimeClassName for the resulting pod, used to select a non-default container runtime
	// +optional
	RuntimeClassName *string `json:"runtimeClassName,omitempty"`
}

// Renovate configuration file source for the job pods
// +kubebuilder:validation:XValidation:rule="has(self.inline) != has(self.configMapRef)",message="exactly one of inline and configMapRef must be set"
type RenovateJobConfig struct {
	// Inline Renovate configuration, written to a ConfigMap owned by the RenovateJob
	// +optional
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=262144
	Inline string `json:"inline,omitempty"`
	// File name the inline configuration is mounted as; the extension tells Renovate the format. Defaults to "config.js". Ignored with configMapRef.
	// +optional
	// +kubebuilder:validation:MaxLength=253
	// +kubebuilder:validation:Pattern=`^[a-zA-Z0-9._-]+\.(js|cjs|mjs|json|json5)$`
	FileName string `json:"fileName,omitempty"`
	// Reference to a key in an existing ConfigMap holding the configuration file
	// +optional
	ConfigMapRef *RenovateConfigMapKeyReference `json:"configMapRef,omitempty"`
}

// reference to a ConfigMap and key holding a Renovate configuration file
type RenovateConfigMapKeyReference struct {
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=253
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$`
	Name string `json:"name"`
	// Key holding the configuration file, also used as the mounted file name
	// +kubebuilder:validation:MaxLength=253
	// +kubebuilder:validation:Pattern=`^[a-zA-Z0-9._-]+\.(js|cjs|mjs|json|json5)$`
	Key string `json:"key"`
}

// access control for a RenovateJob in the web UI.
//
// Inheritance is per field: a field left unset takes the operator-wide default
// (DEFAULT_READER_GROUPS, DEFAULT_ADMIN_GROUPS, DEFAULT_READER_USERS,
// DEFAULT_ADMIN_USERS, DEFAULT_ANONYMOUS_READ, DEFAULT_ANONYMOUS_READ_LOGS). A
// field that IS set **replaces** the default for that field rather than adding
// to it, so listing one group here drops every default group, and setting
// anonymousRead: false revokes an enabled default. Fields left unset are
// unaffected by the ones that are set.
type RenovateJobAccess struct {
	// Groups allowed to view this RenovateJob without triggering, cancelling or
	// reconfiguring anything.
	// +optional
	ReaderGroups []string `json:"readerGroups,omitempty"`
	// Groups allowed to view this RenovateJob and to trigger, cancel and
	// reconfigure its runs.
	// +optional
	AdminGroups []string `json:"adminGroups,omitempty"`
	// Individual users allowed to view this RenovateJob, named by the email or
	// username their identity provider reports. Compared case-insensitively.
	// +optional
	ReaderUsers []string `json:"readerUsers,omitempty"`
	// Individual users allowed to view this RenovateJob and to trigger, cancel
	// and reconfigure its runs. See ReaderUsers for how a user is matched.
	// +optional
	AdminUsers []string `json:"adminUsers,omitempty"`
	// If true, this RenovateJob is readable without a session. Grants read access
	// to every visitor, which group matches can only extend.
	// +optional
	AnonymousRead *bool `json:"anonymousRead,omitempty"`
	// If true, visitors that only hold anonymous read access may also stream
	// Renovate logs. Has no effect unless AnonymousRead is in effect. Renovate
	// logs are unredacted, so this is opt-in separately from AnonymousRead.
	// +optional
	AnonymousReadLogs *bool `json:"anonymousReadLogs,omitempty"`
}

type RenovateJobScratchVolume struct {
	// If enabled a scratch volume will be created and RENOVATE_BASE_DIR will be set accordingly
	// +kubebuilder:default=true
	// +optional
	Enabled bool `json:"enabled"`
	// Path within the container where the scratch volume will be mounted, RENOVATE_BASE_DIR will be set to this path.
	// +kubebuilder:default="/tmp"
	// +optional
	Path string `json:"path"`
	// Ephemeral uses a Kubernetes generic ephemeral volume for scratch (volume.ephemeral).
	// When set, Medium and SizeLimit are ignored.
	Ephemeral *corev1.EphemeralVolumeSource `json:"ephemeral,omitempty"`
	// Medium for the emptyDir volume. Ignored when Ephemeral is set.
	// Empty uses the node's default medium; Memory uses a tmpfs (corev1.StorageMediumMemory).
	Medium corev1.StorageMedium `json:"medium,omitempty"`
	// SizeLimit caps how large the emptyDir may grow (Kubernetes emptyDir.sizeLimit). Ignored when Ephemeral is set.
	SizeLimit *resource.Quantity `json:"sizeLimit,omitempty"`
}

// configuration regarding serviceaccounts for the resulting pod
type RenovateJobServiceAccount struct {
	AutomountServiceAccountToken *bool  `json:"automountServiceAccountToken,omitempty"`
	Name                         string `json:"name,omitempty"`
}

type GithubAppReference struct {
	SecretName              string `json:"secretName"`
	AppIdSecretKey          string `json:"appIdSecretKey"`
	InstallationIdSecretKey string `json:"installationIdSecretKey"`
	PemSecretKey            string `json:"pemSecretKey"`
	// Secret holding a Renovate additional config file with hostRules, mounted
	// read-only and passed to Renovate as RENOVATE_ADDITIONAL_CONFIG_FILE. Set
	// by a GitHubAppInstallationSet with hostRules enabled.
	// +optional
	HostRulesSecretName string `json:"hostRulesSecretName,omitempty"`
}

// security context for either the pod or the container.
// Fields left unset keep the operator's hardened defaults; setting one field does not
// discard the others.
type RenovateJobSecurityContext struct {
	Pod *corev1.PodSecurityContext `json:"pod,omitempty"`
	// Container security context. privileged and allowPrivilegeEscalation are rejected
	// outright: both hand the pod a route off the node, which no Renovate use case
	// needs. Running as root is governed by the operator's policy.allowRootUser
	// instead, since a custom image may legitimately need it.
	// +kubebuilder:validation:XValidation:rule="!has(self.privileged) || !self.privileged",message="privileged containers are not allowed on RenovateJob pods"
	// +kubebuilder:validation:XValidation:rule="!has(self.allowPrivilegeEscalation) || !self.allowPrivilegeEscalation",message="allowPrivilegeEscalation is not allowed on RenovateJob pods"
	Container *corev1.SecurityContext `json:"container,omitempty"`
}

// configuration for webhooks that can be used to trigger renovate runs
type RenovateWebhook struct {
	Enabled bool `json:"enabled"`
	// Externally reachable base URL of the operator's webhook server for this
	// job, e.g. https://renovate.example.com. The platform-specific path is
	// appended to it. Takes precedence over the operator-wide
	// WEBHOOK_BASE_URL environment variable, which is used when this is empty.
	// Set it when a platform needs a different hostname to reach the operator
	// than the operator-wide default provides.
	// +optional
	// +kubebuilder:validation:Pattern=`^https?://[^?#]+$`
	BaseURL string `json:"baseUrl,omitempty"`
	// Platform events that trigger a Renovate run for the repository. When
	// set, replaces the operator-wide WEBHOOK_TRIGGER_ON_EVENT setting as a
	// whole; when unset, that setting applies (default: every pullRequest and
	// issues event, no push or checkSuite event).
	// +optional
	TriggerOnEvent *WebhookTriggerEvents `json:"triggerOnEvent,omitempty"`
	Authentication *RenovateWebhookAuth  `json:"authentication,omitempty"`
	Sync           *RenovateWebhookSync  `json:"sync,omitempty"`
}

// configuration for syncing webhooks onto the repositories discovered for this
// job.
type RenovateWebhookSync struct {
	// Flag to enable the automatic repo webhook sync
	Enabled bool `json:"enabled"`
	// Optional reference to a secret key holding the platform token used for
	// webhook management. When not set, the job's platform token
	// (spec.secretRef or spec.githubAppReference) is used. If key is empty,
	// the common Renovate token key names are tried.
	// +optional
	SecretRef *RenovateSecretKeyReference `json:"secretRef,omitempty"`
}

// authentication configuration for webhooks
type RenovateWebhookAuth struct {
	Enabled   bool                        `json:"enabled"`
	SecretRef *RenovateSecretKeyReference `json:"secretRef,omitempty"`
}

// reference to a secret and key
type RenovateSecretKeyReference struct {
	Name string `json:"name,omitempty"`
	Key  string `json:"key,omitempty"`
}

// metadata that shall be applied to the resulting pod
type RenovateJobMetadata struct {
	Labels      map[string]string `json:"labels,omitempty"`
	Annotations map[string]string `json:"annotations,omitempty"`
}

/*
Renovate Provider Information
This will be used to fill "RENOVATE_ENDPOINT" and "RENOVATE_PLATFORM" environment variables in the renovate container
*/
type RenovateProvider struct {
	Name string `json:"name"`
	// Endpoint is the platform API base URL. Its host must be listed in the
	// operator's policy.allowedHosts, otherwise the job is refused.
	// +kubebuilder:validation:Pattern=`^https?://[^?#]+$`
	Endpoint string `json:"endpoint,omitempty"`
	// PublicEndpoint is the externally reachable URL for the provider, used only for UI links.
	// When set, this overrides Endpoint for dashboard links while Endpoint continues to be
	// used for Renovate API calls and cloning. Defaults to Endpoint when omitted.
	// Its host must be listed in the operator's policy.allowedHosts.
	// +kubebuilder:validation:Pattern=`^https?://[^?#]+$`
	PublicEndpoint string `json:"publicEndpoint,omitempty"`
}

// RenovateJobStatus defines the observed state of RenovateJob
// +kubebuilder:object:root=true
type RenovateJobStatus struct {
	// Conditions holds the observed state of the RenovateJob. The operator sets the
	// "Accepted" condition to False when the job violates the operator's policy, with
	// a reason and a message naming the value to fix; nothing runs while it is False.
	// +optional
	// +patchMergeKey=type
	// +patchStrategy=merge
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty" patchStrategy:"merge" patchMergeKey:"type"`
}

// ConditionAccepted reports whether the RenovateJob passes the operator's policy.
const ConditionAccepted = "Accepted"

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Schedule",type=string,JSONPath=`.spec.schedule`
// +kubebuilder:printcolumn:name="Suspend",type=boolean,JSONPath=`.spec.suspend`
// +kubebuilder:printcolumn:name="Provider",type=string,JSONPath=`.spec.provider.name`
// +kubebuilder:printcolumn:name="Accepted",type=string,JSONPath=`.status.conditions[?(@.type=="Accepted")].status`
// +kubebuilder:printcolumn:name="Reason",type=string,priority=1,JSONPath=`.status.conditions[?(@.type=="Accepted")].reason`
type RenovateJob struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   RenovateJobSpec   `json:"spec,omitempty"`
	Status RenovateJobStatus `json:"status,omitempty"`
}

// DeepCopyInto deep copies a RenovateJobScratchVolume into out.
func (in *RenovateJobScratchVolume) DeepCopyInto(out *RenovateJobScratchVolume) {
	*out = *in
	if in.SizeLimit != nil {
		sl := in.SizeLimit.DeepCopy()
		out.SizeLimit = &sl
	}
	if in.Ephemeral != nil {
		out.Ephemeral = new(corev1.EphemeralVolumeSource)
		in.Ephemeral.DeepCopyInto(out.Ephemeral)
	}
}

// DeepCopyInto deep copies a RenovateJobAccess into out.
func (in *RenovateJobAccess) DeepCopyInto(out *RenovateJobAccess) {
	*out = *in
	if in.ReaderGroups != nil {
		out.ReaderGroups = make([]string, len(in.ReaderGroups))
		copy(out.ReaderGroups, in.ReaderGroups)
	}
	if in.AdminGroups != nil {
		out.AdminGroups = make([]string, len(in.AdminGroups))
		copy(out.AdminGroups, in.AdminGroups)
	}
	if in.ReaderUsers != nil {
		out.ReaderUsers = make([]string, len(in.ReaderUsers))
		copy(out.ReaderUsers, in.ReaderUsers)
	}
	if in.AdminUsers != nil {
		out.AdminUsers = make([]string, len(in.AdminUsers))
		copy(out.AdminUsers, in.AdminUsers)
	}
	if in.AnonymousRead != nil {
		out.AnonymousRead = new(bool)
		*out.AnonymousRead = *in.AnonymousRead
	}
	if in.AnonymousReadLogs != nil {
		out.AnonymousReadLogs = new(bool)
		*out.AnonymousReadLogs = *in.AnonymousReadLogs
	}
}

// DeepCopyInto deep copies a RenovateJobSpec into out. Shared by RenovateJob and
// the template types.
func (in *RenovateJobSpec) DeepCopyInto(out *RenovateJobSpec) {
	*out = *in
	if in.TemplateRef != nil {
		out.TemplateRef = new(RenovateJobTemplateRef)
		*out.TemplateRef = *in.TemplateRef
	}
	if in.Provider != nil {
		out.Provider = new(RenovateProvider)
		*out.Provider = *in.Provider
	}
	if in.DiscoveryFilters != nil {
		out.DiscoveryFilters = make([]string, len(in.DiscoveryFilters))
		copy(out.DiscoveryFilters, in.DiscoveryFilters)
	}
	if in.DiscoverTopics != nil {
		out.DiscoverTopics = make([]string, len(in.DiscoverTopics))
		copy(out.DiscoverTopics, in.DiscoverTopics)
	}
	if in.SkipForks != nil {
		out.SkipForks = new(bool)
		*out.SkipForks = *in.SkipForks
	}
	if in.SkipPendingDeletion != nil {
		out.SkipPendingDeletion = new(bool)
		*out.SkipPendingDeletion = *in.SkipPendingDeletion
	}
	if in.Suspend != nil {
		out.Suspend = new(bool)
		*out.Suspend = *in.Suspend
	}
	if in.RenovateConfig != nil {
		out.RenovateConfig = new(RenovateJobConfig)
		*out.RenovateConfig = *in.RenovateConfig
		if in.RenovateConfig.ConfigMapRef != nil {
			out.RenovateConfig.ConfigMapRef = new(RenovateConfigMapKeyReference)
			*out.RenovateConfig.ConfigMapRef = *in.RenovateConfig.ConfigMapRef
		}
	}
	if in.ExtraEnv != nil {
		out.ExtraEnv = make([]corev1.EnvVar, len(in.ExtraEnv))
		for i := range in.ExtraEnv {
			in.ExtraEnv[i].DeepCopyInto(&out.ExtraEnv[i])
		}
	}
	if in.ExtraEnvFrom != nil {
		out.ExtraEnvFrom = make([]corev1.EnvFromSource, len(in.ExtraEnvFrom))
		for i := range in.ExtraEnvFrom {
			in.ExtraEnvFrom[i].DeepCopyInto(&out.ExtraEnvFrom[i])
		}
	}
	in.Resources.DeepCopyInto(&out.Resources)
	if in.NodeSelector != nil {
		out.NodeSelector = make(map[string]string, len(in.NodeSelector))
		maps.Copy(out.NodeSelector, in.NodeSelector)
	}
	if in.Affinity != nil {
		out.Affinity = new(corev1.Affinity)
		in.Affinity.DeepCopyInto(out.Affinity)
	}
	if in.Tolerations != nil {
		out.Tolerations = make([]corev1.Toleration, len(in.Tolerations))
		for i := range in.Tolerations {
			in.Tolerations[i].DeepCopyInto(&out.Tolerations[i])
		}
	}
	if in.TopologySpreadConstraints != nil {
		out.TopologySpreadConstraints = make([]corev1.TopologySpreadConstraint, len(in.TopologySpreadConstraints))
		for i := range in.TopologySpreadConstraints {
			in.TopologySpreadConstraints[i].DeepCopyInto(&out.TopologySpreadConstraints[i])
		}
	}
	if in.ServiceAccount != nil {
		out.ServiceAccount = new(RenovateJobServiceAccount)
		*out.ServiceAccount = *in.ServiceAccount
		if in.ServiceAccount.AutomountServiceAccountToken != nil {
			out.ServiceAccount.AutomountServiceAccountToken = new(bool)
			*out.ServiceAccount.AutomountServiceAccountToken = *in.ServiceAccount.AutomountServiceAccountToken
		}
	}
	if in.Metadata != nil {
		out.Metadata = new(RenovateJobMetadata)
		*out.Metadata = *in.Metadata
		if in.Metadata.Labels != nil {
			out.Metadata.Labels = make(map[string]string, len(in.Metadata.Labels))
			maps.Copy(out.Metadata.Labels, in.Metadata.Labels)
		}
		if in.Metadata.Annotations != nil {
			out.Metadata.Annotations = make(map[string]string, len(in.Metadata.Annotations))
			maps.Copy(out.Metadata.Annotations, in.Metadata.Annotations)
		}
	}
	if in.SecurityContext != nil {
		out.SecurityContext = new(RenovateJobSecurityContext)
		if in.SecurityContext.Pod != nil {
			out.SecurityContext.Pod = new(corev1.PodSecurityContext)
			in.SecurityContext.Pod.DeepCopyInto(out.SecurityContext.Pod)
		}
		if in.SecurityContext.Container != nil {
			out.SecurityContext.Container = new(corev1.SecurityContext)
			in.SecurityContext.Container.DeepCopyInto(out.SecurityContext.Container)
		}
	}
	if in.Webhook != nil {
		out.Webhook = new(RenovateWebhook)
		*out.Webhook = *in.Webhook
		if in.Webhook.TriggerOnEvent != nil {
			out.Webhook.TriggerOnEvent = &WebhookTriggerEvents{
				PullRequest: append([]PullRequestTriggerEvent(nil), in.Webhook.TriggerOnEvent.PullRequest...),
				Issues:      append([]IssueTriggerEvent(nil), in.Webhook.TriggerOnEvent.Issues...),
				Push:        append([]PushTriggerEvent(nil), in.Webhook.TriggerOnEvent.Push...),
				CheckSuite:  append([]CheckSuiteTriggerEvent(nil), in.Webhook.TriggerOnEvent.CheckSuite...),
			}
		}
		if in.Webhook.Authentication != nil {
			out.Webhook.Authentication = new(RenovateWebhookAuth)
			*out.Webhook.Authentication = *in.Webhook.Authentication
			if in.Webhook.Authentication.SecretRef != nil {
				out.Webhook.Authentication.SecretRef = new(RenovateSecretKeyReference)
				*out.Webhook.Authentication.SecretRef = *in.Webhook.Authentication.SecretRef
			}
		}
		if in.Webhook.Sync != nil {
			out.Webhook.Sync = new(RenovateWebhookSync)
			*out.Webhook.Sync = *in.Webhook.Sync
			if in.Webhook.Sync.SecretRef != nil {
				out.Webhook.Sync.SecretRef = new(RenovateSecretKeyReference)
				*out.Webhook.Sync.SecretRef = *in.Webhook.Sync.SecretRef
			}
		}
	}
	if in.ExtraVolumes != nil {
		out.ExtraVolumes = make([]corev1.Volume, len(in.ExtraVolumes))
		for i := range in.ExtraVolumes {
			in.ExtraVolumes[i].DeepCopyInto(&out.ExtraVolumes[i])
		}
	}
	if in.ExtraVolumeMounts != nil {
		out.ExtraVolumeMounts = make([]corev1.VolumeMount, len(in.ExtraVolumeMounts))
		for i := range in.ExtraVolumeMounts {
			in.ExtraVolumeMounts[i].DeepCopyInto(&out.ExtraVolumeMounts[i])
		}
	}
	if in.InitContainers != nil {
		out.InitContainers = make([]corev1.Container, len(in.InitContainers))
		for i := range in.InitContainers {
			in.InitContainers[i].DeepCopyInto(&out.InitContainers[i])
		}
	}
	if in.ImagePullSecrets != nil {
		out.ImagePullSecrets = make([]corev1.LocalObjectReference, len(in.ImagePullSecrets))
		copy(out.ImagePullSecrets, in.ImagePullSecrets)
	}
	if in.Access != nil {
		out.Access = new(RenovateJobAccess)
		in.Access.DeepCopyInto(out.Access)
	}
	if in.ScratchVolume != nil {
		out.ScratchVolume = new(RenovateJobScratchVolume)
		in.ScratchVolume.DeepCopyInto(out.ScratchVolume)
	}
	if in.GithubAppReference != nil {
		out.GithubAppReference = new(GithubAppReference)
		*out.GithubAppReference = *in.GithubAppReference
	}
	if in.RuntimeClassName != nil {
		out.RuntimeClassName = new(string)
		*out.RuntimeClassName = *in.RuntimeClassName
	}
}

// DeepCopy returns a deep copy of the RenovateJobSpec.
func (in *RenovateJobSpec) DeepCopy() *RenovateJobSpec {
	if in == nil {
		return nil
	}
	out := new(RenovateJobSpec)
	in.DeepCopyInto(out)
	return out
}

// DeepCopyInto deep copies a RenovateJobStatus into out.
func (in *RenovateJobStatus) DeepCopyInto(out *RenovateJobStatus) {
	*out = *in
	if in.Conditions != nil {
		out.Conditions = make([]metav1.Condition, len(in.Conditions))
		for i := range in.Conditions {
			in.Conditions[i].DeepCopyInto(&out.Conditions[i])
		}
	}
}

// DeepCopyInto deep copies a RenovateJob into out.
func (in *RenovateJob) DeepCopyInto(out *RenovateJob) {
	*out = *in
	out.TypeMeta = in.TypeMeta
	in.ObjectMeta.DeepCopyInto(&out.ObjectMeta)
	in.Spec.DeepCopyInto(&out.Spec)
	in.Status.DeepCopyInto(&out.Status)
}

// DeepCopy returns a deep copy of the RenovateJob.
func (in *RenovateJob) DeepCopy() *RenovateJob {
	if in == nil {
		return nil
	}
	out := new(RenovateJob)
	in.DeepCopyInto(out)
	return out
}

func (in *RenovateJob) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	return in.DeepCopy()
}

// unique name for a renovatejob ${name}-${namespace}
func (in *RenovateJob) Fullname() string {
	return in.Name + "-" + in.Namespace
}

func (in *RenovateProvider) Is(provider string) bool {
	if in == nil {
		return false
	}
	return strings.EqualFold(in.Name, provider)
}

// GetSkipForks reports the resolved SkipForks value, treating an unset pointer as false.
func (in *RenovateJobSpec) GetSkipForks() bool {
	return in.SkipForks != nil && *in.SkipForks
}

// GetSkipPendingDeletion reports the resolved SkipPendingDeletion value, treating an unset pointer as false.
func (in *RenovateJobSpec) GetSkipPendingDeletion() bool {
	return in.SkipPendingDeletion != nil && *in.SkipPendingDeletion
}

// GetSuspend reports the resolved Suspend value, treating an unset pointer as false.
func (in *RenovateJobSpec) GetSuspend() bool {
	return in.Suspend != nil && *in.Suspend
}

type RenovateJobList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []RenovateJob `json:"items"`
}

func (in *RenovateJobList) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := new(RenovateJobList)
	*out = *in
	if in.Items != nil {
		out.Items = make([]RenovateJob, len(in.Items))
		for i := range in.Items {
			in.Items[i].DeepCopyInto(&out.Items[i])
		}
	}
	return out
}
