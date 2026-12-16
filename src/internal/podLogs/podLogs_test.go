package podLogs

import (
	"context"
	"io"
	"testing"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"
)

func TestPodLogReader_SelectsMainContainerWithInitContainers(t *testing.T) {
	ctx := context.Background()
	ns := "default"
	jobName := "discovery-job"

	k8sJob := &batchv1.Job{
		Name: jobName, Namespace: ns,
		Spec: batchv1.JobSpec{
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{"job-name": jobName},
			},
		},
	}

	pod := &corev1.Pod{
		Name:              "discovery-job-pod",
		Namespace:         ns,
		Labels:            map[string]string{"job-name": jobName},
		CreationTimestamp: metav1.NewTime(time.Now()),
		Spec: corev1.PodSpec{
			InitContainers: []corev1.Container{{Name: "seed-containerbase", Image: "renovate:latest"}},
			Containers:     []corev1.Container{{Name: "discovery", Image: "renovate:latest"}},
		},
		Status: corev1.PodStatus{
			Phase:     corev1.PodSucceeded,
			StartTime: &metav1.Time{Time: time.Now()},
		},
	}

	clientset := fake.NewClientset(pod)
	reader := New(clientset)

	assertLastLogContainer := func(t *testing.T, method string, wantContainer string) {
		t.Helper()
		var logOpts *corev1.PodLogOptions
		for _, a := range clientset.Actions() {
			if a.GetVerb() == "get" && a.GetSubresource() == "log" {
				if ga, ok := a.(k8stesting.GenericAction); ok {
					if opts, ok := ga.GetValue().(*corev1.PodLogOptions); ok {
						logOpts = opts
					}
				}
			}
		}
		if logOpts == nil {
			t.Fatalf("%s: expected a pods/log action", method)
		}
		if logOpts.Container != wantContainer {
			t.Fatalf("%s: expected PodLogOptions.Container=%q, got %q", method, wantContainer, logOpts.Container)
		}
		clientset.ClearActions()
	}

	logs, err := reader.GetSucceededJobLog(ctx, k8sJob)
	if err != nil {
		t.Fatalf("GetSucceededJobLog failed: %v", err)
	}
	if logs == "" {
		t.Fatal("expected non-empty fake logs from GetSucceededJobLog")
	}
	assertLastLogContainer(t, "GetSucceededJobLog", "discovery")

	lastLogs, err := reader.GetLastJobLog(ctx, k8sJob)
	if err != nil {
		t.Fatalf("GetLastJobLog failed: %v", err)
	}
	if lastLogs == "" {
		t.Fatal("expected non-empty fake logs from GetLastJobLog")
	}
	assertLastLogContainer(t, "GetLastJobLog", "discovery")

	stream, err := reader.StreamJobLogs(ctx, k8sJob, false)
	if err != nil {
		t.Fatalf("StreamJobLogs failed: %v", err)
	}
	defer func() { _ = stream.Close() }()
	streamBytes, err := io.ReadAll(stream)
	if err != nil {
		t.Fatalf("reading stream failed: %v", err)
	}
	if len(streamBytes) == 0 {
		t.Fatal("expected non-empty fake logs from StreamJobLogs")
	}
	assertLastLogContainer(t, "StreamJobLogs", "discovery")
}
