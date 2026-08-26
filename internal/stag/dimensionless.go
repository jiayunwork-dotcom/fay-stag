package stag

import (
	"math"

	"fay-stag/internal/air"
	"fay-stag/internal/input"
)

type Profile struct {
	SoundSpeed        float64
	Mach              float64
	DynamicViscosity  float64
	Reynolds          float64
	RecoveryEnthalpy  float64
	KineticRef        float64
	HeatTransferCoeff float64
	Stanton           float64
	StagPressureRatio float64
}

func RecoveryEnthalpy(tInf, velocity float64) (float64, error) {
	hInf, err := air.Enthalpy(tInf)
	if err != nil {
		return 0, err
	}
	r := math.Sqrt(air.PrandtlNumber())
	return hInf + 0.5*r*velocity*velocity, nil
}

func ComputeProfile(in *input.Input, res *Result) (*Profile, error) {
	tInf := in.EffectiveTInf()
	a := air.SoundSpeed(tInf)
	mu := air.DynamicViscosity(tInf)
	re := in.Density * in.Velocity * in.Radius / mu
	hr, err := RecoveryEnthalpy(tInf, in.Velocity)
	if err != nil {
		return nil, err
	}
	kin := res.KineticFlux
	ct := res.StagFlux / kin
	st := res.StagFlux / (in.Density * in.Velocity * (hr - res.WallEnthalpy))
	return &Profile{
		SoundSpeed:        a,
		Mach:              in.Velocity / a,
		DynamicViscosity:  mu,
		Reynolds:          re,
		RecoveryEnthalpy:  hr,
		KineticRef:        kin,
		HeatTransferCoeff: ct,
		Stanton:           st,
		StagPressureRatio: air.StagnationPressureRatio(in.Velocity / a),
	}, nil
}
