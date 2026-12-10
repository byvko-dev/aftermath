package metrics

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

func TestErrorTrackerTransitionsAndAggregation(t *testing.T) {
	cfg := Config{
		Window:             time.Minute,
		BucketInterval:     time.Second,
		EvaluationInterval: time.Second,
		MinRequests:        4,
		WarningRate:        0.30,
		CriticalRate:       0.60,
		RecoveryRate:       0.15,
	}
	tracker := NewErrorTracker(cfg)

	var transitions []Transition
	tracker.RegisterSink(func(t Transition) {
		transitions = append(transitions, t)
	})

	now := time.Now()
	for range 3 {
		tracker.Record("wargaming", "account_by_id", true)
	}
	tracker.evaluate(now)
	if tracker.OverallState() != HealthStateHealthy {
		t.Fatalf("expected healthy state before min sample threshold")
	}
	if len(transitions) != 0 {
		t.Fatalf("unexpected transition before min sample threshold: %d", len(transitions))
	}

	tracker.Record("wargaming", "account_by_id", true) // 4/4 => critical
	tracker.evaluate(now)
	if tracker.OverallState() != HealthStateCritical {
		t.Fatalf("expected critical state, got %s", tracker.OverallState())
	}

	for range 4 {
		tracker.Record("discord", "create_message", false)
	}
	tracker.Record("discord", "create_message", true)
	tracker.Record("discord", "create_message", true) // 2/6 => warning-ish for source
	tracker.evaluate(now)
	if tracker.OverallState() != HealthStateCritical {
		t.Fatalf("expected worst-state aggregation to stay critical")
	}

	for range 4 { // wargaming 4/8 => warning
		tracker.Record("wargaming", "account_by_id", false)
	}
	tracker.evaluate(now)
	if tracker.OverallState() != HealthStateWarning {
		t.Fatalf("expected warning state, got %s", tracker.OverallState())
	}

	for range 24 { // wargaming 4/32 => healthy
		tracker.Record("wargaming", "account_by_id", false)
	}
	for range 20 { // discord 2/26 => healthy
		tracker.Record("discord", "create_message", false)
	}
	tracker.evaluate(now)
	if tracker.OverallState() != HealthStateHealthy {
		t.Fatalf("expected recovered healthy state, got %s", tracker.OverallState())
	}

	if len(transitions) != 3 {
		t.Fatalf("expected exactly 3 transitions, got %d", len(transitions))
	}

	if transitions[0].From != HealthStateHealthy || transitions[0].To != HealthStateCritical {
		t.Fatalf("unexpected first transition: %+v", transitions[0])
	}
	if transitions[1].From != HealthStateCritical || transitions[1].To != HealthStateWarning {
		t.Fatalf("unexpected second transition: %+v", transitions[1])
	}
	if transitions[2].From != HealthStateWarning || transitions[2].To != HealthStateHealthy {
		t.Fatalf("unexpected third transition: %+v", transitions[2])
	}
}

func TestErrorTrackerExportsAlertState(t *testing.T) {
	cfg := DefaultErrorTrackerConfig()
	cfg.Sources = []string{"discord", "wargaming"}
	tracker := NewErrorTracker(cfg)

	var alerted HealthState = HealthStateHealthy
	tracker.RegisterSink(func(t Transition) { alerted = t.To })

	reg := prometheus.NewRegistry()
	reg.MustRegister(tracker)
	exported := func() map[string]float64 {
		t.Helper()
		families, err := reg.Gather()
		if err != nil {
			t.Fatal(err)
		}
		values := map[string]float64{}
		for _, family := range families {
			for _, m := range family.GetMetric() {
				key := family.GetName()
				for _, label := range m.GetLabel() {
					key += "," + label.GetName() + "=" + label.GetValue()
				}
				values[key] = m.GetGauge().GetValue() + m.GetCounter().GetValue()
			}
		}
		return values
	}
	record := func(source string, failures, successes int) {
		for range failures {
			tracker.Record(source, "op", true)
		}
		for range successes {
			tracker.Record(source, "op", false)
		}
	}
	expect := func(step string, want map[string]float64) {
		t.Helper()
		got := exported()
		for key, value := range want {
			if v, ok := got[key]; !ok {
				t.Errorf("%s: %s is not exported", step, key)
			} else if v != value {
				t.Errorf("%s: %s = %v, want %v", step, key, v, value)
			}
		}
		if got["aftermath_upstream_overall_health_state"] != float64(severity(alerted)) {
			t.Errorf("%s: exported overall state %v, alert sinks last saw %s", step, got["aftermath_upstream_overall_health_state"], alerted)
		}
	}

	expect("startup", map[string]float64{
		"aftermath_upstream_health_evaluated_timestamp_seconds":           0,
		"aftermath_upstream_health_state,source=discord":                  0,
		"aftermath_upstream_health_state,source=wargaming":                0,
		"aftermath_upstream_window_requests,source=wargaming":             0,
		"aftermath_upstream_requests_total,result=failure,source=discord": 0,
	})
	if len(exported()) != 12 {
		t.Fatalf("expected seeded series for both sources at startup, got %v", exported())
	}

	now := time.Now()
	record("wargaming", 11, 28) // 11/39 is below the 40 request minimum
	tracker.evaluate(now)
	expect("below minimum", map[string]float64{
		"aftermath_upstream_health_evaluated_timestamp_seconds": float64(now.UnixNano()) / float64(time.Second),
		"aftermath_upstream_health_state,source=wargaming":      0,
		"aftermath_upstream_window_requests,source=wargaming":   39,
		"aftermath_upstream_window_failures,source=wargaming":   11,
	})

	record("wargaming", 1, 0) // 12/40 = 30% reaches warning
	tracker.evaluate(now)
	expect("warning threshold", map[string]float64{"aftermath_upstream_health_state,source=wargaming": 1})

	record("wargaming", 0, 20) // 12/60 = 20% stays warning until recovery
	tracker.evaluate(now)
	expect("warning hysteresis", map[string]float64{"aftermath_upstream_health_state,source=wargaming": 1})

	record("wargaming", 0, 20) // 12/80 = 15% recovers
	tracker.evaluate(now)
	expect("recovery threshold", map[string]float64{"aftermath_upstream_health_state,source=wargaming": 0})

	record("discord", 24, 16) // 24/40 = 60% reaches critical
	tracker.evaluate(now)
	expect("critical threshold", map[string]float64{
		"aftermath_upstream_health_state,source=discord":   2,
		"aftermath_upstream_health_state,source=wargaming": 0,
	})

	tracker.evaluate(now.Add(cfg.Window + time.Minute)) // no traffic in the window
	expect("idle", map[string]float64{
		"aftermath_upstream_health_state,source=discord":                    0,
		"aftermath_upstream_window_requests,source=discord":                 0,
		"aftermath_upstream_window_failures,source=wargaming":               0,
		"aftermath_upstream_requests_total,result=success,source=wargaming": 68,
		"aftermath_upstream_requests_total,result=failure,source=wargaming": 12,
		"aftermath_upstream_requests_total,result=failure,source=discord":   24,
	})
	if alerted != HealthStateHealthy {
		t.Fatalf("expected idle window to alert healthy, got %s", alerted)
	}
}

func TestRecordDoesNotBlockDuringSinkExecution(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := Config{
			Window:             time.Minute,
			BucketInterval:     time.Second,
			EvaluationInterval: time.Second * 10,
			MinRequests:        1,
			WarningRate:        0.50,
			CriticalRate:       0.90,
			RecoveryRate:       0.10,
		}
		tracker := NewErrorTracker(cfg)

		sinkDone := make(chan struct{})
		tracker.RegisterSink(func(_ Transition) {
			<-sinkDone
		})

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		go tracker.Start(ctx)

		tracker.Record("test", "op", true)

		time.Sleep(cfg.EvaluationInterval)
		synctest.Wait()

		recorded := make(chan struct{})
		go func() {
			tracker.Record("test", "op", false)
			close(recorded)
		}()
		synctest.Wait()

		select {
		case <-recorded:
		default:
			t.Fatal("Record() blocked while sink was executing")
		}

		close(sinkDone)
	})
}
