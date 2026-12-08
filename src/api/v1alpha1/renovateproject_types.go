package v1alpha1

import (
	"slices"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// PRAction represents what happened to a PR in a Renovate run.
type PRAction string

const (
	PRActionAutomerged    PRAction = "automerged"
	PRActionCreated       PRAction = "created"
	PRActionUpdated       PRAction = "updated"
	PRActionNeedsApproval PRAction = "needs-approval"
	PRActionUnchanged     PRAction = "unchanged"
)

// PRDetail represents a single PR found in Renovate logs.
type PRDetail struct {
	Branch string   `json:"branch"`
	Number int      `json:"number,omitempty"`
	Title  string   `json:"title,omitempty"`
	Action PRAction `json:"action"`
}

// PRActivity contains aggregate counts and individual details of PR activity from a run.
type PRActivity struct {
	Automerged    int        `json:"automerged"`
	Created       int        `json:"created"`
	Updated       int        `json:"updated"`
	NeedsApproval int        `json:"needsApproval"`
	Unchanged     int        `json:"unchanged"`
	PRs           []PRDetail `json:"prs,omitempty"`
	Truncated     bool       `json:"truncated,omitempty"`
}

// LogIssueCategory says what a warning or error from Renovate logs is about, so the UI can
// tell a broken repository config apart from a registry outage or a deprecation notice.
type LogIssueCategory string

const (
	// LogIssueCategoryConfig: the repository's Renovate config, or a preset it extends.
	LogIssueCategoryConfig LogIssueCategory = "config"
	// LogIssueCategoryDeprecation: works today, will stop working in a later Renovate version.
	LogIssueCategoryDeprecation LogIssueCategory = "deprecation"
	// LogIssueCategoryPlatform: authentication, permissions or rate limits of the Git platform
	// or a registry.
	LogIssueCategoryPlatform LogIssueCategory = "platform"
	// LogIssueCategoryLookup: a dependency's versions could not be looked up.
	LogIssueCategoryLookup LogIssueCategory = "lookup"
	// LogIssueCategoryBranches: creating or updating a branch, a lock file or another artifact failed.
	LogIssueCategoryBranches LogIssueCategory = "branches"
	// LogIssueCategoryOther: not recognised, including lines without a message.
	LogIssueCategoryOther LogIssueCategory = "other"
)

// LogIssue represents a single warning or error from Renovate logs.
type LogIssue struct {
	Level   int    `json:"level"`
	Message string `json:"message"`
	// Category is empty on statuses written before issues were categorised.
	Category LogIssueCategory `json:"category,omitempty"`
}

// LogIssues contains aggregate counts and individual issue messages from a Renovate run.
type LogIssues struct {
	WarnCount          int   `json:"warnCount"`
	ErrorCount         int   `json:"errorCount"`
	HasConfigMigration *bool `json:"hasConfigMigration,omitempty"`
	// CategoryCounts counts every warning and error line by category, like WarnCount and
	// ErrorCount do, so it also covers the lines Issues leaves out. Its values add up to
	// WarnCount + ErrorCount.
	CategoryCounts map[LogIssueCategory]int `json:"categoryCounts,omitempty"`
	Issues         []LogIssue               `json:"issues,omitempty"`
	Truncated      bool                     `json:"truncated,omitempty"`
	// AbandonedCount is the number of dependencies Renovate flagged as abandoned
	// (abandonmentThreshold). Nil when the run logged neither a report with looked-up
	// dependencies nor debug logs, so the count is unknown.
	AbandonedCount *int `json:"abandonedCount,omitempty"`
	// AbandonedDependencies lists abandoned dependencies as "datasource/package",
	// sorted and capped; AbandonedCount exceeding its length means it was truncated.
	AbandonedDependencies []string `json:"abandonedDependencies,omitempty"`
}

type RenovateProjectStatus string

const (
	JobStatusScheduled RenovateProjectStatus = "scheduled"
	JobStatusRunning   RenovateProjectStatus = "running"
	JobStatusCompleted RenovateProjectStatus = "completed"
	JobStatusFailed    RenovateProjectStatus = "failed"
	JobStatusCancelled RenovateProjectStatus = "cancelled"
)

type RenovateExecutionOptions struct {
	// If true, the renovate job will be executed with RENOVATE_LOG_LEVEL=debug
	Debug bool `json:"debug,omitempty"`
	// If set, the renovate job runs once against this branch instead of the repository's
	// base branches, using the Renovate config found on that branch. Such a run is always
	// a dry run (RENOVATE_DRY_RUN=full).
	// +kubebuilder:validation:MaxLength=250
	// +kubebuilder:validation:Pattern=`^[A-Za-z0-9][A-Za-z0-9._/-]*$`
	BaseBranch string `json:"baseBranch,omitempty"`
	// If true, the renovate job will be executed with RENOVATE_DRY_RUN=full
	DryRun bool `json:"dryRun,omitempty"`
}

// RenovateProjectSpec contains the immutable identity of the tracked repository.
type RenovateProjectSpec struct {
	// Project is the full repository name as reported by the git platform (e.g. "org/repo").
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="project is immutable"
	Project string `json:"project"`
}

// RenovateProjectState captures the runtime status of one Renovate run for this repository.
type RenovateProjectState struct {
	// LastTransition records when the project most recently changed state.
	LastTransition       metav1.Time               `json:"lastTransition,omitempty"`
	Duration             *string                   `json:"duration,omitempty"`
	Status               RenovateProjectStatus     `json:"status"`
	Priority             int32                     `json:"priority,omitempty"`
	RenovateResultStatus *string                   `json:"renovateResultStatus,omitempty"`
	PRActivity           *PRActivity               `json:"prActivity,omitempty"`
	LogIssues            *LogIssues                `json:"logIssues,omitempty"`
	ExecutionOptions     *RenovateExecutionOptions `json:"executionOptions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced,shortName=rp
// +kubebuilder:printcolumn:name="Job",type=string,JSONPath=`.metadata.labels.renovate-operator\.mogenius\.com/renovatejob`
// +kubebuilder:printcolumn:name="Project",type=string,JSONPath=`.spec.project`
// +kubebuilder:printcolumn:name="Status",type=string,JSONPath=`.status.status`
// +kubebuilder:printcolumn:name="Last Transition",type=date,JSONPath=`.status.lastTransition`
type RenovateProject struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   RenovateProjectSpec  `json:"spec,omitempty"`
	Status RenovateProjectState `json:"status,omitempty"`
}

type RenovateProjectList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []RenovateProject `json:"items"`
}

func (in *RenovateProject) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := new(RenovateProject)
	in.DeepCopyInto(out)
	return out
}

func (in *RenovateProject) DeepCopyInto(out *RenovateProject) {
	*out = *in
	in.ObjectMeta.DeepCopyInto(&out.ObjectMeta)
	if in.Status.Duration != nil {
		out.Status.Duration = new(string)
		*out.Status.Duration = *in.Status.Duration
	}
	if in.Status.RenovateResultStatus != nil {
		out.Status.RenovateResultStatus = new(string)
		*out.Status.RenovateResultStatus = *in.Status.RenovateResultStatus
	}
	if in.Status.PRActivity != nil {
		out.Status.PRActivity = new(PRActivity)
		*out.Status.PRActivity = *in.Status.PRActivity
		if in.Status.PRActivity.PRs != nil {
			out.Status.PRActivity.PRs = make([]PRDetail, len(in.Status.PRActivity.PRs))
			copy(out.Status.PRActivity.PRs, in.Status.PRActivity.PRs)
		}
	}
	if in.Status.LogIssues != nil {
		out.Status.LogIssues = new(LogIssues)
		*out.Status.LogIssues = *in.Status.LogIssues
		if in.Status.LogIssues.HasConfigMigration != nil {
			out.Status.LogIssues.HasConfigMigration = new(bool)
			*out.Status.LogIssues.HasConfigMigration = *in.Status.LogIssues.HasConfigMigration
		}
		if in.Status.LogIssues.CategoryCounts != nil {
			out.Status.LogIssues.CategoryCounts = make(map[LogIssueCategory]int, len(in.Status.LogIssues.CategoryCounts))
			for category, count := range in.Status.LogIssues.CategoryCounts {
				out.Status.LogIssues.CategoryCounts[category] = count
			}
		}
		if in.Status.LogIssues.Issues != nil {
			out.Status.LogIssues.Issues = make([]LogIssue, len(in.Status.LogIssues.Issues))
			copy(out.Status.LogIssues.Issues, in.Status.LogIssues.Issues)
		}
		if in.Status.LogIssues.AbandonedCount != nil {
			out.Status.LogIssues.AbandonedCount = new(*in.Status.LogIssues.AbandonedCount)
		}
		out.Status.LogIssues.AbandonedDependencies = slices.Clone(in.Status.LogIssues.AbandonedDependencies)
	}
	if in.Status.ExecutionOptions != nil {
		out.Status.ExecutionOptions = new(RenovateExecutionOptions)
		*out.Status.ExecutionOptions = *in.Status.ExecutionOptions
	}
}

func (in *RenovateProjectList) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := new(RenovateProjectList)
	*out = *in
	if in.Items != nil {
		out.Items = make([]RenovateProject, len(in.Items))
		for i := range in.Items {
			in.Items[i].DeepCopyInto(&out.Items[i])
		}
	}
	return out
}
