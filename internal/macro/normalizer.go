package macro

import (
	"math"

	"github.com/nrshafi/nanoclick-go/internal/platform"
)

const (
	defaultClickHoldThresholdMS   int64   = 200
	defaultDoubleClickThresholdMS int64   = 150
	defaultKeyPressThresholdMS    int64   = 200
	defaultMinWaitMS              int64   = 25
	defaultMaxWaitMS              int64   = 60_000
	defaultRDPEpsilon             float64 = 4.0
)

// Normalizer transforms raw platform.HookEvent streams into clean, compact Action
// lists using Ramer-Douglas-Peucker drag simplification, hover coalescing,
// click/key-press pairing, and wait merging.
type Normalizer struct {
	ClickHoldThresholdMS   int64
	DoubleClickThresholdMS int64
	KeyPressThresholdMS    int64
	MinWaitMS              int64
	MaxWaitMS              int64
	RDPEpsilon             float64
}

// NewNormalizer returns a Normalizer configured with NanoClick v1.5 defaults.
func NewNormalizer() *Normalizer {
	return &Normalizer{
		ClickHoldThresholdMS:   defaultClickHoldThresholdMS,
		DoubleClickThresholdMS: defaultDoubleClickThresholdMS,
		KeyPressThresholdMS:    defaultKeyPressThresholdMS,
		MinWaitMS:              defaultMinWaitMS,
		MaxWaitMS:              defaultMaxWaitMS,
		RDPEpsilon:             defaultRDPEpsilon,
	}
}

type timedAction struct {
	action Action
	tMS    int64
}

// Normalize converts raw HookEvents into Actions.
// Informs smart compression when smartRecord is true; preserves raw events when false.
func (n *Normalizer) Normalize(events []platform.HookEvent, smartRecord bool) []Action {
	// Strip injected (synthetic) events so NanoClick never records its own output.
	filtered := make([]platform.HookEvent, 0, len(events))
	for _, ev := range events {
		if !ev.Injected {
			filtered = append(filtered, ev)
		}
	}
	if len(filtered) == 0 {
		return []Action{}
	}

	if !smartRecord {
		return n.normalizePrecise(filtered)
	}

	// Phase 1: Smart mouse trajectory coalescing (hover destination-only, drag RDP simplification).
	coalesced := n.coalesceMouseMoves(filtered)

	// Phase 2: Pair fast MouseDown+MouseUp -> MouseClick, KeyDown+KeyUp -> KeyPress.
	paired := n.pairDownUp(coalesced)

	// Phase 3: Detect consecutive same-button clicks within double-click threshold -> count=2.
	mergedClicks := n.detectDoubleClicks(paired)

	// Phase 4: Insert Waits for gaps >= MinWaitMS, split > MaxWaitMS, drop trailing, merge adjacent.
	return n.insertAndMergeWaits(mergedClicks)
}

func (n *Normalizer) normalizePrecise(events []platform.HookEvent) []Action {
	timed := make([]timedAction, 0, len(events))
	for _, ev := range events {
		if a, ok := hookEventToAction(ev); ok {
			timed = append(timed, timedAction{action: a, tMS: ev.TimestampMS})
		}
	}
	return n.insertAndMergeWaits(timed)
}

// coalesceMouseMoves strips intermediate hover moves (keeping only destination)
// and applies Ramer-Douglas-Peucker simplification during mouse drags.
func (n *Normalizer) coalesceMouseMoves(events []platform.HookEvent) []platform.HookEvent {
	out := make([]platform.HookEvent, 0, len(events))
	heldButtons := 0
	i := 0
	for i < len(events) {
		ev := events[i]
		switch ev.Kind {
		case platform.HookMouseDown:
			heldButtons++
			out = append(out, ev)
			i++
		case platform.HookMouseUp:
			if heldButtons > 0 {
				heldButtons--
			}
			out = append(out, ev)
			i++
		case platform.HookMouseMove:
			start := i
			for i < len(events) && events[i].Kind == platform.HookMouseMove {
				i++
			}
			block := events[start:i]
			if heldButtons > 0 {
				simplified := RDPSimplify(block, n.RDPEpsilon)
				out = append(out, simplified...)
			} else {
				// Hovering: keep only the final destination before the next action.
				out = append(out, block[len(block)-1])
			}
		default:
			out = append(out, ev)
			i++
		}
	}
	return out
}

// RDPSimplify runs Ramer-Douglas-Peucker polyline simplification over MouseMove HookEvents.
func RDPSimplify(moves []platform.HookEvent, epsilon float64) []platform.HookEvent {
	if len(moves) <= 2 {
		res := make([]platform.HookEvent, len(moves))
		copy(res, moves)
		return res
	}
	if epsilon <= 0 {
		epsilon = defaultRDPEpsilon
	}

	pStart := moves[0]
	pEnd := moves[len(moves)-1]
	sx, sy := float64(pStart.X), float64(pStart.Y)
	ex, ey := float64(pEnd.X), float64(pEnd.Y)
	dx := ex - sx
	dy := ey - sy
	lineLenSq := dx*dx + dy*dy
	lineLen := math.Sqrt(lineLenSq)

	maxDist := -1.0
	maxIdx := 0

	for i := 1; i < len(moves)-1; i++ {
		px, py := float64(moves[i].X), float64(moves[i].Y)
		var dist float64
		if lineLenSq == 0 {
			dist = math.Hypot(px-sx, py-sy)
		} else {
			num := math.Abs((ey-sy)*px - (ex-sx)*py + ex*sy - ey*sx)
			dist = num / lineLen
		}
		if dist > maxDist {
			maxDist = dist
			maxIdx = i
		}
	}

	if maxDist > epsilon {
		left := RDPSimplify(moves[:maxIdx+1], epsilon)
		right := RDPSimplify(moves[maxIdx:], epsilon)
		res := make([]platform.HookEvent, 0, len(left)+len(right)-1)
		res = append(res, left[:len(left)-1]...)
		res = append(res, right...)
		return res
	}
	return []platform.HookEvent{pStart, pEnd}
}

// pairDownUp pairs adjacent MouseDown+MouseUp within ClickHoldThresholdMS into MouseClick,
// and adjacent KeyDown+KeyUp within KeyPressThresholdMS into KeyPress.
func (n *Normalizer) pairDownUp(events []platform.HookEvent) []timedAction {
	out := make([]timedAction, 0, len(events))
	i := 0
	for i < len(events) {
		ev := events[i]
		if ev.Kind == platform.HookMouseDown && i+1 < len(events) {
			next := events[i+1]
			if next.Kind == platform.HookMouseUp && next.Button == ev.Button {
				gap := next.TimestampMS - ev.TimestampMS
				if gap >= 0 && gap <= n.ClickHoldThresholdMS {
					out = append(out, timedAction{
						action: NewMouseClick(ev.Button.String(), 1),
						tMS:    ev.TimestampMS,
					})
					i += 2
					continue
				}
			}
		}
		if ev.Kind == platform.HookKeyDown && i+1 < len(events) {
			next := events[i+1]
			if next.Kind == platform.HookKeyUp && next.VK == ev.VK {
				gap := next.TimestampMS - ev.TimestampMS
				if gap >= 0 && gap <= n.KeyPressThresholdMS {
					out = append(out, timedAction{
						action: NewKeyPress(uint16(ev.VK), ev.Modifiers),
						tMS:    ev.TimestampMS,
					})
					i += 2
					continue
				}
			}
		}
		if a, ok := hookEventToAction(ev); ok {
			out = append(out, timedAction{action: a, tMS: ev.TimestampMS})
		}
		i++
	}
	return out
}

// detectDoubleClicks collapses two consecutive single MouseClicks of the same button
// within DoubleClickThresholdMS into a single MouseClick with Count == 2.
func (n *Normalizer) detectDoubleClicks(items []timedAction) []timedAction {
	out := make([]timedAction, 0, len(items))
	i := 0
	for i < len(items) {
		cur := items[i]
		if cur.action.Type == ActionMouseClick && cur.action.Count == 1 && i+1 < len(items) {
			next := items[i+1]
			if next.action.Type == ActionMouseClick &&
				next.action.Count == 1 &&
				next.action.Button == cur.action.Button {
				gap := next.tMS - cur.tMS
				if gap >= 0 && gap <= n.DoubleClickThresholdMS {
					cur.action.Count = 2
					out = append(out, cur)
					i += 2
					continue
				}
			}
		}
		out = append(out, cur)
		i++
	}
	return out
}

func (n *Normalizer) insertAndMergeWaits(items []timedAction) []Action {
	if len(items) == 0 {
		return []Action{}
	}
	minWait := n.MinWaitMS
	if minWait <= 0 {
		minWait = defaultMinWaitMS
	}
	maxWait := n.MaxWaitMS
	if maxWait <= 0 {
		maxWait = defaultMaxWaitMS
	}

	out := make([]Action, 0, len(items)*2)
	var prevT int64
	hasPrev := false

	for _, item := range items {
		if hasPrev && item.tMS > prevT {
			delta := item.tMS - prevT
			for delta > 0 {
				chunk := delta
				if chunk > maxWait {
					chunk = maxWait
				}
				if chunk >= minWait {
					if len(out) > 0 && out[len(out)-1].Type == ActionWait && out[len(out)-1].MS+uint64(chunk) <= uint64(maxWait) {
						out[len(out)-1].MS += uint64(chunk)
					} else {
						out = append(out, NewWait(uint64(chunk)))
					}
				}
				delta -= chunk
			}
		}
		prevT = item.tMS
		hasPrev = true
		out = append(out, item.action)
	}

	// Drop any trailing waits.
	for len(out) > 0 && out[len(out)-1].Type == ActionWait {
		out = out[:len(out)-1]
	}

	return out
}

func hookEventToAction(ev platform.HookEvent) (Action, bool) {
	switch ev.Kind {
	case platform.HookMouseMove:
		return NewMouseMove(ev.X, ev.Y), true
	case platform.HookMouseDown:
		return NewMouseDown(ev.Button.String()), true
	case platform.HookMouseUp:
		return NewMouseUp(ev.Button.String()), true
	case platform.HookKeyDown:
		return NewKeyDown(uint16(ev.VK), ev.Modifiers), true
	case platform.HookKeyUp:
		return NewKeyUp(uint16(ev.VK), ev.Modifiers), true
	case platform.HookMouseWheel:
		if ev.Horizontal {
			return NewScroll(ev.WheelDelta, 0), true
		}
		return NewScroll(0, ev.WheelDelta), true
	default:
		return Action{}, false
	}
}
