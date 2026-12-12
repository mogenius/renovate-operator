package renovate

import (
	"testing"

	api "renovate-operator/api/v1alpha1"
	"renovate-operator/config"

	batchv1 "k8s.io/api/batch/v1"

	v1 "k8s.io/api/core/v1"
)

// A partial override used to replace the whole hardened context, silently dropping
// runAsNonRoot, the seccomp profile and the dropped capabilities along with it.
func TestPodSecurityContextPartialOverrideKeepsHardenedDefaults(t *testing.T) {
	spec := api.RenovateJobSpec{SecurityContext: &api.RenovateJobSecurityContext{
		Pod: &v1.PodSecurityContext{FSGroup: new(int64(2000))},
	}}

	got := getPodSecurityContext(spec, false)

	if got.FSGroup == nil || *got.FSGroup != 2000 {
		t.Errorf("expected the override to win, got %v", got.FSGroup)
	}
	if got.RunAsNonRoot == nil || !*got.RunAsNonRoot {
		t.Error("runAsNonRoot must survive a partial override")
	}
	if got.RunAsUser == nil || *got.RunAsUser != 12021 {
		t.Errorf("expected the default uid to survive, got %v", got.RunAsUser)
	}
	if got.RunAsGroup == nil || *got.RunAsGroup != 12021 {
		t.Errorf("expected the default gid to survive, got %v", got.RunAsGroup)
	}
	if got.SeccompProfile == nil || got.SeccompProfile.Type != v1.SeccompProfileTypeRuntimeDefault {
		t.Error("the seccomp profile must survive a partial override")
	}
}

func TestContainerSecurityContextPartialOverrideKeepsHardenedDefaults(t *testing.T) {
	spec := api.RenovateJobSpec{SecurityContext: &api.RenovateJobSecurityContext{
		Container: &v1.SecurityContext{ReadOnlyRootFilesystem: new(true)},
	}}

	got := getContainerSecurityContext(spec, false)

	if got.ReadOnlyRootFilesystem == nil || !*got.ReadOnlyRootFilesystem {
		t.Error("expected the override to win")
	}
	if got.Privileged == nil || *got.Privileged {
		t.Error("privileged=false must survive a partial override")
	}
	if got.AllowPrivilegeEscalation == nil || *got.AllowPrivilegeEscalation {
		t.Error("allowPrivilegeEscalation=false must survive a partial override")
	}
	if got.RunAsNonRoot == nil || !*got.RunAsNonRoot {
		t.Error("runAsNonRoot must survive a partial override")
	}
	if got.Capabilities == nil || len(got.Capabilities.Drop) != 1 || got.Capabilities.Drop[0] != "ALL" {
		t.Errorf("dropped capabilities must survive a partial override, got %v", got.Capabilities)
	}
	if got.SeccompProfile == nil || got.SeccompProfile.Type != v1.SeccompProfileTypeRuntimeDefault {
		t.Error("the seccomp profile must survive a partial override")
	}
}

func TestSecurityContextExplicitOverridesWin(t *testing.T) {
	spec := api.RenovateJobSpec{SecurityContext: &api.RenovateJobSecurityContext{
		Pod:       &v1.PodSecurityContext{RunAsUser: new(int64(1000)), RunAsGroup: new(int64(1001))},
		Container: &v1.SecurityContext{RunAsUser: new(int64(1000))},
	}}

	pod := getPodSecurityContext(spec, false)
	if *pod.RunAsUser != 1000 || *pod.RunAsGroup != 1001 {
		t.Errorf("expected the spec uid/gid to win, got %d/%d", *pod.RunAsUser, *pod.RunAsGroup)
	}
	if container := getContainerSecurityContext(spec, false); *container.RunAsUser != 1000 {
		t.Errorf("expected the spec uid to win on the container, got %d", *container.RunAsUser)
	}
}

func TestSecurityContextDefaultsWhenUnset(t *testing.T) {
	pod := getPodSecurityContext(api.RenovateJobSpec{}, false)
	if pod.RunAsUser == nil || *pod.RunAsUser != 12021 || pod.RunAsNonRoot == nil || !*pod.RunAsNonRoot {
		t.Errorf("expected the hardened pod defaults, got %+v", pod)
	}

	container := getContainerSecurityContext(api.RenovateJobSpec{}, false)
	if container.Privileged == nil || *container.Privileged {
		t.Errorf("expected the hardened container defaults, got %+v", container)
	}
}

// The spec comes from the informer cache, so building a Job must not alias, let
// alone mutate, the object every other reader shares.
func TestSecurityContextDoesNotAliasTheSpec(t *testing.T) {
	specPod := &v1.PodSecurityContext{FSGroup: new(int64(2000))}
	specContainer := &v1.SecurityContext{ReadOnlyRootFilesystem: new(true)}
	spec := api.RenovateJobSpec{SecurityContext: &api.RenovateJobSecurityContext{
		Pod:       specPod,
		Container: specContainer,
	}}

	pod := getPodSecurityContext(spec, false)
	if pod == specPod {
		t.Fatal("the returned pod security context aliases the spec")
	}
	container := getContainerSecurityContext(spec, false)
	if container == specContainer {
		t.Fatal("the returned container security context aliases the spec")
	}

	// Filling in the defaults must not have written them back into the spec.
	if specPod.RunAsNonRoot != nil {
		t.Error("the spec's pod security context was mutated")
	}
	if specContainer.Privileged != nil {
		t.Error("the spec's container security context was mutated")
	}
}

// mergedPodSecurityContext is the hardened pod default with only runAsUser overridden,
// which is what a spec that sets runAsUser alone should produce.
func mergedPodSecurityContext(uid int64) *v1.PodSecurityContext {
	merged := hardenedPodSecurityContext(false)
	merged.RunAsUser = new(int64(uid))
	return merged
}

// mergedContainerSecurityContext is the container equivalent of
// mergedPodSecurityContext.
func mergedContainerSecurityContext(uid int64) *v1.SecurityContext {
	merged := hardenedContainerSecurityContext(false)
	merged.RunAsUser = new(int64(uid))
	return merged
}

// On OpenShift the restricted SCC assigns the uid/gid, so the fixed ids have to be
// left out while the rest of the hardening stays and explicit spec ids still win.
func TestSecurityContextPlatformAssignedIDs(t *testing.T) {
	explicit := api.RenovateJobSpec{SecurityContext: &api.RenovateJobSecurityContext{
		Pod:       &v1.PodSecurityContext{RunAsUser: new(int64(1000)), RunAsGroup: new(int64(1001)), FSGroup: new(int64(1002))},
		Container: &v1.SecurityContext{RunAsUser: new(int64(1000)), RunAsGroup: new(int64(1001))},
	}}

	tests := []struct {
		name               string
		spec               api.RenovateJobSpec
		platformAssignsIDs bool
		wantUser           *int64
		wantGroup          *int64
		wantFSGroup        *int64
	}{
		{
			name:        "fixed ids by default",
			spec:        api.RenovateJobSpec{},
			wantUser:    new(int64(12021)),
			wantGroup:   new(int64(12021)),
			wantFSGroup: new(int64(12021)),
		},
		{
			name:               "ids left to the platform",
			spec:               api.RenovateJobSpec{},
			platformAssignsIDs: true,
		},
		{
			name:               "explicit spec ids win over the platform",
			spec:               explicit,
			platformAssignsIDs: true,
			wantUser:           new(int64(1000)),
			wantGroup:          new(int64(1001)),
			wantFSGroup:        new(int64(1002)),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pod := getPodSecurityContext(tt.spec, tt.platformAssignsIDs)
			expectID(t, "pod runAsUser", pod.RunAsUser, tt.wantUser)
			expectID(t, "pod runAsGroup", pod.RunAsGroup, tt.wantGroup)
			expectID(t, "pod fsGroup", pod.FSGroup, tt.wantFSGroup)
			if pod.RunAsNonRoot == nil || !*pod.RunAsNonRoot {
				t.Error("runAsNonRoot must stay on the pod")
			}
			if pod.SeccompProfile == nil || pod.SeccompProfile.Type != v1.SeccompProfileTypeRuntimeDefault {
				t.Error("the seccomp profile must stay on the pod")
			}

			container := getContainerSecurityContext(tt.spec, tt.platformAssignsIDs)
			expectID(t, "container runAsUser", container.RunAsUser, tt.wantUser)
			expectID(t, "container runAsGroup", container.RunAsGroup, tt.wantGroup)
			if container.RunAsNonRoot == nil || !*container.RunAsNonRoot {
				t.Error("runAsNonRoot must stay on the container")
			}
			if container.Capabilities == nil || len(container.Capabilities.Drop) != 1 || container.Capabilities.Drop[0] != "ALL" {
				t.Errorf("dropped capabilities must stay, got %v", container.Capabilities)
			}
			if container.AllowPrivilegeEscalation == nil || *container.AllowPrivilegeEscalation {
				t.Error("allowPrivilegeEscalation=false must stay")
			}
		})
	}
}

func TestNewJobs_OpenshiftMode(t *testing.T) {
	configKeys := []config.ConfigItemDescription{
		{Key: "JOB_TIMEOUT_SECONDS", Optional: true, Default: "10"},
		{Key: "OPENSHIFT", Optional: true, Default: "false"},
	}

	for _, tc := range []struct {
		env  string
		want *int64
	}{
		{env: "true"},
		{env: "false", want: new(int64(12021))},
	} {
		t.Run("OPENSHIFT="+tc.env, func(t *testing.T) {
			t.Setenv("OPENSHIFT", tc.env)
			if err := config.InitializeConfigModule(configKeys); err != nil {
				t.Fatal(err)
			}

			job := &api.RenovateJob{Name: "rj", Namespace: "ns", Spec: api.RenovateJobSpec{Image: "img"}}
			for _, batchJob := range []*batchv1.Job{newDiscoveryJob(job), newRenovateJob(job, "org/repository")} {
				pod := batchJob.Spec.Template.Spec.SecurityContext
				expectID(t, "pod runAsUser", pod.RunAsUser, tc.want)
				expectID(t, "pod runAsGroup", pod.RunAsGroup, tc.want)
				expectID(t, "pod fsGroup", pod.FSGroup, tc.want)
				container := expectContainer(t, batchJob).SecurityContext
				expectID(t, "container runAsUser", container.RunAsUser, tc.want)
				expectID(t, "container runAsGroup", container.RunAsGroup, tc.want)
			}
		})
	}
}

func expectID(t *testing.T, field string, got, want *int64) {
	t.Helper()
	switch {
	case want == nil && got != nil:
		t.Errorf("expected %s unset, got %d", field, *got)
	case want != nil && (got == nil || *got != *want):
		t.Errorf("expected %s %d, got %v", field, *want, got)
	}
}

func TestInitContainerSecurityContextMerge(t *testing.T) {
	t.Run("partial override keeps hardened defaults and does not alias spec", func(t *testing.T) {
		specInitSC := &v1.SecurityContext{
			ReadOnlyRootFilesystem: new(true),
			RunAsUser:              new(int64(1000)),
		}
		spec := api.RenovateJobSpec{
			InitContainers: []v1.Container{
				{Name: "init", Image: "img", SecurityContext: specInitSC},
			},
		}

		inits := getInitContainers(spec, false)
		if len(inits) != 1 {
			t.Fatalf("expected 1 initContainer, got %d", len(inits))
		}
		got := inits[0].SecurityContext
		if got == specInitSC {
			t.Fatal("returned initContainer securityContext aliases the spec")
		}
		if got.ReadOnlyRootFilesystem == nil || !*got.ReadOnlyRootFilesystem {
			t.Error("expected ReadOnlyRootFilesystem=true override to win")
		}
		if got.RunAsUser == nil || *got.RunAsUser != 1000 {
			t.Errorf("expected RunAsUser=1000 override to win, got %v", got.RunAsUser)
		}
		if got.Privileged == nil || *got.Privileged {
			t.Error("privileged=false must survive a partial override")
		}
		if got.AllowPrivilegeEscalation == nil || *got.AllowPrivilegeEscalation {
			t.Error("allowPrivilegeEscalation=false must survive a partial override")
		}
		if got.RunAsNonRoot == nil || !*got.RunAsNonRoot {
			t.Error("runAsNonRoot must survive a partial override")
		}
		if got.Capabilities == nil || len(got.Capabilities.Drop) != 1 || got.Capabilities.Drop[0] != "ALL" {
			t.Errorf("dropped capabilities must survive, got %v", got.Capabilities)
		}
		if specInitSC.Privileged != nil {
			t.Error("spec initContainer securityContext was mutated")
		}
	})

	t.Run("respects platform-assigned IDs in OpenShift mode", func(t *testing.T) {
		spec := api.RenovateJobSpec{
			InitContainers: []v1.Container{
				{Name: "init", Image: "img"},
			},
		}

		inits := getInitContainers(spec, true)
		got := inits[0].SecurityContext
		expectID(t, "initContainer runAsUser", got.RunAsUser, nil)
		expectID(t, "initContainer runAsGroup", got.RunAsGroup, nil)
		if got.RunAsNonRoot == nil || !*got.RunAsNonRoot {
			t.Error("runAsNonRoot must stay on the initContainer")
		}
	})
}
