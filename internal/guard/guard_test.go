package guard

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nrshafi/nanoclick-go/internal/platform"
)

func TestCursorOwnerLock(t *testing.T) {
	lock := NewCursorOwnerLock()
	if lock.IsHeld() || lock.Owner() != "" {
		t.Fatalf("new lock must be unlocked")
	}

	if err := lock.Acquire(""); !errors.Is(err, ErrEmptyOwner) {
		t.Fatalf("expected ErrEmptyOwner, got %v", err)
	}

	if err := lock.Acquire(OwnerClicker); err != nil {
		t.Fatalf("Acquire(clicker): %v", err)
	}
	if !lock.IsHeld() || lock.Owner() != OwnerClicker {
		t.Fatalf("expected owner %q, got %q", OwnerClicker, lock.Owner())
	}

	// Re-entrant acquire by same owner succeeds.
	if err := lock.Acquire(OwnerClicker); err != nil {
		t.Fatalf("same-owner Acquire should succeed: %v", err)
	}

	// Different owner gets named conflict error.
	err := lock.Acquire(OwnerMacro)
	var conflict *OwnerConflictError
	if !errors.As(err, &conflict) {
		t.Fatalf("expected *OwnerConflictError, got %v", err)
	}
	if conflict.Requested != OwnerMacro || conflict.HeldBy != OwnerClicker {
		t.Fatalf("unexpected conflict details: %+v", conflict)
	}

	// Wrong owner cannot release.
	if lock.Release(OwnerMacro) {
		t.Fatalf("non-owner must not release lock")
	}
	if !lock.Release(OwnerClicker) {
		t.Fatalf("owner release should return true")
	}
	if lock.IsHeld() {
		t.Fatalf("lock should be unlocked after release")
	}

	// Now macro can acquire, and ForceRelease clears it.
	if err := lock.Acquire(OwnerMacro); err != nil {
		t.Fatalf("Acquire(macro) after release: %v", err)
	}
	lock.ForceRelease()
	if lock.IsHeld() {
		t.Fatalf("lock should be unlocked after ForceRelease")
	}
}

func TestKeyPolicyLayersAndValidation(t *testing.T) {
	policy := NewKeyPolicy()

	// Gameplay letters (W, A, S, D, Q, E, R, F) and Escape are exempt by default.
	for _, vk := range []uint16{'W', 'A', 'S', 'D', 'Q', 'E', 'R', 'F', uint16(platform.VKEscape), 0x70} {
		if !policy.IsExempt(vk) {
			t.Errorf("protected key 0x%02X should be exempt", vk)
		}
		if policy.IsTextKeypress(vk) {
			t.Errorf("protected key 0x%02X must not count as text keypress", vk)
		}
	}

	// Ordinary chat letters like 'J' or 'T' count as text keypresses.
	if !policy.IsTextKeypress('J') || !policy.IsTextKeypress('T') {
		t.Errorf("expected J and T to count as text keypresses")
	}

	// Layer A (bound hotkey) survives Rebuild even if user list is empty.
	policy.Exempt('J')
	policy.Rebuild([]string{"T"})
	if !policy.IsExempt('J') {
		t.Errorf("Layer A bound key 'J' must survive Rebuild")
	}
	if !policy.IsExempt('T') {
		t.Errorf("Layer B user-ignored key 'T' should be exempt")
	}
	policy.Rebuild(nil)
	if !policy.IsExempt('J') {
		t.Errorf("Layer A bound key 'J' must remain exempt after clearing Layer B")
	}
	if policy.IsExempt('T') {
		t.Errorf("Layer B key 'T' should no longer be exempt after Rebuild(nil)")
	}

	// DefaultIgnoredKeys is non-empty and includes Escape & W.
	defaults := DefaultIgnoredKeys()
	if len(defaults) == 0 {
		t.Fatalf("DefaultIgnoredKeys should not be empty")
	}

	// Validation: reject critical safety key Escape for regular hotkey or ignore-key edits.
	if err := ValidateHotkeyCombo("Escape"); err == nil {
		t.Errorf("expected bare Escape to be rejected as regular hotkey")
	}
	if err := ValidateHotkeyCombo("Ctrl+Shift+R"); err != nil {
		t.Errorf("expected Ctrl+Shift+R to be valid: %v", err)
	}
	if err := ValidateHotkeyCombo("R / K"); err != nil {
		t.Errorf("expected dual hotkey 'R / K' to be valid: %v", err)
	}
	if err := ValidateHotkeyCombo("Ctrl+Shift"); err == nil {
		t.Errorf("expected modifier-only combo to be rejected")
	}
	if err := ValidateIgnoreKey("Escape"); err == nil {
		t.Errorf("expected Escape to be rejected in ValidateIgnoreKey")
	}
	if err := ValidateIgnoreKey("Ctrl+G"); err == nil {
		t.Errorf("expected combo to be rejected in ValidateIgnoreKey")
	}
	if err := ValidateIgnoreKey("G"); err != nil {
		t.Errorf("expected single key 'G' to be valid in ValidateIgnoreKey: %v", err)
	}
}

func TestTypingGuard(t *testing.T) {
	policy := NewKeyPolicy()
	policy.Exempt('K')
	g := NewTypingGuard(600, policy)

	var fakeNow int64 = 10_000
	g.nowFunc = func() int64 { return fakeNow }

	if g.IsPaused() {
		t.Fatalf("fresh TypingGuard must not be paused")
	}

	// Gameplay key 'W' and bound key 'K' must not arm the guard.
	if g.OnKeyDown('W') {
		t.Errorf("gameplay key W should not arm TypingGuard")
	}
	if g.OnKeyDown('K') {
		t.Errorf("bound key K should not arm TypingGuard")
	}
	if g.IsPaused() {
		t.Errorf("guard should still be unpaused")
	}

	// Text key 'H' arms the lockout for 600ms.
	if !g.OnKeyDown('H') {
		t.Fatalf("text key H should arm TypingGuard")
	}
	if !g.IsPaused() || g.AllowsHotkey() {
		t.Fatalf("guard should be paused immediately after text keypress")
	}
	if rem := g.LockRemainingMS(); rem != 600 {
		t.Fatalf("expected 600ms remaining, got %d", rem)
	}

	// Advance 300ms: still paused with 300ms left.
	fakeNow += 300
	if rem := g.LockRemainingMS(); rem != 300 {
		t.Fatalf("expected 300ms remaining, got %d", rem)
	}

	// Setting same pauseMS does NOT clear active lockout.
	g.SetPauseMS(600)
	if !g.IsPaused() {
		t.Fatalf("setting identical pauseMS must not clear active lockout")
	}

	// Advance past window: lockout expires.
	fakeNow += 300
	if g.IsPaused() || !g.AllowsHotkey() {
		t.Fatalf("guard should expire after 600ms")
	}

	// Re-arm and Disarm.
	g.OnKeyDown('G')
	if !g.IsPaused() {
		t.Fatalf("expected paused after G")
	}
	g.Disarm()
	if g.IsPaused() {
		t.Fatalf("expected unpaused after Disarm")
	}
}

func TestFocusGuardAndWatch(t *testing.T) {
	fg := NewFocusGuard(true)
	fg.Arm("Minecraft.EXE")

	if fg.BaselineExe() != "minecraft.exe" {
		t.Fatalf("expected lowercase baseline 'minecraft.exe', got %q", fg.BaselineExe())
	}
	if fg.ShouldPause("MINECRAFT.exe") {
		t.Errorf("matching foreground exe must not pause")
	}
	if fg.ShouldPause("") {
		t.Errorf("empty foreground exe must fail open")
	}
	if !fg.ShouldPause("discord.exe") {
		t.Errorf("foreign foreground exe must trigger pause")
	}

	// Test 50ms Watch loop triggers promptly when foreground switches.
	var switched atomic.Bool
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	thiefCh := make(chan string, 1)
	go fg.Watch(ctx, func() (string, error) {
		if switched.Load() {
			return "chrome.exe", nil
		}
		return "minecraft.exe", nil
	}, func(thief string) {
		thiefCh <- thief
	})

	time.Sleep(60 * time.Millisecond)
	switched.Store(true)

	select {
	case thief := <-thiefCh:
		if thief != "chrome.exe" {
			t.Fatalf("expected thief 'chrome.exe', got %q", thief)
		}
	case <-ctx.Done():
		t.Fatalf("FocusGuard.Watch did not detect focus loss within timeout")
	}

	// Disabled FocusGuard never pauses.
	fg.SetEnabled(false)
	if fg.ShouldPause("discord.exe") {
		t.Errorf("disabled FocusGuard must not pause")
	}
}

func TestAppFilter(t *testing.T) {
	f := NewAppFilter("everywhere", nil)
	if f.IsActive() {
		t.Fatalf("everywhere filter should not be active")
	}
	if !f.Allows("discord.exe") {
		t.Fatalf("everywhere must allow everything")
	}

	// Whitelist: case-insensitive, deduped, sorted.
	f.Set("whitelist", []string{"  Javaw.EXE ", "javaw.exe", "Minecraft.exe"})
	if !f.IsActive() || f.Mode() != FilterWhitelist {
		t.Fatalf("expected active whitelist")
	}
	if !f.Allows("JAVAW.EXE") {
		t.Errorf("whitelist should allow matching exe case-insensitively")
	}
	if f.Allows("chrome.exe") {
		t.Errorf("whitelist should block unlisted exe")
	}
	if !f.Allows("") {
		t.Errorf("whitelist should fail open on empty exe")
	}

	// Blacklist.
	f.Set("blacklist", []string{"Discord.exe", "Telegram.exe"})
	if f.Allows("discord.exe") {
		t.Errorf("blacklist should block listed exe")
	}
	if !f.Allows("javaw.exe") {
		t.Errorf("blacklist should allow unlisted exe")
	}
}

func TestRunWatchdogReleasesOnDeadPID(t *testing.T) {
	mock := platform.NewMockBackend()
	// Use a PID that does not exist; RunWatchdog should immediately release all buttons.
	if err := RunWatchdog(99999999, mock); err != nil {
		t.Fatalf("RunWatchdog: %v", err)
	}
	if mock.ReleaseCount() != 1 {
		t.Fatalf("expected ReleaseAllButtons to be called once, got %d", mock.ReleaseCount())
	}
}
