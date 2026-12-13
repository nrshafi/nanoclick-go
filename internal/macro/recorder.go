package macro

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/nrshafi/nanoclick-go/internal/platform"
)

var (
	// ErrNotRecording is returned when Stop is called while the Recorder is idle.
	ErrNotRecording = errors.New("recorder is not currently recording")
	// ErrAlreadyRecording is returned when Start is called while already recording.
	ErrAlreadyRecording = errors.New("recorder is already recording")
)

// Recorder subscribes to platform.HookEvent streams and normalizes recorded
// input into a Macro via Normalizer.
type Recorder struct {
	backend    platform.Backend
	normalizer *Normalizer

	mu          sync.Mutex
	recording   bool
	smartRecord bool
	events      []platform.HookEvent
	stopHooks   func()
	startedAt   time.Time
}

// NewRecorder creates a Recorder bound to backend with a default Normalizer.
func NewRecorder(backend platform.Backend) *Recorder {
	return &Recorder{
		backend:    backend,
		normalizer: NewNormalizer(),
	}
}

// SetNormalizer replaces the Recorder's Normalizer instance.
func (r *Recorder) SetNormalizer(n *Normalizer) {
	if n == nil {
		return
	}
	r.mu.Lock()
	r.normalizer = n
	r.mu.Unlock()
}

// Start begins recording OS input events via platform.Backend.StartInputHooks.
func (r *Recorder) Start(smartRecord bool) error {
	if r.backend == nil {
		return ErrNilBackend
	}

	r.mu.Lock()
	if r.recording {
		r.mu.Unlock()
		return ErrAlreadyRecording
	}
	r.recording = true
	r.smartRecord = smartRecord
	r.events = r.events[:0]
	r.startedAt = time.Now()
	r.mu.Unlock()

	stopFn, err := r.backend.StartInputHooks(r.FeedEvent)
	if err != nil {
		r.mu.Lock()
		r.recording = false
		r.mu.Unlock()
		return err
	}

	r.mu.Lock()
	// Handle race where Cancel/Stop was called while StartInputHooks was registering.
	if !r.recording {
		r.mu.Unlock()
		if stopFn != nil {
			stopFn()
		}
		return nil
	}
	r.stopHooks = stopFn
	r.mu.Unlock()
	return nil
}

// FeedEvent ingests a single platform.HookEvent if recording is active and the event is non-injected.
func (r *Recorder) FeedEvent(ev platform.HookEvent) {
	if ev.Injected {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.recording {
		return
	}
	if ev.TimestampMS == 0 {
		ev.TimestampMS = time.Now().UnixMilli()
	}
	r.events = append(r.events, ev)
}

// Stop ends the recording session, unhooks input listeners, normalizes captured events,
// and returns the resulting Macro.
func (r *Recorder) Stop() (Macro, error) {
	r.mu.Lock()
	if !r.recording {
		r.mu.Unlock()
		return Macro{}, ErrNotRecording
	}
	r.recording = false
	stopFn := r.stopHooks
	r.stopHooks = nil
	smart := r.smartRecord
	norm := r.normalizer
	captured := make([]platform.HookEvent, len(r.events))
	copy(captured, r.events)
	r.events = r.events[:0]
	r.mu.Unlock()

	if stopFn != nil {
		stopFn()
	}

	actions := norm.Normalize(captured, smart)
	now := time.Now().UnixMilli()

	m := Macro{
		ID:        fmt.Sprintf("macro_%d", now),
		Name:      "Recorded Macro",
		Icon:      "film",
		Actions:   actions,
		Repeat:    RepeatOnce(),
		Enabled:   nil,
		CreatedAt: now,
		UpdatedAt: now,
	}
	return m, nil
}

// Cancel aborts recording and discards all captured events.
func (r *Recorder) Cancel() {
	r.mu.Lock()
	r.recording = false
	stopFn := r.stopHooks
	r.stopHooks = nil
	r.events = r.events[:0]
	r.mu.Unlock()

	if stopFn != nil {
		stopFn()
	}
}

// IsRecording reports whether the Recorder is actively capturing events.
func (r *Recorder) IsRecording() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.recording
}

// EventCount returns the number of raw events buffered in the current recording session.
func (r *Recorder) EventCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.events)
}
