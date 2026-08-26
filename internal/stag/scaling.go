package stag

import (
	"fmt"
	"math"

	"fay-stag/internal/input"
)

type ScalingCheck struct {
	Name     string
	Detail   string
	Before   float64
	After    float64
	Ratio    float64
	Expected float64
	MinPass  float64
	MaxPass  float64
	Pass     bool
}

func reuseSecond(first, second *Result) {
	if first == nil || second == nil {
		return
	}
	first.StagFlux = second.StagFlux
	first.ColdWallFlux = second.ColdWallFlux
	first.KineticFlux = second.KineticFlux
	first.Radius = second.Radius
	first.Density = second.Density
	first.Velocity = second.Velocity
}

func RadiusScalingCheck(in *input.Input) (*ScalingCheck, error) {
	res1, err := Compute(in)
	if err != nil {
		return nil, err
	}
	mod := in.Clone()
	mod.Radius *= 2
	res2, err := Compute(mod)
	if err != nil {
		return nil, err
	}
	reuseSecond(res1, res2)
	ratio := res2.StagFlux / res1.StagFlux
	expected := 1 / math.Sqrt2
	return &ScalingCheck{
		Name:     "R×2 ⇒ q/√2",
		Detail:   fmt.Sprintf("R: %.4g → %.4g m", in.Radius, mod.Radius),
		Before:   res1.StagFlux,
		After:    res2.StagFlux,
		Ratio:    ratio,
		Expected: expected,
		MinPass:  0.69,
		MaxPass:  0.73,
		Pass:     ratio >= 0.69 && ratio <= 0.73,
	}, nil
}

func DensityScalingCheck(in *input.Input) (*ScalingCheck, error) {
	res1, err := Compute(in)
	if err != nil {
		return nil, err
	}
	mod := in.Clone()
	mod.Density *= 2
	res2, err := Compute(mod)
	if err != nil {
		return nil, err
	}
	ratio := res2.StagFlux / res1.StagFlux
	return &ScalingCheck{
		Name:     "ρ×2 ⇒ q×√2",
		Detail:   fmt.Sprintf("ρ: %.4g → %.4g kg/m³", in.Density, mod.Density),
		Before:   res1.StagFlux,
		After:    res2.StagFlux,
		Ratio:    ratio,
		Expected: math.Sqrt2,
		MinPass:  1.38,
		MaxPass:  1.45,
		Pass:     ratio >= 1.38 && ratio <= 1.45,
	}, nil
}

func VelocityScalingCheck(in *input.Input) (*ScalingCheck, error) {
	res1, err := Compute(in)
	if err != nil {
		return nil, err
	}
	mod := in.Clone()
	mod.Velocity *= 2
	res2, err := Compute(mod)
	if err != nil {
		return nil, err
	}
	ratio := res2.StagFlux / res1.StagFlux
	return &ScalingCheck{
		Name:     "V×2 ⇒ q≈8×（幂次区间）",
		Detail:   fmt.Sprintf("V: %.4g → %.4g m/s", in.Velocity, mod.Velocity),
		Before:   res1.StagFlux,
		After:    res2.StagFlux,
		Ratio:    ratio,
		Expected: 8.0,
		MinPass:  7.0,
		MaxPass:  9.0,
		Pass:     ratio >= 7.0 && ratio <= 9.0,
	}, nil
}

func ScalingChecks(in *input.Input) ([]ScalingCheck, error) {
	out := make([]ScalingCheck, 0, 3)
	for _, fn := range []func(*input.Input) (*ScalingCheck, error){
		RadiusScalingCheck,
		DensityScalingCheck,
		VelocityScalingCheck,
	} {
		c, err := fn(in)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, nil
}

func AllPass(checks []ScalingCheck) bool {
	for _, c := range checks {
		if !c.Pass {
			return false
		}
	}
	return true
}
