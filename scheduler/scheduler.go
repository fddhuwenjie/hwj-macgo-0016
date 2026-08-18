package scheduler

import (
	"context"
	"sync"
	"time"
)

// Scheduler manages background tasks.
type Scheduler struct {
	mu      sync.Mutex
	tasks   map[string]*Task
	cancel  context.CancelFunc
	ctx     context.Context
}

// Task represents a scheduled background job.
type Task struct {
	ID        string
	Interval  time.Duration
	Handler   func(ctx context.Context) error
	LastRun   time.Time
	NextRun   time.Time
	Attempts  int
	Generation int
	Err       error
}

// NewScheduler creates a scheduler.
func NewScheduler() *Scheduler {
	ctx, cancel := context.WithCancel(context.Background())
	return &Scheduler{
		tasks: make(map[string]*Task),
		ctx:   ctx,
		cancel: cancel,
	}
}

// AddTask registers a task and starts its loop.
func (s *Scheduler) AddTask(id string, interval time.Duration, handler func(ctx context.Context) error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.tasks[id]; exists {
		return
	}
	task := &Task{
		ID:       id,
		Interval: interval,
		Handler:  handler,
		NextRun:  time.Now().Add(interval),
	}
	s.tasks[id] = task
	go s.runTask(id)
}

// RemoveTask stops and removes a task.
func (s *Scheduler) RemoveTask(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.tasks, id)
}

// Stop cancels all tasks.
func (s *Scheduler) Stop() {
	s.cancel()
}

func (s *Scheduler) runTask(id string) {
	for {
		s.mu.Lock()
		task, ok := s.tasks[id]
		if !ok {
			s.mu.Unlock()
			return
		}
		wait := time.Until(task.NextRun)
		s.mu.Unlock()
		if wait > 0 {
			select {
			case <-time.After(wait):
			case <-s.ctx.Done():
				return
			}
		}
		// execute
		s.mu.Lock()
		task.Attempts++
		task.LastRun = time.Now()
		task.Err = task.Handler(s.ctx)
		task.NextRun = time.Now().Add(task.Interval)
		if task.Err != nil {
			// retry with backoff
			task.NextRun = time.Now().Add(time.Duration(task.Attempts) * time.Second)
		}
		s.mu.Unlock()
	}
}
