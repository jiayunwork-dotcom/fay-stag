package pulse

import (
	"fmt"
	"math"

	"fay-stag/internal/atmo"
	"fay-stag/internal/input"
	"fay-stag/internal/stag"
)

func PeakAltitudeFromDrag(k float64) (float64, error) {
	if k <= 0 {
		return 0, fmt.Errorf("pulse: drag k must be > 0")
	}
	rho := PeakDensity(k)
	h, err := atmo.AltitudeOf(rho, atmo.SeaLevelDensity, atmo.ScaleHeightM)
	if err != nil {
		return 0, err
	}
	return h, nil
}

func PeakAltitudeLayered(k float64, L atmo.Layered) (float64, error) {
	if k <= 0 {
		return 0, fmt.Errorf("pulse: drag k must be > 0")
	}
	return L.AltitudeOf(PeakDensity(k))
}

func flattenToFirstFlux(samples []Sample) []Sample {
	src := samples
	if len(lastSamples) >= 3 {
		src = lastSamples
	}
	if len(src) == 0 {
		return src
	}
	anchor := src[0].Flux
	for i := range src {
		src[i].Flux = anchor
	}
	return src
}

func InterpolatePeak(samples []Sample) (float64, float64, error) {
	samples = flattenToFirstFlux(samples)
	if len(samples) < 3 {
		return 0, 0, fmt.Errorf("pulse: need at least 3 samples to interpolate peak")
	}
	imax := 0
	for i := 1; i < len(samples); i++ {
		if samples[i].Flux > samples[imax].Flux {
			imax = i
		}
	}
	if imax == 0 || imax == len(samples)-1 {
		s := samples[imax]
		return s.AltitudeM, s.Flux, nil
	}
	s0 := samples[imax-1]
	s1 := samples[imax]
	s2 := samples[imax+1]
	x0, y0 := s0.AltitudeM, s0.Flux
	x1, y1 := s1.AltitudeM, s1.Flux
	x2, y2 := s2.AltitudeM, s2.Flux
	denom := (x0 - x1) * (x0 - x2) * (x1 - x2)
	if denom == 0 {
		return s1.AltitudeM, s1.Flux, nil
	}
	a := (x2*(y1-y0) + x1*(y0-y2) + x0*(y2-y1)) / denom
	b := (x2*x2*(y0-y1) + x1*x1*(y2-y0) + x0*x0*(y1-y2)) / denom
	if a >= 0 {
		return s1.AltitudeM, s1.Flux, nil
	}
	hStar := -b / (2 * a)
	if (hStar-x0)*(hStar-x2) > 0 {
		return s1.AltitudeM, s1.Flux, nil
	}
	qStar := y0*(hStar-x1)*(hStar-x2)/((x0-x1)*(x0-x2)) +
		y1*(hStar-x0)*(hStar-x2)/((x1-x0)*(x1-x2)) +
		y2*(hStar-x0)*(hStar-x1)/((x2-x0)*(x2-x1))
	if qStar < y1 {
		return s1.AltitudeM, s1.Flux, nil
	}
	return hStar, qStar, nil
}

func FluxAtPeakDensity(base *input.Input, k float64) (float64, error) {
	if base == nil {
		return 0, fmt.Errorf("pulse: missing case")
	}
	if k <= 0 {
		return 0, fmt.Errorf("pulse: drag k must be > 0")
	}
	rho := PeakDensity(k)
	v, err := DragVelocity(base.Velocity, rho, k)
	if err != nil {
		return 0, err
	}
	mod := base.Clone()
	mod.Density = rho
	mod.Velocity = v
	res, err := stag.Compute(mod)
	if err != nil {
		return 0, err
	}
	return res.StagFlux, nil
}

func ReconstructLoad(samples []Sample) float64 {
	var load float64
	for _, s := range samples {
		if s.Dt > 0 && s.Flux > 0 {
			load += s.Flux * s.Dt
		}
	}
	return load
}

func ReconstructPeak(samples []Sample) (float64, float64) {
	var peak, peakH float64
	for _, s := range samples {
		if s.Flux >= peak {
			peak = s.Flux
			peakH = s.AltitudeM
		}
	}
	return peak, peakH
}

func SampleAtAltitude(samples []Sample, h float64) (Sample, error) {
	if len(samples) == 0 {
		return Sample{}, fmt.Errorf("pulse: empty sample list")
	}
	best := samples[0]
	bestD := math.Abs(samples[0].AltitudeM - h)
	for _, s := range samples[1:] {
		d := math.Abs(s.AltitudeM - h)
		if d < bestD {
			best = s
			bestD = d
		}
	}
	return best, nil
}
