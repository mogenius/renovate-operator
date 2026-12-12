package v1alpha1

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
)

func ptr[T any](v T) *T { return &v }

func TestMergeTemplateSpec_InheritsUnsetFields(t *testing.T) {
	base := RenovateJobSpec{
		Schedule:        "0 */6 * * *",
		Image:           "renovate/renovate:latest",
		Parallelism:     4,
		Provider:        &RenovateProvider{Name: "github"},
		SecretRef:       "shared-secret",
		ExtraEnv:        []corev1.EnvVar{{Name: "LOG_LEVEL", Value: "debug"}},
		InitContainers:  []corev1.Container{{Name: "seed-containerbase", Image: "renovate/renovate:latest"}},
		SkipForks:       ptr(true),
		ImagePullPolicy: corev1.PullAlways,
	}
	overlay := RenovateJobSpec{
		// Only the per-job bits are set; everything else inherits.
		DiscoveryFilters: []string{"org/*"},
	}

	got := MergeTemplateSpec(base, overlay)

	if got.Schedule != "0 */6 * * *" {
		t.Errorf("schedule: expected inherited value, got %q", got.Schedule)
	}
	if got.Image != "renovate/renovate:latest" {
		t.Errorf("image: expected inherited value, got %q", got.Image)
	}
	if got.Parallelism != 4 {
		t.Errorf("parallelism: expected inherited 4, got %d", got.Parallelism)
	}
	if got.SecretRef != "shared-secret" {
		t.Errorf("secretRef: expected inherited value, got %q", got.SecretRef)
	}
	if got.SkipForks == nil || !*got.SkipForks {
		t.Errorf("skipForks: expected inherited true, got %v", got.SkipForks)
	}
	if got.ImagePullPolicy != corev1.PullAlways {
		t.Errorf("imagePullPolicy: expected inherited Always, got %q", got.ImagePullPolicy)
	}
	if len(got.DiscoveryFilters) != 1 || got.DiscoveryFilters[0] != "org/*" {
		t.Errorf("discoveryFilters: expected the job's own value, got %v", got.DiscoveryFilters)
	}
	if len(got.ExtraEnv) != 1 || got.ExtraEnv[0].Name != "LOG_LEVEL" {
		t.Errorf("extraEnv: expected inherited value, got %v", got.ExtraEnv)
	}
	if len(got.InitContainers) != 1 || got.InitContainers[0].Name != "seed-containerbase" {
		t.Errorf("initContainers: expected inherited value, got %v", got.InitContainers)
	}
}

func TestMergeTemplateSpec_OverlayReplacesPerField(t *testing.T) {
	base := RenovateJobSpec{
		Schedule:       "0 */6 * * *",
		Image:          "renovate/renovate:37",
		Parallelism:    4,
		ExtraEnv:       []corev1.EnvVar{{Name: "FROM_TEMPLATE", Value: "1"}},
		InitContainers: []corev1.Container{{Name: "from-template", Image: "alpine:3.20"}},
		SkipForks:      ptr(true),
	}
	overlay := RenovateJobSpec{
		Schedule:        "*/5 * * * *",
		Image:           "renovate/renovate:38",
		Parallelism:     1,
		ExtraEnv:        []corev1.EnvVar{{Name: "FROM_JOB", Value: "1"}},
		InitContainers:  []corev1.Container{{Name: "from-job", Image: "busybox:1.36"}},
		SkipForks:       ptr(false),
		ImagePullPolicy: corev1.PullNever,
	}

	got := MergeTemplateSpec(base, overlay)

	if got.ImagePullPolicy != corev1.PullNever {
		t.Errorf("imagePullPolicy: expected override, got %q", got.ImagePullPolicy)
	}

	if got.Schedule != "*/5 * * * *" {
		t.Errorf("schedule: expected override, got %q", got.Schedule)
	}
	if got.Image != "renovate/renovate:38" {
		t.Errorf("image: expected override, got %q", got.Image)
	}
	if got.Parallelism != 1 {
		t.Errorf("parallelism: expected override 1, got %d", got.Parallelism)
	}
	// A whole-list replace, not a merge: the template's entry must be gone.
	if len(got.ExtraEnv) != 1 || got.ExtraEnv[0].Name != "FROM_JOB" {
		t.Errorf("extraEnv: expected the job's list to replace the template's, got %v", got.ExtraEnv)
	}
	if len(got.InitContainers) != 1 || got.InitContainers[0].Name != "from-job" {
		t.Errorf("initContainers: expected the job's list to replace the template's, got %v", got.InitContainers)
	}
	// The whole reason skipForks is a pointer: an explicit false must override an inherited true.
	if got.SkipForks == nil || *got.SkipForks {
		t.Errorf("skipForks: expected explicit false to override inherited true, got %v", got.SkipForks)
	}
}

func TestMergeTemplateSpec_DoesNotMutateInputs(t *testing.T) {
	base := RenovateJobSpec{
		ExtraEnv: []corev1.EnvVar{{Name: "A"}},
		InitContainers: []corev1.Container{
			{
				Name:         "from-template",
				VolumeMounts: []corev1.VolumeMount{{Name: "v", MountPath: "/mnt/template"}},
			},
		},
	}
	overlay := RenovateJobSpec{DiscoveryFilters: []string{"x"}}

	got := MergeTemplateSpec(base, overlay)

	if len(got.InitContainers) != 1 || len(got.InitContainers[0].VolumeMounts) != 1 {
		t.Fatalf("expected merged initContainer with 1 volumeMount, got %+v", got.InitContainers)
	}

	got.ExtraEnv[0].Name = "MUTATED"
	got.DiscoveryFilters[0] = "mutated"
	got.InitContainers[0].Name = "mutated"
	got.InitContainers[0].VolumeMounts[0].MountPath = "/mutated"

	if base.ExtraEnv[0].Name != "A" {
		t.Error("merge aliased the template's ExtraEnv slice")
	}
	if overlay.DiscoveryFilters[0] != "x" {
		t.Error("merge aliased the job's DiscoveryFilters slice")
	}
	if base.InitContainers[0].Name != "from-template" || base.InitContainers[0].VolumeMounts[0].MountPath != "/mnt/template" {
		t.Error("merge aliased the template's InitContainers slice")
	}
}

func TestMergeTemplateSpec_ClearsTemplateRef(t *testing.T) {
	base := RenovateJobSpec{Image: "renovate/renovate:37"}
	overlay := RenovateJobSpec{
		TemplateRef: &RenovateJobTemplateRef{Name: "shared"},
	}

	got := MergeTemplateSpec(base, overlay)
	if got.TemplateRef != nil {
		t.Errorf("TemplateRef must be nil after merge to prevent double-resolve, got %+v", got.TemplateRef)
	}
}

func TestRenovateJobTemplateRef_IsCluster(t *testing.T) {
	if (&RenovateJobTemplateRef{Kind: KindClusterRenovateJobTemplate}).IsCluster() != true {
		t.Error("expected cluster ref to report IsCluster")
	}
	if (&RenovateJobTemplateRef{Kind: KindRenovateJobTemplate}).IsCluster() != false {
		t.Error("namespaced ref must not report IsCluster")
	}
	if (&RenovateJobTemplateRef{}).IsCluster() != false {
		t.Error("empty kind defaults to namespaced, must not report IsCluster")
	}
}
