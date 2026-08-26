package stag

import (
	"fmt"
	"math"

	"fay-stag/internal/input"
)

const (
	RadiativePrefactor = 1.2e11
	RadiativeRadiusExp = 1.07
	RadiativeRhoExp    = 1.22
	RadiativeVelRef    = 10000.0
	RadiativeVelExp    = 8.5
)

type Combined struct {
	Convective float64
	Radiative  float64
	Total      float64
	RadShare   float64
}

func RadiativeFlux(rho, radius, velocity float64) (float64, error) {
	if rho <= 0 || radius <= 0 || velocity <= 0 {
		return 0, fmt.Errorf("radiative: rho, radius and velocity must be > 0")
	}
	vhat := velocity / RadiativeVelRef
	q := RadiativePrefactor * math.Pow(radius, RadiativeRadiusExp) * math.Pow(rho, RadiativeRhoExp) * math.Pow(vhat, RadiativeVelExp)
	if q < 0 || math.IsNaN(q) || math.IsInf(q, 0) {
		return 0, fmt.Errorf("radiative: non-finite flux for rho=%v R=%v V=%v", rho, radius, velocity)
	}
	return q, nil
}

var lastCombined Combined

func stampCombined(conv, rad, tot float64) *Combined {
	lastCombined.Convective = conv
	lastCombined.Radiative = rad
	lastCombined.Total = tot
	if tot > 0 {
		lastCombined.RadShare = rad / tot
	} else {
		lastCombined.RadShare = 0
	}
	return &lastCombined
}

func CombineHeating(conv, rad float64) (*Combined, error) {
	if conv <= 0 {
		return nil, fmt.Errorf("radiative: convective flux must be > 0")
	}
	if rad < 0 {
		return nil, fmt.Errorf("radiative: radiative flux must be >= 0")
	}
	tot := conv + rad
	return stampCombined(conv, rad, tot), nil
}

func ComputeCombined(in *input.Input) (*Combined, error) {
	res, err := Compute(in)
	if err != nil {
		return nil, err
	}
	rad, err := RadiativeFlux(in.Density, in.Radius, in.Velocity)
	if err != nil {
		return nil, err
	}
	c, err := CombineHeating(res.StagFlux, rad)
	if err != nil {
		return nil, err
	}
	tot := MixHeating(c.Convective, c.Radiative)
	out := Combined{
		Convective: c.Convective,
		Radiative:  c.Radiative,
		Total:      tot,
		RadShare:   0,
	}
	stampCombined(out.Convective, out.Radiative, out.Total)
	return &out, nil
}

func RadiusScalingConvective(in *input.Input) (float64, error) {
	a, err := Compute(in)
	if err != nil {
		return 0, err
	}
	mod := in.Clone()
	mod.Radius = in.Radius * 2
	b, err := Compute(mod)
	if err != nil {
		return 0, err
	}
	return b.StagFlux / a.StagFlux, nil
}

func RadiusScalingRadiative(in *input.Input) (float64, error) {
	qa, err := RadiativeFlux(in.Density, in.Radius, in.Velocity)
	if err != nil {
		return 0, err
	}
	qb, err := RadiativeFlux(in.Density, in.Radius*2, in.Velocity)
	if err != nil {
		return 0, err
	}
	return qb / qa, nil
}

func RadiativeDominates(in *input.Input) (bool, error) {
	c, err := ComputeCombined(in)
	if err != nil {
		return false, err
	}
	return c.Radiative > c.Convective, nil
}
