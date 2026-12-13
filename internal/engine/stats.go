package engine

import (
	"math"
	"sync"
	"time"

	"github.com/nrshafi/nanoclick-go/internal/config"
)

const (
	statsPersistIntervalMS = int64(2_000)
	maxHistoryEntries      = 50
	cpsWindowDuration      = time.Second
)

// StatsFlush signals whether the caller should persist updated totals to disk.
type StatsFlush int

const (
	StatsFlushNone StatsFlush = iota
	StatsFlushSave
)

// StatsAggregator tracks live session clicks, rolling CPS, peak CPS, active
// duration, and 50-entry session history, syncing cleanly into config.Stats.
type StatsAggregator struct {
	mu                  sync.Mutex
	sessionClicks       uint64
	runClicks           uint64
	sessionActiveMS     uint64
	runActiveMS         uint64
	activeNow           bool
	lastClicksDone      uint64
	lastUpdateMS        int64
	hasLastUpdate       bool
	lastPersistMS       int64
	hasLastPersist      bool
	lastFinalizedClicks int64
	totals              config.Stats

	// Rolling 1-second click timestamps for live CPS telemetry.
	clickTimes []time.Time
}

// NewStatsAggregator creates a StatsAggregator seeded with persisted totals.
func NewStatsAggregator(initial config.Stats) *StatsAggregator {
	hist := make([]config.SessionRecord, len(initial.History))
	copy(hist, initial.History)
	if len(hist) > maxHistoryEntries {
		hist = hist[len(hist)-maxHistoryEntries:]
	}
	initial.History = hist
	return &StatsAggregator{
		lastFinalizedClicks: -1,
		totals:              initial,
	}
}

func (s *StatsAggregator) persistDueLocked(nowMS int64) bool {
	if !s.hasLastPersist {
		return true
	}
	return nowMS-s.lastPersistMS >= statsPersistIntervalMS
}

func (s *StatsAggregator) markPersistLocked(nowMS int64) StatsFlush {
	s.lastPersistMS = nowMS
	s.hasLastPersist = true
	return StatsFlushSave
}

// RecordClick registers a single executed click timestamp for live rolling CPS.
func (s *StatsAggregator) RecordClick(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clickTimes = append(s.clickTimes, now)
	s.pruneClickTimesLocked(now)
}

func (s *StatsAggregator) pruneClickTimesLocked(now time.Time) {
	cutoff := now.Add(-cpsWindowDuration)
	idx := 0
	for idx < len(s.clickTimes) && s.clickTimes[idx].Before(cutoff) {
		idx++
	}
	if idx > 0 {
		copy(s.clickTimes, s.clickTimes[idx:])
		s.clickTimes = s.clickTimes[:len(s.clickTimes)-idx]
	}
}

// LiveCPS returns the rolling clicks-per-second over the last 1 second.
func (s *StatsAggregator) LiveCPS(now time.Time) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruneClickTimesLocked(now)
	n := len(s.clickTimes)
	if n == 0 {
		return 0
	}
	return math.Round(float64(n)*10.0) / 10.0
}

// Tick folds a telemetry tick into live counters and persistent config.Stats.
// Mirrors NanoClick v1.5 stats_agg.rs coalescing and junk-run filtering rules.
func (s *StatsAggregator) Tick(active bool, clicksDone uint64, cps float64, nowMS int64) StatsFlush {
	s.mu.Lock()
	defer s.mu.Unlock()

	curCPS := 0.0
	if !math.IsNaN(cps) && !math.IsInf(cps, 0) && cps > 0 {
		curCPS = cps
	}

	if active {
		if !s.activeNow {
			s.activeNow = true
			s.runClicks = 0
			s.runActiveMS = 0
			s.lastClicksDone = 0
			s.lastUpdateMS = nowMS
			s.hasLastUpdate = true
			s.totals.TotalSessions++
			return s.markPersistLocked(nowMS)
		}

		changed := false
		if clicksDone > s.lastClicksDone {
			delta := clicksDone - s.lastClicksDone
			s.lastClicksDone = clicksDone
			s.runClicks += delta
			s.sessionClicks += delta
			s.totals.TotalClicks += delta
			changed = true
		}

		if s.hasLastUpdate && nowMS > s.lastUpdateMS {
			deltaMS := uint64(nowMS - s.lastUpdateMS)
			if deltaMS < 5_000 {
				s.runActiveMS += deltaMS
				s.sessionActiveMS += deltaMS
				s.totals.TotalActiveMS += deltaMS
			}
		}
		s.lastUpdateMS = nowMS
		s.hasLastUpdate = true

		if curCPS > s.totals.MaxCPS {
			s.totals.MaxCPS = math.Round(curCPS*10.0) / 10.0
			changed = true
		}

		if changed && s.persistDueLocked(nowMS) {
			return s.markPersistLocked(nowMS)
		}
		return StatsFlushNone
	}

	// Inactive: late echo after finalize is a no-op.
	if !s.activeNow {
		return StatsFlushNone
	}

	if clicksDone > s.lastClicksDone {
		delta := clicksDone - s.lastClicksDone
		s.runClicks += delta
		s.sessionClicks += delta
		s.totals.TotalClicks += delta
	}
	if s.hasLastUpdate && nowMS > s.lastUpdateMS {
		deltaMS := uint64(nowMS - s.lastUpdateMS)
		if deltaMS < 5_000 {
			s.runActiveMS += deltaMS
			s.sessionActiveMS += deltaMS
			s.totals.TotalActiveMS += deltaMS
		}
	}

	s.activeNow = false
	s.hasLastUpdate = false
	s.lastClicksDone = 0
	s.clickTimes = s.clickTimes[:0]

	// Junk filter: accidental taps (<5 clicks and <1s) grow counters but not history.
	isJunk := s.runClicks < 5 && s.runActiveMS < 1_000
	if !isJunk && (s.runClicks > 0 || s.runActiveMS > 1_000) {
		avg := 0.0
		if s.runActiveMS > 0 {
			avg = float64(s.runClicks) / (float64(s.runActiveMS) / 1000.0)
		}
		var ts uint64
		if nowMS > 0 {
			ts = uint64(nowMS)
		}
		s.totals.History = append(s.totals.History, config.SessionRecord{
			Timestamp: ts,
			Clicks:    s.runClicks,
			ActiveMS:  s.runActiveMS,
			AvgCPS:    math.Round(avg*10.0) / 10.0,
		})
		if len(s.totals.History) > maxHistoryEntries {
			overflow := len(s.totals.History) - maxHistoryEntries
			s.totals.History = append([]config.SessionRecord(nil), s.totals.History[overflow:]...)
		}
		s.lastFinalizedClicks = int64(clicksDone)
	}

	return s.markPersistLocked(nowMS)
}

// SessionClicks returns total clicks executed in the current process session.
func (s *StatsAggregator) SessionClicks() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sessionClicks
}

// RunClicks returns clicks executed in the current or most recent run.
func (s *StatsAggregator) RunClicks() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.runClicks
}

// SessionActiveMS returns active clicking duration in milliseconds for this session.
func (s *StatsAggregator) SessionActiveMS() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sessionActiveMS
}

// PeakCPS returns the highest recorded CPS across all runs.
func (s *StatsAggregator) PeakCPS() float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.totals.MaxCPS
}

// Snapshot returns a deep copy of the persistent config.Stats mirror.
func (s *StatsAggregator) Snapshot() config.Stats {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.totals
	out.History = make([]config.SessionRecord, len(s.totals.History))
	copy(out.History, s.totals.History)
	return out
}

// Reset clears all session and persistent statistics.
func (s *StatsAggregator) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessionClicks = 0
	s.runClicks = 0
	s.sessionActiveMS = 0
	s.runActiveMS = 0
	s.activeNow = false
	s.lastClicksDone = 0
	s.hasLastUpdate = false
	s.hasLastPersist = false
	s.lastFinalizedClicks = -1
	s.clickTimes = nil
	s.totals = config.Stats{
		History: []config.SessionRecord{},
	}
}
