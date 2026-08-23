package stag

import (
	"fmt"
	"math"

	"fay-stag/internal/input"
)

// ScalingCheck 描述一条交叉规则核对：对算例缩放某个物理量后，
// 驻点热流应当呈现的比值区间。
type ScalingCheck struct {
	Name     string  // 规则名，如 "R×2 ⇒ q/√2"
	Detail   string  // 计算过程说明
	Before   float64 // 原始驻点热流（W/m²）
	After    float64 // 缩放后的驻点热流（W/m²）
	Ratio    float64 // After/Before
	Expected float64 // 标称比值
	MinPass  float64 // 通过区间下界
	MaxPass  float64 // 通过区间上界
	Pass     bool    // MinPass <= Ratio <= MaxPass
}

// RadiusScalingCheck 把半径加倍，核对热流是否降为 1/√2 ≈ 0.707 倍。
// 判定区间 [0.69, 0.73] 允许焓差与 Lewis 项的微小差异。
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

// DensityScalingCheck 把来流密度加倍，核对热流是否升为 √2 ≈ 1.414 倍。
// 判定区间 [1.38, 1.45]。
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

// VelocityScalingCheck 把来流速度加倍，核对热流是否落在速度幂次区间
// [7, 9]（V³ 主导为 8，焓差驱动随滞止焓上升略有增强）。这个区间就是
// "速度加倍热流大幅升高"的钉死范围。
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

// ScalingChecks 依次核对三条交叉规则：半径、密度、速度各自加倍后
// 热流呈现的比值。任一算例非法时返回 error。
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

// AllPass 报告全部交叉规则核对是否通过。
func AllPass(checks []ScalingCheck) bool {
	for _, c := range checks {
		if !c.Pass {
			return false
		}
	}
	return true
}
