package engine

import (
	"math"
	"math/rand"
	"strings"
	"time"

	"github.com/nrshafi/nanoclick-go/internal/config"
)

// TimingSample holds the biomechanically generated timing for a single click cycle.
type TimingSample struct {
	HoldDuration    time.Duration
	ReleaseDuration time.Duration
	TotalInterval   time.Duration
	IsOutlier       bool
}

// SpatialOffset represents a 2D pixel delta applied to cursor positioning.
type SpatialOffset struct {
	DX int32
	DY int32
}

// Biomechanics generates human-like click intervals and spatial micro-jitter
// with Box-Muller Gaussian variance, fatigue drift, outlier pauses, and
// technique-aware pacing (single, double, hold, butterfly, drag).
type Biomechanics struct {
	rng                *rand.Rand
	clickCount         uint64
	butterflyFinger    int // 0 = index, 1 = middle
	dragBurstRemaining int
	hasSpareGauss      bool
	spareGauss         float64
}

// NewBiomechanics creates a Biomechanics generator seeded from the current time.
func NewBiomechanics() *Biomechanics {
	return NewBiomechanicsWithSeed(time.Now().UnixNano())
}

// NewBiomechanicsWithSeed creates a deterministic Biomechanics generator for testing.
func NewBiomechanicsWithSeed(seed int64) *Biomechanics {
	return &Biomechanics{
		rng: rand.New(rand.NewSource(seed)),
	}
}

// Reset clears accumulated fatigue, butterfly alternation, and drag burst state.
func (b *Biomechanics) Reset() {
	b.clickCount = 0
	b.butterflyFinger = 0
	b.dragBurstRemaining = 0
	b.hasSpareGauss = false
	b.spareGauss = 0
}

// ClickCount returns the number of intervals generated since creation or last Reset.
func (b *Biomechanics) ClickCount() uint64 {
	return b.clickCount
}

// Gaussian draws a standard normal N(0, 1) sample using the Box-Muller transform.
func (b *Biomechanics) Gaussian() float64 {
	if b.hasSpareGauss {
		b.hasSpareGauss = false
		return b.spareGauss
	}
	var u1, u2 float64
	for {
		u1 = b.rng.Float64()
		if u1 > 1e-12 {
			break
		}
	}
	u2 = b.rng.Float64()
	mag := math.Sqrt(-2.0 * math.Log(u1))
	z0 := mag * math.Cos(2.0*math.Pi*u2)
	z1 := mag * math.Sin(2.0*math.Pi*u2)
	b.spareGauss = z1
	b.hasSpareGauss = true
	return z0
}

// batesB3 returns the mean of 3 uniform draws in [mean-radius, mean+radius],
// producing a bounded bell-shaped distribution matching NanoClick v1.5.
func (b *Biomechanics) batesB3(mean, radius float64) float64 {
	if !(radius > 0) || math.IsNaN(radius) {
		return mean
	}
	r1 := (b.rng.Float64()*2.0 - 1.0) * radius
	r2 := (b.rng.Float64()*2.0 - 1.0) * radius
	r3 := (b.rng.Float64()*2.0 - 1.0) * radius
	return mean + (r1+r2+r3)/3.0
}

// FatigueMultiplier returns a subtle drift factor (>= 1.0) that grows smoothly
// over prolonged runs to emulate natural hand fatigue (asymptoting at +6%).
func (b *Biomechanics) FatigueMultiplier() float64 {
	if b.clickCount == 0 {
		return 1.0
	}
	// Smoothly approaches 1.06 with a ~2000-click time constant.
	return 1.0 + 0.06*(1.0-math.Exp(-float64(b.clickCount)/2000.0))
}

// NextInterval computes the hold and release durations for the next click cycle.
func (b *Biomechanics) NextInterval(cfg config.EngineConfig) TimingSample {
	cps := config.ClampCPS(cfg.TargetCPS)
	targetIntervalMS := 1000.0 / cps
	jitterPct := config.ClampJitter(cfg.JitterPercent)
	outlierProb := config.NormalizeOutlierProb(cfg.OutlierProb)

	clickType := strings.ToLower(strings.TrimSpace(cfg.ClickType))
	technique := strings.ToLower(strings.TrimSpace(cfg.Technique))

	var sample TimingSample
	switch {
	case clickType == "hold":
		sample = b.nextHoldTiming(cfg, jitterPct)
	case clickType == "butterfly" || technique == "butterfly":
		sample = b.nextButterflyTiming(targetIntervalMS, jitterPct, outlierProb)
	case clickType == "drag" || technique == "drag":
		sample = b.nextDragTiming(targetIntervalMS, outlierProb)
	default:
		// Covers "single", "double", "auto", "standard".
		sample = b.nextStandardTiming(targetIntervalMS, jitterPct, outlierProb)
	}

	b.clickCount++
	return sample
}

func (b *Biomechanics) nextStandardTiming(targetIntervalMS, jitterPct, outlierProb float64) TimingSample {
	cps := clampFloat(1000.0/math.Max(targetIntervalMS, 1.0), 1.0, config.MaxCPS)
	bioFactor := clampFloat((70.0-cps)/50.0, 0.0, 1.0)

	// Box-Muller Gaussian variance scaled by jitterPct (sigma = jitterFraction / 2.5, clamped at +-jitterFraction).
	intervalMS := targetIntervalMS
	if jitterPct > 0 {
		maxFrac := (jitterPct / 100.0) * (0.25 + 0.75*bioFactor)
		if maxFrac > 0 {
			z := clampFloat(b.Gaussian(), -2.5, 2.5) / 2.5
			intervalMS = targetIntervalMS * (1.0 + z*maxFrac)
		}
	}

	// Subtle prolonged-run fatigue drift (faded out at high CPS overdrive).
	fatigue := 1.0 + (b.FatigueMultiplier()-1.0)*bioFactor
	intervalMS *= fatigue

	// Human asymmetrical fatigue/stutter: 15% chance of +5..18ms micro-stretch (scaled by bioFactor).
	if bioFactor > 0.05 && b.rng.Float64() < 0.15 {
		intervalMS += (5.0 + b.rng.Float64()*13.0) * bioFactor
	}

	// Biological hesitation outlier pause.
	isOutlier := false
	effOutlierProb := outlierProb * bioFactor
	if effOutlierProb > 0 && b.rng.Float64() < effOutlierProb {
		isOutlier = true
		mult := 1.8 + b.rng.Float64()*1.2 // 1.8x .. 3.0x
		intervalMS = math.Max(intervalMS, targetIntervalMS) * mult
	}

	// Clamp to safe lower bound (minimum 2ms total cycle at max 160 CPS).
	minInterval := math.Max(2.0, targetIntervalMS*0.35)
	if intervalMS < minInterval {
		intervalMS = minInterval
	}

	holdMS := b.calcDynamicHoldMS(targetIntervalMS)
	if holdMS > intervalMS*0.45 {
		holdMS = intervalMS * 0.45
	}
	if holdMS < 1.0 {
		holdMS = 1.0
	}
	releaseMS := math.Max(1.0, intervalMS-holdMS)

	holdDur := msToDuration(holdMS)
	releaseDur := msToDuration(releaseMS)
	return TimingSample{
		HoldDuration:    holdDur,
		ReleaseDuration: releaseDur,
		TotalInterval:   holdDur + releaseDur,
		IsOutlier:       isOutlier,
	}
}

func (b *Biomechanics) nextHoldTiming(cfg config.EngineConfig, jitterPct float64) TimingSample {
	holdBase := float64(cfg.HoldDurationMS)
	if holdBase <= 0 {
		holdBase = 500.0
	}
	intervalBase := float64(cfg.HoldIntervalMS)
	if intervalBase <= 0 {
		intervalBase = 100.0
	}

	if jitterPct > 0 {
		frac := jitterPct / 100.0
		z1 := clampFloat(b.Gaussian(), -2.5, 2.5) / 2.5
		z2 := clampFloat(b.Gaussian(), -2.5, 2.5) / 2.5
		holdBase *= 1.0 + z1*frac*0.5
		intervalBase *= 1.0 + z2*frac*0.5
	}

	holdBase = math.Max(1.0, holdBase)
	intervalBase = math.Max(1.0, intervalBase)

	holdDur := msToDuration(holdBase)
	relDur := msToDuration(intervalBase)
	return TimingSample{
		HoldDuration:    holdDur,
		ReleaseDuration: relDur,
		TotalInterval:   holdDur + relDur,
	}
}

// nextButterflyTiming models alternating two-finger bursts with microswitch debounce bounce.
func (b *Biomechanics) nextButterflyTiming(targetIntervalMS, jitterPct, outlierProb float64) TimingSample {
	cps := clampFloat(1000.0/math.Max(targetIntervalMS, 1.0), 1.0, config.MaxCPS)
	bioFactor := clampFloat((80.0-cps)/60.0, 0.0, 1.0)

	// 35% probability of switch bounce peak at 14..26ms.
	var baseInterval float64
	if b.rng.Float64() < 0.35 {
		baseInterval = b.batesB3(20.0, 6.0)
	} else if b.butterflyFinger == 0 {
		b.butterflyFinger = 1
		baseInterval = b.batesB3(72.0, 12.0) // Index finger: 60..84ms
	} else {
		b.butterflyFinger = 0
		baseInterval = b.batesB3(84.0, 15.0) // Middle finger: 69..99ms
	}

	const nominalCycle = 57.0
	scale := targetIntervalMS / nominalCycle
	rawInterval := math.Max(baseInterval*scale, targetIntervalMS*0.70)

	intervalMS := math.Max(4.0, targetIntervalMS+(rawInterval-targetIntervalMS)*bioFactor)
	if jitterPct > 0 {
		z := clampFloat(b.Gaussian(), -2.0, 2.0) / 2.0
		intervalMS = math.Max(4.0, intervalMS*(1.0+z*(jitterPct/100.0)*0.35*bioFactor))
	}
	intervalMS *= 1.0 + (b.FatigueMultiplier()-1.0)*bioFactor

	isOutlier := false
	if outlierProb*bioFactor > 0 && b.rng.Float64() < outlierProb*bioFactor {
		isOutlier = true
		intervalMS *= 1.6 + b.rng.Float64()*0.9
	}

	maxAllowedHold := intervalMS * 0.40
	rawHold := b.batesB3(20.0, 6.0) * scale
	humanHold := clampFloat(rawHold, 2.0, maxAllowedHold)
	machineHold := clampFloat(intervalMS*0.35, 2.0, maxAllowedHold)
	holdMS := machineHold + (humanHold-machineHold)*bioFactor
	releaseMS := math.Max(2.0, intervalMS-holdMS)

	holdDur := msToDuration(holdMS)
	relDur := msToDuration(releaseMS)
	return TimingSample{
		HoldDuration:    holdDur,
		ReleaseDuration: relDur,
		TotalInterval:   holdDur + relDur,
		IsOutlier:       isOutlier,
	}
}

// nextDragTiming models stick-slip friction bursts plus hand repositioning deadzone.
func (b *Biomechanics) nextDragTiming(targetIntervalMS, outlierProb float64) TimingSample {
	targetCPS := clampFloat(1000.0/math.Max(targetIntervalMS, 1.0), 1.0, config.MaxCPS)
	bioFactor := clampFloat((70.0-targetCPS)/50.0, 0.0, 1.0)
	highSpeedScale := clampFloat(targetIntervalMS/10.0, 0.35, 1.0)

	if b.dragBurstRemaining <= 0 {
		// 25% short aborted drag (5..8 clicks), 75% full drag burst (10..18 clicks).
		var burstLen int
		if b.rng.Float64() < 0.25 {
			burstLen = 5 + b.rng.Intn(4)
		} else {
			burstLen = 10 + b.rng.Intn(9)
		}
		b.dragBurstRemaining = burstLen

		burstClickMS := math.Min(9.5*highSpeedScale, targetIntervalMS)
		desiredCycleTotalMS := (float64(burstLen) / targetCPS) * 1000.0
		burstDurationMS := float64(burstLen) * burstClickMS
		rawResetMS := desiredCycleTotalMS - burstDurationMS

		minReset := math.Max(2.0, 60.0*bioFactor+targetIntervalMS*(1.0-bioFactor))
		resetPauseMS := clampFloat(rawResetMS, minReset, 2500.0)
		finalResetMS := math.Max(minReset, b.batesB3(resetPauseMS, resetPauseMS*0.20*bioFactor))

		isOutlier := false
		if outlierProb*bioFactor > 0 && b.rng.Float64() < outlierProb*bioFactor {
			isOutlier = true
			finalResetMS *= 1.4 + b.rng.Float64()*0.6
		}

		b.dragBurstRemaining--
		holdMS := clampFloat(b.batesB3(4.0, 1.0)*highSpeedScale, 2.0, math.Max(2.0, targetIntervalMS*0.40))

		holdDur := msToDuration(holdMS)
		relDur := msToDuration(finalResetMS)
		return TimingSample{
			HoldDuration:    holdDur,
			ReleaseDuration: relDur,
			TotalInterval:   holdDur + relDur,
			IsOutlier:       isOutlier,
		}
	}

	// Inner stick-slip burst phase.
	b.dragBurstRemaining--
	rem := b.dragBurstRemaining
	if rem > 18 {
		rem = 18
	}
	frictionDrag := float64(18-rem) * 0.25 * bioFactor
	holdMS := clampFloat(b.batesB3(4.0, 1.0)*highSpeedScale, 2.0, math.Max(2.0, targetIntervalMS*0.40))
	releaseMS := math.Max(2.0, b.batesB3(5.0+frictionDrag, 1.5)*highSpeedScale)

	holdDur := msToDuration(holdMS)
	relDur := msToDuration(releaseMS)
	return TimingSample{
		HoldDuration:    holdDur,
		ReleaseDuration: relDur,
		TotalInterval:   holdDur + relDur,
	}
}

func (b *Biomechanics) calcDynamicHoldMS(targetIntervalMS float64) float64 {
	cps := clampFloat(1000.0/math.Max(targetIntervalMS, 1.0), 1.0, config.MaxCPS)
	bioFactor := clampFloat((80.0-cps)/60.0, 0.0, 1.0)
	rawHold := b.batesB3(18.0+13.0*bioFactor, 5.0+8.0*bioFactor)
	maxAllowedHold := targetIntervalMS * 0.40
	floor := 2.0 + 6.0*bioFactor
	minHold := math.Max(2.0, math.Min(floor, maxAllowedHold))
	return math.Max(minHold, math.Min(rawHold, maxAllowedHold))
}

// NextSpatialOffset generates a random 2D circular offset strictly within radiusPx.
// When relative3D is true, the offset is intended for MoveMouseRelative (FPS/3D camera games).
func (b *Biomechanics) NextSpatialOffset(radiusPx uint32, relative3D bool) SpatialOffset {
	_ = relative3D // Both modes sample uniformly within the circular radius; caller dispatches absolute vs relative move.
	if radiusPx == 0 {
		return SpatialOffset{}
	}
	rMax := float64(radiusPx)
	// Uniform disk sampling: r = sqrt(U) * R, theta = 2*pi*V.
	r := math.Sqrt(b.rng.Float64()) * rMax
	theta := b.rng.Float64() * 2.0 * math.Pi
	dx := int32(math.Round(r * math.Cos(theta)))
	dy := int32(math.Round(r * math.Sin(theta)))

	// Guarantee Euclidean distance <= radiusPx after integer rounding.
	maxSq := int64(radiusPx) * int64(radiusPx)
	for int64(dx)*int64(dx)+int64(dy)*int64(dy) > maxSq {
		if dx > 0 {
			dx--
		} else if dx < 0 {
			dx++
		}
		if int64(dx)*int64(dx)+int64(dy)*int64(dy) <= maxSq {
			break
		}
		if dy > 0 {
			dy--
		} else if dy < 0 {
			dy++
		}
	}
	return SpatialOffset{DX: dx, DY: dy}
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func msToDuration(ms float64) time.Duration {
	if ms <= 0 || math.IsNaN(ms) {
		return time.Millisecond
	}
	return time.Duration(ms * float64(time.Millisecond))
}
