package scheduler

import (
	"context"
	"testing"
	"time"
)

func TestSchedulerRun(t *testing.T) {
	s := NewScheduler()
	defer s.Stop()
	done := make(chan struct{})
	s.AddTask("test", 10*time.Millisecond, func(ctx context.Context) error {
		close(done)
		return nil
	})
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("task did not run")
	}
}
