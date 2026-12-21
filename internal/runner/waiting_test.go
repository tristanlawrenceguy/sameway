package runner

import (
	"context"
	"errors"
	"testing"
	"time"
)

// A job says whether what it is for is set up. One that is not is
// waiting, unless its last run went wrong, which a person still has to
// be told.
func TestAJobNotSetUpIsWaiting(t *testing.T) {
	t.Parallel()
	on := false
	e := &entry{job: Job{Name: "Email read", Every: time.Minute, On: func() bool { return on },
		Run: func(context.Context, time.Time) error { return nil }}}
	if !e.status().Waiting {
		t.Error("a job whose On says no should be waiting")
	}
	e.begin(start)
	e.end(errors.New("the mailbox is gone"))
	if e.status().Waiting {
		t.Error("a job that went wrong is said, set up or not")
	}
	e.end(nil)
	on = true
	if e.status().Waiting {
		t.Error("a job whose On says yes is at work")
	}
	always := &entry{job: Job{Name: "Reminders ring", Every: time.Second}}
	if always.status().Waiting {
		t.Error("a job with no On is always at work")
	}
}
