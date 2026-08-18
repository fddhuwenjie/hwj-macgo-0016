package clockidcodec

import "time"

// Clock provides current time.
type Clock interface {
	Now() time.Time
}

// RealClock uses system time.
type RealClock struct{}

func (RealClock) Now() time.Time { return time.Now() }

// NewRealClock returns a real clock.
func NewRealClock() Clock { return RealClock{} }

// FakeClock is a controllable clock for testing.
type FakeClock struct {
	t time.Time
}

func (f *FakeClock) Now() time.Time { return f.t }

// Advance moves the clock forward.
func (f *FakeClock) Advance(d time.Duration) { f.t = f.t.Add(d) }

// Set sets the clock time.
func (f *FakeClock) Set(t time.Time) { f.t = t }

// NewFakeClock creates a fake clock.
func NewFakeClock(t time.Time) *FakeClock { return &FakeClock{t: t} }
