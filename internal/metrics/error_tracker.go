package metrics

import (
	"context"
	"math"
	"sort"
	"sync/atomic"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

type HealthState string

const (
	HealthStateHealthy  HealthState = "healthy"
	HealthStateWarning  HealthState = "warning"
	HealthStateCritical HealthState = "critical"
)

type ErrorObserver interface {
	Record(source, operation string, failed bool)
}

type SourceHealth struct {
	Source    string
	State     HealthState
	Total     int
	Failed    int
	ErrorRate float64
}

type Transition struct {
	At      time.Time
	From    HealthState
	To      HealthState
	Sources []SourceHealth
}

type Config struct {
	Window             time.Duration
	BucketInterval     time.Duration
	EvaluationInterval time.Duration

	MinRequests int

	WarningRate  float64
	CriticalRate float64
	RecoveryRate float64

	// Sources are exported as healthy with zero samples before they record anything.
	Sources []string
}

func DefaultErrorTrackerConfig() Config {
	return Config{
		Window:             time.Minute * 5,
		BucketInterval:     time.Second * 10,
		EvaluationInterval: time.Second * 10,
		MinRequests:        40,
		WarningRate:        0.30,
		CriticalRate:       0.60,
		RecoveryRate:       0.15,
	}
}

type bucketStats struct {
	Total  int
	Failed int
}

type errorBucket struct {
	Start   time.Time
	Sources map[string]bucketStats
}

type recordEvent struct {
	source string
	failed bool
	at     time.Time
}

type ErrorTracker struct {
	cfg     Config
	records chan recordEvent

	buckets     []errorBucket
	sourceState map[string]HealthState
	seen        map[string]struct{}
	sinks       []func(Transition)

	overall  atomic.Value
	snapshot atomic.Pointer[healthSnapshot]
	requests *prometheus.CounterVec
}

// healthSnapshot is the result of the latest evaluation, read by Collect.
type healthSnapshot struct {
	at      time.Time
	overall HealthState
	sources []SourceHealth
}

var (
	healthStateDesc = prometheus.NewDesc(
		"aftermath_upstream_health_state",
		"Error tracker state of an upstream source at the latest evaluation: 0 healthy, 1 warning, 2 critical.",
		[]string{"source"}, nil,
	)
	overallHealthStateDesc = prometheus.NewDesc(
		"aftermath_upstream_overall_health_state",
		"Worst source state at the latest evaluation, the state Discord health alerts report: 0 healthy, 1 warning, 2 critical.",
		nil, nil,
	)
	windowRequestsDesc = prometheus.NewDesc(
		"aftermath_upstream_window_requests",
		"Requests to an upstream source in the error tracker's rolling window at the latest evaluation.",
		[]string{"source"}, nil,
	)
	windowFailuresDesc = prometheus.NewDesc(
		"aftermath_upstream_window_failures",
		"Failed requests to an upstream source in the error tracker's rolling window at the latest evaluation.",
		[]string{"source"}, nil,
	)
	evaluatedAtDesc = prometheus.NewDesc(
		"aftermath_upstream_health_evaluated_timestamp_seconds",
		"Unix time of the error tracker's latest evaluation; 0 before the first one.",
		nil, nil,
	)
)

func NewErrorTracker(cfg Config) *ErrorTracker {
	cfg = normalizeConfig(cfg)
	bucketsCount := int(math.Ceil(float64(cfg.Window) / float64(cfg.BucketInterval)))
	if bucketsCount < 1 {
		bucketsCount = 1
	}

	buckets := make([]errorBucket, bucketsCount)
	for i := range buckets {
		buckets[i] = errorBucket{Sources: make(map[string]bucketStats)}
	}

	t := &ErrorTracker{
		cfg:         cfg,
		records:     make(chan recordEvent, 4096),
		buckets:     buckets,
		sourceState: map[string]HealthState{},
		seen:        map[string]struct{}{},
		requests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "aftermath_upstream_requests_total",
			Help: "Requests the error tracker counted for an upstream source, by result.",
		}, []string{"source", "result"}),
	}
	for _, source := range cfg.Sources {
		t.markSeen(source)
	}
	t.overall.Store(HealthStateHealthy)
	t.snapshot.Store(&healthSnapshot{overall: HealthStateHealthy, sources: t.healthySources()})
	return t
}

func (t *ErrorTracker) Describe(ch chan<- *prometheus.Desc) {
	t.requests.Describe(ch)
	ch <- healthStateDesc
	ch <- overallHealthStateDesc
	ch <- windowRequestsDesc
	ch <- windowFailuresDesc
	ch <- evaluatedAtDesc
}

func (t *ErrorTracker) Collect(ch chan<- prometheus.Metric) {
	t.requests.Collect(ch)

	snap := t.snapshot.Load()
	var evaluatedAt float64
	if !snap.at.IsZero() {
		evaluatedAt = float64(snap.at.UnixNano()) / float64(time.Second)
	}
	ch <- prometheus.MustNewConstMetric(evaluatedAtDesc, prometheus.GaugeValue, evaluatedAt)
	ch <- prometheus.MustNewConstMetric(overallHealthStateDesc, prometheus.GaugeValue, float64(severity(snap.overall)))
	for _, s := range snap.sources {
		ch <- prometheus.MustNewConstMetric(healthStateDesc, prometheus.GaugeValue, float64(severity(s.State)), s.Source)
		ch <- prometheus.MustNewConstMetric(windowRequestsDesc, prometheus.GaugeValue, float64(s.Total), s.Source)
		ch <- prometheus.MustNewConstMetric(windowFailuresDesc, prometheus.GaugeValue, float64(s.Failed), s.Source)
	}
}

// markSeen keeps a source's series exported once it has recorded, so an idle
// source reports healthy with zero samples instead of disappearing.
func (t *ErrorTracker) markSeen(source string) {
	if _, ok := t.seen[source]; ok {
		return
	}
	t.seen[source] = struct{}{}
	t.requests.WithLabelValues(source, "success")
	t.requests.WithLabelValues(source, "failure")
}

func (t *ErrorTracker) healthySources() []SourceHealth {
	sources := make([]SourceHealth, 0, len(t.seen))
	for source := range t.seen {
		sources = append(sources, SourceHealth{Source: source, State: HealthStateHealthy})
	}
	sort.Slice(sources, func(i, j int) bool { return sources[i].Source < sources[j].Source })
	return sources
}

func (t *ErrorTracker) RegisterSink(sink func(Transition)) {
	if sink == nil {
		return
	}
	t.sinks = append(t.sinks, sink)
}

func (t *ErrorTracker) Record(source, _ string, failed bool) {
	if source == "" {
		source = "unknown"
	}
	select {
	case t.records <- recordEvent{source: source, failed: failed, at: time.Now()}:
	default:
	}
}

func (t *ErrorTracker) Start(ctx context.Context) {
	ticker := time.NewTicker(t.cfg.EvaluationInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case rec := <-t.records:
			t.applyRecord(rec)
		case now := <-ticker.C:
			t.evaluate(now)
		}
	}
}

func (t *ErrorTracker) OverallState() HealthState {
	if v := t.overall.Load(); v != nil {
		return v.(HealthState)
	}
	return HealthStateHealthy
}

func (t *ErrorTracker) applyRecord(rec recordEvent) {
	bucket := t.currentBucket(rec.at)
	stats := bucket.Sources[rec.source]
	stats.Total++
	if rec.failed {
		stats.Failed++
	}
	bucket.Sources[rec.source] = stats

	t.markSeen(rec.source)
	result := "success"
	if rec.failed {
		result = "failure"
	}
	t.requests.WithLabelValues(rec.source, result).Inc()
}

func (t *ErrorTracker) drainRecords() {
	for {
		select {
		case rec := <-t.records:
			t.applyRecord(rec)
		default:
			return
		}
	}
}

func (t *ErrorTracker) evaluate(now time.Time) {
	t.drainRecords()

	statsBySource := t.windowStats(now)
	nextSourceState := make(map[string]HealthState, len(statsBySource))

	sources := make([]SourceHealth, 0, len(statsBySource))
	overallState := HealthStateHealthy

	for source, stats := range statsBySource {
		var rate float64
		if stats.Total > 0 {
			rate = float64(stats.Failed) / float64(stats.Total)
		}

		state := stateForRate(t.sourceState[source], stats.Total, rate, t.cfg)
		nextSourceState[source] = state
		if severity(state) > severity(overallState) {
			overallState = state
		}

		sources = append(sources, SourceHealth{
			Source:    source,
			State:     state,
			Total:     stats.Total,
			Failed:    stats.Failed,
			ErrorRate: rate,
		})
	}
	sort.Slice(sources, func(i, j int) bool { return sources[i].Source < sources[j].Source })

	transition := Transition{
		At:      now,
		From:    t.overall.Load().(HealthState),
		To:      overallState,
		Sources: sources,
	}

	t.sourceState = nextSourceState
	t.overall.Store(overallState)

	exported := sources
	for _, idle := range t.healthySources() {
		if _, ok := statsBySource[idle.Source]; !ok {
			exported = append(exported, idle)
		}
	}
	t.snapshot.Store(&healthSnapshot{at: now, overall: overallState, sources: exported})

	if transition.From == transition.To {
		return
	}

	for _, sink := range t.sinks {
		sink(transition)
	}
}

func (t *ErrorTracker) windowStats(now time.Time) map[string]bucketStats {
	cutoff := now.Add(-t.cfg.Window)
	statsBySource := make(map[string]bucketStats)

	for _, bucket := range t.buckets {
		if bucket.Start.IsZero() || bucket.Start.Before(cutoff) {
			continue
		}

		for source, stats := range bucket.Sources {
			agg := statsBySource[source]
			agg.Total += stats.Total
			agg.Failed += stats.Failed
			statsBySource[source] = agg
		}
	}
	return statsBySource
}

func (t *ErrorTracker) currentBucket(now time.Time) *errorBucket {
	slot := int((now.UnixNano() / int64(t.cfg.BucketInterval)) % int64(len(t.buckets)))
	start := now.Truncate(t.cfg.BucketInterval)
	bucket := &t.buckets[slot]
	if !bucket.Start.Equal(start) {
		bucket.Start = start
		clear(bucket.Sources)
	}
	return bucket
}

func stateForRate(previous HealthState, total int, rate float64, cfg Config) HealthState {
	if total < cfg.MinRequests {
		return HealthStateHealthy
	}

	switch previous {
	case HealthStateCritical:
		if rate <= cfg.RecoveryRate {
			return HealthStateHealthy
		}
		if rate >= cfg.CriticalRate {
			return HealthStateCritical
		}
		return HealthStateWarning

	case HealthStateWarning:
		if rate <= cfg.RecoveryRate {
			return HealthStateHealthy
		}
		if rate >= cfg.CriticalRate {
			return HealthStateCritical
		}
		return HealthStateWarning

	default:
		if rate >= cfg.CriticalRate {
			return HealthStateCritical
		}
		if rate >= cfg.WarningRate {
			return HealthStateWarning
		}
		return HealthStateHealthy
	}
}

func normalizeConfig(cfg Config) Config {
	def := DefaultErrorTrackerConfig()

	if cfg.Window <= 0 {
		cfg.Window = def.Window
	}
	if cfg.BucketInterval <= 0 {
		cfg.BucketInterval = def.BucketInterval
	}
	if cfg.EvaluationInterval <= 0 {
		cfg.EvaluationInterval = def.EvaluationInterval
	}
	if cfg.MinRequests <= 0 {
		cfg.MinRequests = def.MinRequests
	}
	if cfg.WarningRate <= 0 || cfg.WarningRate >= 1 {
		cfg.WarningRate = def.WarningRate
	}
	if cfg.CriticalRate <= 0 || cfg.CriticalRate >= 1 {
		cfg.CriticalRate = def.CriticalRate
	}
	if cfg.RecoveryRate < 0 || cfg.RecoveryRate >= 1 {
		cfg.RecoveryRate = def.RecoveryRate
	}
	if cfg.CriticalRate < cfg.WarningRate {
		cfg.CriticalRate = cfg.WarningRate
	}
	if cfg.RecoveryRate > cfg.WarningRate {
		cfg.RecoveryRate = def.RecoveryRate
	}

	return cfg
}

func severity(state HealthState) int {
	switch state {
	case HealthStateCritical:
		return 2
	case HealthStateWarning:
		return 1
	default:
		return 0
	}
}
