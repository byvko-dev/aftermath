package scheduler

import (
	"context"
	"testing"
	"time"

	"github.com/gorhill/cronexpr"
)

func TestDefaultSchedulesUseUTC(t *testing.T) {
	originalLocation := time.Local
	time.Local = time.FixedZone("test-offset", -7*60*60)
	defer func() { time.Local = originalLocation }()
	s, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if err := RegisterDefaultTasks(s, nil); err != nil {
		t.Fatal(err)
	}
	if len(s.jobs) != 9 {
		t.Fatalf("registered %d jobs, want 9", len(s.jobs))
	}
	// Replace workers before starting: checking scheduling must not contact services.
	for _, job := range s.jobs {
		if err := s.cron.RemoveJob(job.ID()); err != nil {
			t.Fatal(err)
		}
	}
	s.jobs = nil
	job, err := s.Add("0 9 * * *", func() {})
	if err != nil {
		t.Fatal(err)
	}
	stop, err := s.Start(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	next, err := job.NextRun()
	if err != nil {
		t.Fatal(err)
	}
	if next.Location() != time.UTC || next.Hour() != 9 || next.Minute() != 0 {
		t.Fatalf("snapshot scheduled at %v, want 09:00 UTC", next)
	}
}

func TestCronSlotRejectsLateCallbacks(t *testing.T) {
	expr := cronexpr.MustParse("0 9 * * *")
	day := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	if slot, ok := cronSlot(expr, day.Add(9*time.Hour+30*time.Second)); !ok || !slot.Equal(day.Add(9*time.Hour)) {
		t.Fatalf("09:00:30 should belong to the 09:00 firing, got %v %v", slot, ok)
	}
	// the same firing seen from a replica in another timezone
	if slot, ok := cronSlot(expr, day.Add(9*time.Hour+time.Second).In(time.FixedZone("x", -7*3600))); !ok || !slot.Equal(day.Add(9*time.Hour)) {
		t.Fatalf("a local clock should name the same UTC firing, got %v %v", slot, ok)
	}
	// a callback delayed to 09:01 claims 09:00, the slot other replicas claim, not a new one
	if slot, ok := cronSlot(expr, day.Add(9*time.Hour+65*time.Second)); !ok || !slot.Equal(day.Add(9*time.Hour)) {
		t.Fatalf("a delayed callback should claim its own firing, got %v %v", slot, ok)
	}
	if _, ok := cronSlot(expr, day.Add(9*time.Hour-time.Second)); ok {
		t.Fatal("a callback that fires early must not claim the coming firing")
	}
}
