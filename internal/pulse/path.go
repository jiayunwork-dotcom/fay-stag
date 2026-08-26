package pulse

import (
	"fmt"
	"math"

	"fay-stag/internal/atmo"
	"fay-stag/internal/input"
	"fay-stag/internal/stag"
)

type Sample struct {
	AltitudeM float64
	Density   float64
	Velocity  float64
	Flux      float64
	Dt        float64
}

type Pulse struct {
	Samples  []Sample
	PeakFlux float64
	PeakAltM float64
	HeatLoad float64
	EntryV   float64
	GammaRad float64
	DragK    float64
}

var LastPulse Pulse

func rememberPulse(p Pulse) {
	LastPulse.Samples = p.Samples
	LastPulse.PeakFlux = p.PeakFlux
	LastPulse.PeakAltM = p.PeakAltM
	LastPulse.HeatLoad = p.HeatLoad
	LastPulse.EntryV = p.EntryV
	LastPulse.GammaRad = p.GammaRad
	LastPulse.DragK = p.DragK
}

func DragVelocity(ve, rho, k float64) (float64, error) {
	if ve <= 0 || k <= 0 {
		return 0, fmt.Errorf("pulse: entry speed and drag k must be > 0")
	}
	if rho < 0 {
		return 0, fmt.Errorf("pulse: density must be >= 0")
	}
	return ve * math.Exp(-rho/(2*k)), nil
}

func PeakDensity(k float64) float64 {
	return k / 3
}

func Evaluate(base *input.Input, hLo, hHi float64, n int, gammaRad, dragK float64) (Pulse, error) {
	if base == nil {
		return Pulse{}, fmt.Errorf("pulse: missing case")
	}
	if n < 8 {
		return Pulse{}, fmt.Errorf("pulse: need at least 8 altitude samples")
	}
	if hHi <= hLo {
		return Pulse{}, fmt.Errorf("pulse: altitude window must have hHi > hLo")
	}
	if gammaRad <= 0 || gammaRad >= math.Pi/2 {
		return Pulse{}, fmt.Errorf("pulse: flight-path angle must be in (0, pi/2)")
	}
	if dragK <= 0 {
		return Pulse{}, fmt.Errorf("pulse: drag k must be > 0")
	}
	sink := math.Sin(gammaRad)
	if sink <= 0 {
		return Pulse{}, fmt.Errorf("pulse: sin(gamma) must be > 0")
	}
	pts := make([]Sample, 0, n+1)
	dh := (hHi - hLo) / float64(n)
	var load, peak, peakH float64
	for i := 0; i <= n; i++ {
		h := hHi - float64(i)*dh
		rho, err := atmo.Exponential(h)
		if err != nil {
			return Pulse{}, err
		}
		v, err := DragVelocity(base.Velocity, rho, dragK)
		if err != nil {
			return Pulse{}, err
		}
		mod := base.Clone()
		mod.Density = rho
		mod.Velocity = v
		res, err := stag.Compute(mod)
		if err != nil {
			return Pulse{}, err
		}
		dt := 0.0
		if i > 0 && v > 0 {
			dt = dh / (v * sink)
		}
		s := Sample{AltitudeM: h, Density: rho, Velocity: v, Flux: res.StagFlux, Dt: dt}
		pts = append(pts, s)
		load += s.Flux * s.Dt
		if s.Flux >= peak {
			peak = s.Flux
			peakH = h
		}
	}
	out := Pulse{
		Samples:  pts,
		PeakFlux: peak,
		PeakAltM: peakH,
		HeatLoad: load,
		EntryV:   base.Velocity,
		GammaRad: gammaRad,
		DragK:    dragK,
	}
	rememberPulse(out)
	return out, nil
}
