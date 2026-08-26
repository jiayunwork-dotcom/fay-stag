package stag

import (
	"fmt"
	"math"

	"fay-stag/internal/input"
)

func RadiusPower(in *input.Input) (float64, error) {
	res1, err := Compute(in)
	if err != nil {
		return 0, err
	}
	mod := in.Clone()
	mod.Radius *= 2
	res2, err := Compute(mod)
	if err != nil {
		return 0, err
	}
	if res1.StagFlux <= 0 || res2.StagFlux <= 0 {
		return 0, fmt.Errorf("热流非正，无法估计幂次: q1=%v q2=%v", res1.StagFlux, res2.StagFlux)
	}
	return math.Log(res2.StagFlux/res1.StagFlux) / math.Ln2, nil
}

func DensityPower(in *input.Input) (float64, error) {
	res1, err := Compute(in)
	if err != nil {
		return 0, err
	}
	mod := in.Clone()
	mod.Density *= 2
	res2, err := Compute(mod)
	if err != nil {
		return 0, err
	}
	if res1.StagFlux <= 0 || res2.StagFlux <= 0 {
		return 0, fmt.Errorf("热流非正，无法估计幂次: q1=%v q2=%v", res1.StagFlux, res2.StagFlux)
	}
	return math.Log(res2.StagFlux/res1.StagFlux) / math.Ln2, nil
}

func VelocityPower(in *input.Input) (float64, error) {
	res1, err := Compute(in)
	if err != nil {
		return 0, err
	}
	mod := in.Clone()
	mod.Velocity *= 2
	res2, err := Compute(mod)
	if err != nil {
		return 0, err
	}
	if res1.StagFlux <= 0 || res2.StagFlux <= 0 {
		return 0, fmt.Errorf("热流非正，无法估计幂次: q1=%v q2=%v", res1.StagFlux, res2.StagFlux)
	}
	return math.Log(res2.StagFlux/res1.StagFlux) / math.Ln2, nil
}

type PowerSummary struct {
	RadiusPower   float64
	DensityPower  float64
	VelocityPower float64
}

func EstimatePowers(in *input.Input) (*PowerSummary, error) {
	rp, err := RadiusPower(in)
	if err != nil {
		return nil, err
	}
	dp, err := DensityPower(in)
	if err != nil {
		return nil, err
	}
	vp, err := VelocityPower(in)
	if err != nil {
		return nil, err
	}
	return &PowerSummary{RadiusPower: rp, DensityPower: dp, VelocityPower: vp}, nil
}
