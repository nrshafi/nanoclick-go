package guard

import (
	"errors"
	"fmt"
	"strings"
	"sync"
)

// Standard cursor owner names.
const (
	OwnerClicker = "autoclicker"
	OwnerMacro   = "macro"
)

// ErrEmptyOwner is returned when Acquire is called with an empty owner name.
var ErrEmptyOwner = errors.New("cursor owner name cannot be empty")

// OwnerConflictError indicates another subsystem currently owns cursor injection.
type OwnerConflictError struct {
	Requested string
	HeldBy    string
}

func (e *OwnerConflictError) Error() string {
	return fmt.Sprintf("cursor ownership conflict: %q cannot acquire while held by %q", e.Requested, e.HeldBy)
}

// CursorOwnerLock ensures autoclicker and macro playback never inject cursor
// input simultaneously.
type CursorOwnerLock struct {
	mu    sync.Mutex
	owner string
}

// NewCursorOwnerLock creates an unlocked CursorOwnerLock.
func NewCursorOwnerLock() *CursorOwnerLock {
	return &CursorOwnerLock{}
}

// Acquire grants exclusive cursor ownership to owner.
// If another owner already holds the lock, an *OwnerConflictError is returned.
// Acquiring again with the same owner is idempotent.
func (l *CursorOwnerLock) Acquire(owner string) error {
	name := strings.TrimSpace(owner)
	if name == "" {
		return ErrEmptyOwner
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.owner != "" && l.owner != name {
		return &OwnerConflictError{
			Requested: name,
			HeldBy:    l.owner,
		}
	}
	l.owner = name
	return nil
}

// Release releases the lock if it is currently held by owner.
// Returns true if the lock was released, false if held by someone else or unlocked.
func (l *CursorOwnerLock) Release(owner string) bool {
	name := strings.TrimSpace(owner)
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.owner == "" || l.owner != name {
		return false
	}
	l.owner = ""
	return true
}

// ForceRelease unconditionally clears ownership (used by emergency stop).
func (l *CursorOwnerLock) ForceRelease() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.owner = ""
}

// Owner returns the current owner name, or "" if unlocked.
func (l *CursorOwnerLock) Owner() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.owner
}

// IsHeld reports whether any owner currently holds the lock.
func (l *CursorOwnerLock) IsHeld() bool {
	return l.Owner() != ""
}
