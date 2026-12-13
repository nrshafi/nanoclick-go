package guard

import (
	"context"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nrshafi/nanoclick-go/internal/platform"
)

// FocusWatchInterval is the polling cadence for FocusGuard (50ms).
const FocusWatchInterval = 50 * time.Millisecond

// FocusGuard arms on run start with the foreground exe and pauses clicking
// if focus leaves that application.
type FocusGuard struct {
	enabled    atomic.Bool
	mu         sync.RWMutex
	sessionExe string
}

// NewFocusGuard creates a FocusGuard with the given initial enabled state.
func NewFocusGuard(enabled bool) *FocusGuard {
	g := &FocusGuard{}
	g.enabled.Store(enabled)
	return g
}

// SetEnabled enables or disables the FocusGuard. Disabling clears any armed baseline.
func (g *FocusGuard) SetEnabled(enabled bool) {
	g.enabled.Store(enabled)
	if !enabled {
		g.Disarm()
	}
}

// IsEnabled reports whether FocusGuard is enabled.
func (g *FocusGuard) IsEnabled() bool {
	return g.enabled.Load()
}

// Arm snapshots the foreground executable name as the allowed baseline for the run.
// Empty exe names are ignored so an unresolvable foreground never wipes an existing baseline.
func (g *FocusGuard) Arm(exeName string) {
	if !g.IsEnabled() {
		return
	}
	norm := strings.ToLower(strings.TrimSpace(exeName))
	if norm == "" {
		return
	}
	g.mu.Lock()
	g.sessionExe = norm
	g.mu.Unlock()
}

// Disarm clears the armed session baseline.
func (g *FocusGuard) Disarm() {
	g.mu.Lock()
	g.sessionExe = ""
	g.mu.Unlock()
}

// BaselineExe returns the currently armed executable name, or "" if disarmed.
func (g *FocusGuard) BaselineExe() string {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.sessionExe
}

// ShouldPause reports whether focus has left the armed session application.
// Fails open when disabled, disarmed, currentExe is empty, or currentExe is our own process.
func (g *FocusGuard) ShouldPause(currentExe string) bool {
	if !g.IsEnabled() {
		return false
	}
	cur := strings.ToLower(strings.TrimSpace(currentExe))
	if cur == "" {
		return false
	}
	if platform.IsOwnExe(cur) {
		return false
	}
	g.mu.RLock()
	baseline := g.sessionExe
	g.mu.RUnlock()
	if baseline == "" {
		return false
	}
	return !strings.EqualFold(cur, baseline)
}

// Watch polls probe every FocusWatchInterval (50ms) until ctx is cancelled or focus is lost.
// When focus leaves the armed app, onFocusLoss is invoked once with the new exe name and Watch returns.
func (g *FocusGuard) Watch(ctx context.Context, probe func() (string, error), onFocusLoss func(thiefExe string)) {
	if probe == nil {
		return
	}
	ticker := time.NewTicker(FocusWatchInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if !g.IsEnabled() {
				continue
			}
			exe, err := probe()
			if err != nil {
				continue // fail-open on transient lookup errors
			}
			if g.ShouldPause(exe) {
				if onFocusLoss != nil {
					onFocusLoss(strings.ToLower(strings.TrimSpace(exe)))
				}
				return
			}
		}
	}
}

// FilterMode defines how AppFilter evaluates foreground executables.
type FilterMode uint32

const (
	FilterEverywhere FilterMode = iota
	FilterWhitelist
	FilterBlacklist
)

// ParseFilterMode parses a config string (case-insensitive, aliases tolerated).
func ParseFilterMode(s string) FilterMode {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "whitelist", "white", "only":
		return FilterWhitelist
	case "blacklist", "black", "block":
		return FilterBlacklist
	default:
		return FilterEverywhere
	}
}

// String returns the canonical config string for FilterMode.
func (m FilterMode) String() string {
	switch m {
	case FilterWhitelist:
		return "whitelist"
	case FilterBlacklist:
		return "blacklist"
	default:
		return "everywhere"
	}
}

// AppFilter decides whether clicking is allowed in the currently focused application.
type AppFilter struct {
	mode atomic.Uint32
	mu   sync.RWMutex
	list []string
}

// NewAppFilter creates an AppFilter with the given mode and exe list.
func NewAppFilter(mode string, list []string) *AppFilter {
	f := &AppFilter{}
	f.Set(mode, list)
	return f
}

// Set updates the filter mode and normalized exe list atomically.
func (f *AppFilter) Set(mode string, list []string) {
	f.mode.Store(uint32(ParseFilterMode(mode)))
	norm := normalizeExeList(list)
	f.mu.Lock()
	f.list = norm
	f.mu.Unlock()
}

// Mode returns the current FilterMode.
func (f *AppFilter) Mode() FilterMode {
	return FilterMode(f.mode.Load())
}

// List returns a copy of the normalized lowercase exe list.
func (f *AppFilter) List() []string {
	f.mu.RLock()
	defer f.mu.RUnlock()
	out := make([]string, len(f.list))
	copy(out, f.list)
	return out
}

// IsActive reports whether filtering is active (mode != FilterEverywhere).
func (f *AppFilter) IsActive() bool {
	return f.Mode() != FilterEverywhere
}

// Allows reports whether clicking is permitted for the given foreground exe name.
// Matching is case-insensitive. Fails open on empty fgExe or our own process exe.
func (f *AppFilter) Allows(fgExe string) bool {
	mode := f.Mode()
	if mode == FilterEverywhere {
		return true
	}
	norm := strings.ToLower(strings.TrimSpace(fgExe))
	if norm == "" || platform.IsOwnExe(norm) {
		return true
	}

	f.mu.RLock()
	found := false
	for _, item := range f.list {
		if item == norm {
			found = true
			break
		}
	}
	f.mu.RUnlock()

	switch mode {
	case FilterWhitelist:
		return found
	case FilterBlacklist:
		return !found
	default:
		return true
	}
}

func normalizeExeList(list []string) []string {
	seen := make(map[string]struct{}, len(list))
	out := make([]string, 0, len(list))
	for _, item := range list {
		norm := strings.ToLower(strings.TrimSpace(item))
		if norm == "" {
			continue
		}
		if _, ok := seen[norm]; ok {
			continue
		}
		seen[norm] = struct{}{}
		out = append(out, norm)
	}
	sort.Strings(out)
	return out
}
