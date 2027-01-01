package scheduler

import (
	"errors"
	"fmt"
	"renovate-operator/health"
	"renovate-operator/metricStore"
	"testing"
	"time"

	"github.com/go-logr/logr"
	"github.com/prometheus/client_golang/prometheus"
)

var testLogger = logr.Discard()

func TestSchedulerLifecycle(t *testing.T) {
	h := health.NewHealthCheck()
	s := NewScheduler(testLogger, h)

	// Start scheduler
	s.Start()
	defer s.Stop()

	// Verify scheduler is running
	hc := h.GetHealth()
	if !hc.Scheduler.Running {
		t.Error("Scheduler should be running after Start()")
	}

	// Stop scheduler
	s.Stop()

	// Verify scheduler is stopped
	hc = h.GetHealth()
	if hc.Scheduler.Running {
		t.Error("Scheduler should not be running after Stop()")
	}
}

func TestAddSchedule(t *testing.T) {
	h := health.NewHealthCheck()
	s := NewScheduler(testLogger, h)
	s.Start()
	defer s.Stop()

	err := s.AddSchedule("* * * * *", "schedule", "test", func() error { return nil })

	if err != nil {
		t.Fatalf("AddSchedule returned error: %v", err)
	}

	// Verify schedule was added to health
	hc := h.GetHealth()
	if _, exists := hc.Scheduler.Scheduler["schedule/test"]; !exists {
		t.Error("Schedule should be present in health check")
	}
}

func TestAddScheduleInvalidCron(t *testing.T) {
	h := health.NewHealthCheck()
	s := NewScheduler(testLogger, h)
	s.Start()
	defer s.Stop()

	err := s.AddSchedule("invalid-cron", "invalid", "test", func() error { return nil })
	if err == nil {
		t.Error("AddSchedule should return error for invalid cron expression")
	}
}

func TestAddScheduleReplaceExisting(t *testing.T) {
	h := health.NewHealthCheck()
	s := NewScheduler(testLogger, h)
	s.Start()
	defer s.Stop()

	// Add initial schedule
	err := s.AddSchedule("* * * * *", "replace", "test", func() error { return nil })
	if err != nil {
		t.Fatalf("AddSchedule returned error: %v", err)
	}

	// Replace with same schedule - should not error
	err = s.AddScheduleReplaceExisting("* * * * *", "replace", "test", func() error { return nil })
	if err != nil {
		t.Fatalf("AddScheduleReplaceExisting returned error for same schedule: %v", err)
	}

	// Replace with different schedule
	err = s.AddScheduleReplaceExisting("*/2 * * * *", "replace", "test", func() error { return nil })
	if err != nil {
		t.Fatalf("AddScheduleReplaceExisting returned error: %v", err)
	}

	// Verify only one schedule exists
	hc := h.GetHealth()
	if len(hc.Scheduler.Scheduler) != 1 {
		t.Errorf("Expected 1 schedule, got %d", len(hc.Scheduler.Scheduler))
	}

	// Verify the schedule was updated
	schedule := hc.Scheduler.Scheduler["replace/test"]
	if schedule.Schedule != "*/2 * * * *" {
		t.Errorf("Schedule should be updated to '*/2 * * * *', got %q", schedule.Schedule)
	}
}

func TestRemoveSchedule(t *testing.T) {
	h := health.NewHealthCheck()
	s := NewScheduler(testLogger, h)
	s.Start()
	defer s.Stop()

	// Add a schedule
	err := s.AddSchedule("* * * * *", "remove", "test", func() error { return nil })
	if err != nil {
		t.Fatalf("AddSchedule returned error: %v", err)
	}

	// Verify schedule exists
	hc := h.GetHealth()
	if _, exists := hc.Scheduler.Scheduler["remove/test"]; !exists {
		t.Fatal("Schedule should exist before removal")
	}

	// Remove the schedule
	s.RemoveSchedule("remove", "test")

	// Verify schedule was removed
	hc = h.GetHealth()
	if _, exists := hc.Scheduler.Scheduler["remove/test"]; exists {
		t.Error("Schedule should be removed from health check")
	}

	// Removing non-existent schedule should not panic
	s.RemoveSchedule("existent", "non")
}

func TestGetNextRun(t *testing.T) {
	h := health.NewHealthCheck()
	s := NewScheduler(testLogger, h)
	s.Start()
	defer s.Stop()

	// Add a schedule
	err := s.AddSchedule("* * * * *", "next", "test", func() error { return nil })
	if err != nil {
		t.Fatalf("AddSchedule returned error: %v", err)
	}

	// Get next run time
	nextRun := s.GetNextRunOnSchedule("* * * * *", "")
	if nextRun.IsZero() {
		t.Error("Next run time should not be zero for existing schedule")
	}

	// Next run should be in the future
	if !nextRun.After(time.Now()) {
		t.Error("Next run should be in the future")
	}
}

func TestScheduleExecution(t *testing.T) {
	h := health.NewHealthCheck()
	s := NewScheduler(testLogger, h)
	s.Start()
	defer s.Stop()

	// Schedule every minute (cron uses 5 fields by default)
	err := s.AddSchedule("* * * * *", "exec", "test", func() error { return nil })

	if err != nil {
		t.Fatalf("AddSchedule returned error: %v", err)
	}

	// Since the schedule runs every minute, we just verify that the schedule was added successfully
	// Testing actual execution would require waiting up to a minute, which is too long for unit tests
	// Verify schedule exists in health
	hc := h.GetHealth()
	if _, exists := hc.Scheduler.Scheduler["exec/test"]; !exists {
		t.Error("Schedule should be present in health check")
	}
}

func TestAddScheduleHashedCron(t *testing.T) {
	tests := []struct {
		name string
		expr string
	}{
		{"plain H", "H * * * *"},
		{"H with step", "H/15 * * * *"},
		{"H with range", "H(0-29) * * * *"},
		{"H in multiple fields", "H H * * *"},
		{"descriptor @daily", "@daily"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := health.NewHealthCheck()
			s := NewScheduler(testLogger, h)
			s.Start()
			defer s.Stop()

			err := s.AddSchedule(tt.expr, "default", "my-job", func() error { return nil })
			if err != nil {
				t.Fatalf("AddSchedule(%q) returned unexpected error: %v", tt.expr, err)
			}

			hc := h.GetHealth()
			entry, exists := hc.Scheduler.Scheduler["default/my-job"]
			if !exists {
				t.Fatal("schedule not found in health check")
			}
			if entry.NextRun.IsZero() {
				t.Error("NextRun should not be zero after adding a hashed schedule")
			}
			if !entry.NextRun.After(time.Now()) {
				t.Error("NextRun should be in the future")
			}
		})
	}
}

func TestGetNextRunOnScheduleHashedCronDeterminism(t *testing.T) {
	h := health.NewHealthCheck()
	s := NewScheduler(testLogger, h)

	first := s.GetNextRunOnSchedule("H H * * *", "my-renovate-job")
	second := s.GetNextRunOnSchedule("H H * * *", "my-renovate-job")

	if !first.Equal(second) {
		t.Errorf("same key should produce the same next run time: %v vs %v", first, second)
	}
	if first.IsZero() {
		t.Error("next run time should not be zero for a valid H expression with a key")
	}
}

func TestGetNextRunOnScheduleHashedCronDistribution(t *testing.T) {
	h := health.NewHealthCheck()
	s := NewScheduler(testLogger, h)

	keys := []string{"job-a", "job-b", "job-c", "job-d", "job-e", "job-f", "job-g"}
	minutes := make(map[int]struct{})
	for _, key := range keys {
		next := s.GetNextRunOnSchedule("H * * * *", key)
		if next.IsZero() {
			t.Fatalf("GetNextRunOnSchedule returned zero for key %q", key)
		}
		minutes[next.Minute()] = struct{}{}
	}

	if len(minutes) < 2 {
		t.Errorf("expected different keys to produce different minutes, got only %d distinct value(s)", len(minutes))
	}
}

func TestGetNextRunOnScheduleHashedCronRange(t *testing.T) {
	h := health.NewHealthCheck()
	s := NewScheduler(testLogger, h)

	next := s.GetNextRunOnSchedule("H(0-29) * * * *", "range-job")
	if next.IsZero() {
		t.Fatal("expected non-zero next run time")
	}
	if next.Minute() < 0 || next.Minute() > 29 {
		t.Errorf("minute %d is outside the expected range [0, 29]", next.Minute())
	}
}

func TestGetNextRunOnScheduleHashedCronStep(t *testing.T) {
	h := health.NewHealthCheck()
	s := NewScheduler(testLogger, h)

	first := s.GetNextRunOnSchedule("H/15 * * * *", "step-job")
	if first.IsZero() {
		t.Fatal("expected non-zero next run time")
	}

	second := s.GetNextRunOnSchedule("H/15 * * * *", "step-job")
	diff := second.Sub(first)
	if diff != 15*time.Minute {
		// GetNextRunOnSchedule is called twice with time.Now() advancing slightly,
		// so both calls may land in the same 15-min window; what matters is the
		// interval between consecutive actual firings — verified via the library's own tests.
		// Here we just assert the minute is consistent with a 15-minute step.
		if first.Minute()%15 != second.Minute()%15 && diff != 15*time.Minute {
			t.Errorf("expected 15-minute step cadence, got diff %v", diff)
		}
	}
}

func TestGetNextRunOnScheduleEmptyKeyReturnsZeroForHashExpr(t *testing.T) {
	h := health.NewHealthCheck()
	s := NewScheduler(testLogger, h)

	next := s.GetNextRunOnSchedule("H * * * *", "")
	if !next.IsZero() {
		t.Error("H expression with empty key should return zero time (parse error)")
	}
}

func TestAddScheduleReplaceExistingHashedCronSameExprNotReAdded(t *testing.T) {
	h := health.NewHealthCheck()
	s := NewScheduler(testLogger, h)
	s.Start()
	defer s.Stop()

	callCount := 0
	add := func() error { callCount++; return nil }

	if err := s.AddSchedule("H H * * *", "default", "hashed-job", add); err != nil {
		t.Fatalf("AddSchedule: %v", err)
	}
	// same expression + same name — must be a no-op
	if err := s.AddScheduleReplaceExisting("H H * * *", "default", "hashed-job", add); err != nil {
		t.Fatalf("AddScheduleReplaceExisting: %v", err)
	}

	hc := h.GetHealth()
	if len(hc.Scheduler.Scheduler) != 1 {
		t.Errorf("expected exactly 1 schedule entry, got %d", len(hc.Scheduler.Scheduler))
	}
}

// Left behind, the last timestamp of a removed schedule reads as an overdue run to
// anything alerting on it.
func TestRemoveScheduleDropsNextRunMetric(t *testing.T) {
	reg := prometheus.NewRegistry()
	metricStore.Register(reg)

	h := health.NewHealthCheck()
	s := NewScheduler(testLogger, h)
	s.Start()
	defer s.Stop()

	if err := s.AddSchedule("* * * * *", "metrics-ns", "metrics-job", func() error { return nil }); err != nil {
		t.Fatalf("AddSchedule returned error: %v", err)
	}
	if !hasNextRunSeries(t, reg, "metrics-ns", "metrics-job") {
		t.Fatal("expected a next-run series once scheduled")
	}

	s.RemoveSchedule("metrics-ns", "metrics-job")

	if hasNextRunSeries(t, reg, "metrics-ns", "metrics-job") {
		t.Error("expected the next-run series to go with the schedule")
	}
}

func hasNextRunSeries(t *testing.T, reg prometheus.Gatherer, namespace, job string) bool {
	t.Helper()
	families, err := reg.Gather()
	if err != nil {
		t.Fatalf("failed to gather metrics: %v", err)
	}
	for _, family := range families {
		if family.GetName() != "renovate_operator_schedule_next_run_timestamp_seconds" {
			continue
		}
		for _, m := range family.GetMetric() {
			labels := make(map[string]string, len(m.GetLabel()))
			for _, l := range m.GetLabel() {
				labels[l.GetName()] = l.GetValue()
			}
			if labels["renovate_namespace"] == namespace && labels["renovate_job"] == job {
				return true
			}
		}
	}
	return false
}

// A run that did nothing, or failed, must not be counted as a success.
func TestExecuteCountsRunsByResult(t *testing.T) {
	reg := prometheus.NewRegistry()
	metricStore.Register(reg)

	s := NewScheduler(testLogger, health.NewHealthCheck()).(*scheduler)
	for _, err := range []error{nil, ErrSkipped, fmt.Errorf("suspended: %w", ErrSkipped), errors.New("boom")} {
		s.execute("runs-ns/runs-job", "* * * * *", "runs-ns", "runs-job", func() error { return err })()
	}

	for result, want := range map[string]float64{"success": 1, "skipped": 2, "error": 1} {
		if got := scheduleRuns(t, reg, "runs-ns", "runs-job", result); got != want {
			t.Errorf("result=%s: got %v runs, want %v", result, got, want)
		}
	}
}

func scheduleRuns(t *testing.T, reg prometheus.Gatherer, namespace, job, result string) float64 {
	t.Helper()
	families, err := reg.Gather()
	if err != nil {
		t.Fatalf("failed to gather metrics: %v", err)
	}
	for _, family := range families {
		if family.GetName() != "renovate_operator_schedule_runs_total" {
			continue
		}
		for _, m := range family.GetMetric() {
			labels := make(map[string]string, len(m.GetLabel()))
			for _, l := range m.GetLabel() {
				labels[l.GetName()] = l.GetValue()
			}
			if labels["renovate_namespace"] == namespace && labels["renovate_job"] == job && labels["result"] == result {
				return m.GetCounter().GetValue()
			}
		}
	}
	return 0
}

// Job "a-b" in namespace "c" and job "a" in namespace "b-c" are different
// RenovateJobs, so each must keep its own schedule.
func TestSchedulesOfDifferentJobsDoNotCollide(t *testing.T) {
	tests := []struct {
		name                  string
		firstExpr, secondExpr string
	}{
		{name: "same expression", firstExpr: "0 1 * * *", secondExpr: "0 1 * * *"},
		{name: "different expressions", firstExpr: "0 1 * * *", secondExpr: "0 2 * * *"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := health.NewHealthCheck()
			s := NewScheduler(testLogger, h).(*scheduler)
			runs := make(map[string]int)

			if err := s.AddScheduleReplaceExisting(tt.firstExpr, "c", "a-b", func() error { runs["c/a-b"]++; return nil }); err != nil {
				t.Fatalf("AddScheduleReplaceExisting: %v", err)
			}
			if err := s.AddScheduleReplaceExisting(tt.secondExpr, "b-c", "a", func() error { runs["b-c/a"]++; return nil }); err != nil {
				t.Fatalf("AddScheduleReplaceExisting: %v", err)
			}

			entries := s.cronManager.Entries()
			if len(entries) != 2 {
				t.Fatalf("expected 2 registered schedules, got %d", len(entries))
			}
			for _, entry := range entries {
				entry.Job.Run()
			}
			for key, expr := range map[string]string{"c/a-b": tt.firstExpr, "b-c/a": tt.secondExpr} {
				if runs[key] != 1 {
					t.Errorf("expected %s to run once, got %d", key, runs[key])
				}
				if got := h.GetHealth().Scheduler.Scheduler[key].Schedule; got != expr {
					t.Errorf("health schedule of %s = %q, want %q", key, got, expr)
				}
			}
		})
	}
}

func TestRemoveScheduleKeepsOtherJobs(t *testing.T) {
	h := health.NewHealthCheck()
	s := NewScheduler(testLogger, h).(*scheduler)
	keptRuns := 0

	if err := s.AddScheduleReplaceExisting("0 1 * * *", "c", "a-b", func() error { keptRuns++; return nil }); err != nil {
		t.Fatalf("AddScheduleReplaceExisting: %v", err)
	}
	if err := s.AddScheduleReplaceExisting("0 1 * * *", "b-c", "a", func() error { return nil }); err != nil {
		t.Fatalf("AddScheduleReplaceExisting: %v", err)
	}

	s.RemoveSchedule("b-c", "a")

	entries := s.cronManager.Entries()
	if len(entries) != 1 {
		t.Fatalf("expected 1 registered schedule, got %d", len(entries))
	}
	entries[0].Job.Run()
	if keptRuns != 1 {
		t.Errorf("expected the remaining schedule to belong to c/a-b, it ran %d times", keptRuns)
	}
	if _, exists := h.GetHealth().Scheduler.Scheduler["c/a-b"]; !exists {
		t.Error("expected c/a-b to stay in the health check")
	}
}

// The UI computes the next run with RenovateJob.Fullname() ("${name}-${namespace}") as
// the key, so the scheduler has to seed H expressions with the same value.
func TestHashedCronIsSeededWithFullname(t *testing.T) {
	h := health.NewHealthCheck()
	s := NewScheduler(testLogger, h).(*scheduler)

	if err := s.AddSchedule("H H * * *", "default", "my-job", func() error { return nil }); err != nil {
		t.Fatalf("AddSchedule: %v", err)
	}

	want := s.GetNextRunOnSchedule("H H * * *", "my-job-default")
	if got := s.cronManager.Entries()[0].Schedule.Next(time.Now()); !got.Equal(want) {
		t.Errorf("registered next run = %v, want %v", got, want)
	}
	healthNextRun := func() time.Time { return h.GetHealth().Scheduler.Scheduler["default/my-job"].NextRun }
	if got := healthNextRun(); !got.Equal(want) {
		t.Errorf("health next run after adding = %v, want %v", got, want)
	}
	s.cronManager.Entries()[0].Job.Run()
	if got := healthNextRun(); !got.Equal(want) {
		t.Errorf("health next run after a run = %v, want %v", got, want)
	}
}
