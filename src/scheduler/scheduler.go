package scheduler

import (
	"context"
	"errors"
	"renovate-operator/health"
	"renovate-operator/metricStore"
	"sync"
	"time"

	"github.com/go-logr/logr"
	cron "github.com/netresearch/go-cron"
)

/*
Scheduler is the interface for scheduling periodic tasks using cron expressions.
It allows adding, removing, and querying scheduled tasks.
*/
type Scheduler interface {
	// Starts the scheduler.
	Start()
	// Stops the scheduler.
	Stop()
	// Adds a new schedule for the given RenovateJob (namespace/job identify it and
	// label its metrics) with the given cron expression and function to execute.
	// fn's error decides how the run is counted: ErrSkipped as skipped, any other
	// error as error, nil as success.
	AddSchedule(expr string, namespace, job string, fn func() error) error
	// Adds a new schedule, replacing any existing schedule for the same RenovateJob.
	AddScheduleReplaceExisting(expr string, namespace, job string, fn func() error) error
	// Removes a schedule for the given RenovateJob.
	RemoveSchedule(namespace, job string)
	// Gets the next run time for a cron schedule expression.
	// key is used as a seed for Jenkins-style H expressions; pass an empty string for plain cron.
	GetNextRunOnSchedule(schedule, key string) time.Time
}

// ErrSkipped is returned by a scheduled function that deliberately did nothing, so
// the run is counted as skipped rather than as a success.
var ErrSkipped = errors.New("scheduled run skipped")

type scheduler struct {
	cronManager *cron.Cron
	hashParser  cron.Parser
	entries     map[string]schedulerEntry
	mu          sync.RWMutex
	health      health.HealthCheck
	logger      logr.Logger
}

type schedulerEntry struct {
	entryId  cron.EntryID
	schedule string
}

func NewScheduler(logger logr.Logger, health health.HealthCheck) Scheduler {
	cronManager := cron.New(
		cron.WithLogger(logger))
	return &scheduler{
		cronManager: cronManager,
		hashParser:  cron.FullParser(),
		entries:     make(map[string]schedulerEntry),
		health:      health,
		mu:          sync.RWMutex{},
		logger:      logger,
	}
}

func (s *scheduler) Start() {
	defer s.health.SetSchedulerHealth(func(e *health.SchedulerHealth) *health.SchedulerHealth {
		e.Running = true
		return e
	})
	s.cronManager.Start()
}

func (s *scheduler) Stop() {
	defer s.health.SetSchedulerHealth(func(e *health.SchedulerHealth) *health.SchedulerHealth {
		e.Running = false
		return e
	})
	s.cronManager.Stop()
}

// scheduleName builds the key a RenovateJob's schedule is registered under, also used
// in the health map. Kubernetes names cannot contain a slash, so two different jobs
// never share a key.
func scheduleName(namespace, job string) string {
	return namespace + "/" + job
}

// hashSeed is the seed for H expressions. It must stay equal to RenovateJob.Fullname(),
// which the UI passes to GetNextRunOnSchedule; changing it would also move the run
// times of existing jobs. Two jobs sharing a seed is harmless.
func hashSeed(namespace, job string) string {
	return job + "-" + namespace
}

// Adds a new schedule, does NOT cleanly remove existing ones with the same name
func (s *scheduler) AddSchedule(expr string, namespace, job string, fn func() error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	name := scheduleName(namespace, job)
	seed := hashSeed(namespace, job)
	sched, err := s.hashParser.ParseWithHashKey(expr, seed)
	if err != nil {
		return err
	}
	id, err := s.cronManager.ScheduleJob(sched, cron.FuncJob(s.execute(name, expr, namespace, job, fn)))
	if err != nil {
		return err
	}
	s.entries[name] = schedulerEntry{
		entryId:  id,
		schedule: expr,
	}
	nextRun := s.GetNextRunOnSchedule(expr, seed)
	// setting health status
	s.health.SetSchedulerHealth(func(e *health.SchedulerHealth) *health.SchedulerHealth {
		e.Scheduler[name] = health.SingleSchedulerHealth{
			Name:      name,
			NextRun:   nextRun,
			Schedule:  expr,
			IsRunning: true,
		}
		return e
	})
	// emit next planned run metric (Group D); AddScheduleReplaceExisting delegates here.
	if !nextRun.IsZero() {
		metricStore.SetScheduleNextRun(namespace, job, float64(nextRun.Unix()))
	}
	return nil
}

// Adds a new schedule, if one with the same name already exists, it will be replaced
func (s *scheduler) AddScheduleReplaceExisting(expr string, namespace, job string, fn func() error) error {
	name := scheduleName(namespace, job)
	s.mu.Lock()
	entry, exists := s.entries[name]
	s.mu.Unlock()

	if exists {
		if entry.schedule == expr {
			return nil // Schedule already exists with the same expression
		}
		// If the schedule exists but with a different expression, remove it first
		s.RemoveSchedule(namespace, job)
	}
	return s.AddSchedule(expr, namespace, job, fn)
}
func (s *scheduler) RemoveSchedule(namespace, job string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	name := scheduleName(namespace, job)
	if entry, ok := s.entries[name]; ok {
		s.cronManager.Remove(entry.entryId)
		delete(s.entries, name)
	}
	s.health.SetSchedulerHealth(func(e *health.SchedulerHealth) *health.SchedulerHealth {
		delete(e.Scheduler, name)
		return e
	})
	// A removed schedule has no next run; left in place, its last timestamp
	// would soon read as an overdue one.
	metricStore.DeleteScheduleNextRun(namespace, job)
}

func (s *scheduler) GetNextRunOnSchedule(schedule, key string) time.Time {
	sched, err := s.hashParser.ParseWithHashKey(schedule, key)
	if err != nil {
		return time.Time{}
	}
	return sched.Next(time.Now())
}

// execute the cron expression while also adapting the health status in this time.
// key is the internal schedule/health key; ns and job are the RenovateJob's
// namespace and name, used as metric labels.
func (s *scheduler) execute(key string, schedule string, ns, job string, fn func() error) func() {
	return func() {
		// fn reports how the run went, see runResult; a panic counts as an error too.
		ctx := context.Background()
		seed := hashSeed(ns, job)

		s.health.SetSchedulerHealth(func(e *health.SchedulerHealth) *health.SchedulerHealth {
			e.Scheduler[key] = health.SingleSchedulerHealth{
				Name:      key,
				NextRun:   s.GetNextRunOnSchedule(schedule, seed),
				Schedule:  schedule,
				IsRunning: true,
			}
			return e
		})

		nextRun := s.GetNextRunOnSchedule(schedule, seed)
		defer s.health.SetSchedulerHealth(func(e *health.SchedulerHealth) *health.SchedulerHealth {
			e.Scheduler[key] = health.SingleSchedulerHealth{
				Name:      key,
				NextRun:   nextRun,
				Schedule:  schedule,
				IsRunning: false,
			}
			return e
		})
		// refresh next planned run metric (Group D) as the schedule fires.
		if !nextRun.IsZero() {
			metricStore.SetScheduleNextRun(ns, job, float64(nextRun.Unix()))
		}

		s.logger.Info("executing schedule", "schedule", key)
		defer func() {
			if r := recover(); r != nil {
				metricStore.IncScheduleRun(ctx, ns, job, "error")
				panic(r) // preserve existing panic-propagation behavior
			}
		}()
		result := runResult(fn())
		metricStore.IncScheduleRun(ctx, ns, job, result)
		s.logger.Info("schedule executed", "schedule", key, "result", result)
	}
}

// runResult maps a scheduled function's error to the result label of its run.
func runResult(err error) string {
	switch {
	case err == nil:
		return "success"
	case errors.Is(err, ErrSkipped):
		return "skipped"
	default:
		return "error"
	}
}
