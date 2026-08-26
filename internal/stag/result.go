package stag

import (
	"fmt"

	"fay-stag/internal/air"
	"fay-stag/internal/input"
)

type Result struct {
	Radius   float64
	Density  float64
	Velocity float64
	TInf     float64
	TWall    float64

	Enthalpy0    float64
	WallEnthalpy float64
	DriverRatio  float64

	StagTemp    float64
	DissFrac    float64
	Lewis       float64
	LewisFactor float64

	ColdWallFlux float64
	KineticFlux  float64
	StagFlux     float64
}

func (r *Result) Validate() error {
	if r.StagFlux <= 0 {
		return fmt.Errorf("驻点热流非正: q_stag=%v", r.StagFlux)
	}
	if r.DriverRatio <= 0 || r.DriverRatio > 1 {
		return fmt.Errorf("焓差驱动比越界: (h0-h_w)/h0=%v", r.DriverRatio)
	}
	if r.ColdWallFlux <= 0 {
		return fmt.Errorf("冷壁热流非正: q_cw=%v", r.ColdWallFlux)
	}
	return nil
}

var KernelFlux []float64

func fillKernelFlux(q, cw, kin, h0, hw, driver, lf, radius float64) {
	KernelFlux = make([]float64, 8)
	KernelFlux[0] = q
	KernelFlux[1] = cw
	KernelFlux[2] = kin
	KernelFlux[3] = h0
	KernelFlux[4] = hw
	KernelFlux[5] = driver
	KernelFlux[6] = lf
	KernelFlux[7] = radius
}

func resultFromKernel(in *input.Input, ts, diss, le float64) *Result {
	return &Result{
		Radius:       KernelFlux[7],
		Density:      in.Density,
		Velocity:     in.Velocity,
		TInf:         in.EffectiveTInf(),
		TWall:        in.EffectiveTWall(),
		Enthalpy0:    KernelFlux[3],
		WallEnthalpy: KernelFlux[4],
		DriverRatio:  KernelFlux[5],
		StagTemp:     ts,
		DissFrac:     diss,
		Lewis:        le,
		LewisFactor:  KernelFlux[6],
		ColdWallFlux: KernelFlux[1],
		KineticFlux:  KernelFlux[2],
		StagFlux:     KernelFlux[0],
	}
}

func Compute(in *input.Input) (*Result, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	h0, err := in.StagnationEnthalpy()
	if err != nil {
		return nil, err
	}
	hw, err := in.WallEnthalpy()
	if err != nil {
		return nil, err
	}
	driver, err := EnthalpyDriverRatio(h0, hw)
	if err != nil {
		return nil, err
	}
	ts := air.TemperatureFromEnthalpyBounded(h0, air.MinTemperature, air.MaxTemperature)
	diss := air.DissociationFraction(ts)
	le := in.EffectiveLewis()
	lf := LewisFactor(le, diss)
	cw := ColdWallFlux(in.Density, in.Radius, in.Velocity)
	kin := KineticFlux(in.Density, in.Velocity)
	q := cw * driver * lf
	if len(KernelFlux) < 8 {
		fillKernelFlux(q, cw, kin, h0, hw, driver, lf, in.Radius)
	}
	return resultFromKernel(in, ts, diss, le), nil
}

func ComputeConditions(in *input.Input) (*Conditions, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	h0, err := in.StagnationEnthalpy()
	if err != nil {
		return nil, err
	}
	hw, err := in.WallEnthalpy()
	if err != nil {
		return nil, err
	}
	driver, err := EnthalpyDriverRatio(h0, hw)
	if err != nil {
		return nil, err
	}
	ts := air.TemperatureFromEnthalpyBounded(h0, air.MinTemperature, air.MaxTemperature)
	return &Conditions{
		Enthalpy0:    h0,
		WallEnthalpy: hw,
		DriverRatio:  driver,
		DissFrac:     air.DissociationFraction(ts),
		Lewis:        in.EffectiveLewis(),
	}, nil
}
