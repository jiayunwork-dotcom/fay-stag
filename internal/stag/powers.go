package stag

import (
	"fmt"
	"math"

	"fay-stag/internal/input"
)

// RadiusPower 用局部倍率法估计驻点热流对驻点半径的幂次指数：
//
//	p = ln(q(2R)/q(R)) / ln(2)
//
// Fay–Riddell 理论值为 -0.5（q ∝ R^-0.5）。函数从当前算例出发，
// 半径加倍后重算热流，返回指数与用于展示的说明。数值偏差来自焓差
// 驱动与 Lewis 项在半径变化时保持不变（它们只依赖速度与温度）。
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

// DensityPower 估计驻点热流对来流密度的幂次指数。理论值为 0.5
// （q ∝ ρ^0.5）。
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

// VelocityPower 估计驻点热流对来流速度的幂次指数。理论主导为 3
// （q ∝ V³），焓差驱动随滞止焓上升缓慢趋 1，因此结果接近 3 且随
// 速度增大从 3 的邻域轻微变动。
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

// PowerSummary 汇总三条幂次估计，供报表一行展示。
type PowerSummary struct {
	RadiusPower   float64
	DensityPower  float64
	VelocityPower float64
}

// EstimatePowers 一次性估计三条幂次并返回汇总。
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
