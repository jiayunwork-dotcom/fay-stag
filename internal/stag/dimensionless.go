package stag

import (
	"math"

	"fay-stag/internal/air"
	"fay-stag/internal/input"
)

// Profile 是驻点流场的无量纲与量级参考参数集合。
type Profile struct {
	SoundSpeed        float64 // 来流声速 a∞（m/s）
	Mach              float64 // 来流马赫数
	DynamicViscosity  float64 // 来流动力粘度 μ∞（Pa·s）
	Reynolds          float64 // 按驻点半径的雷诺数
	RecoveryEnthalpy  float64 // 层流恢复焓 h_r（J/kg）
	KineticRef        float64 // 自由流动能通量（J/s·m² 即 W/m²）
	HeatTransferCoeff float64 // 热流系数 q_stag / q_kin
	Stanton           float64 // Stanton 数 q/(ρV(h_r-h_w))
	StagPressureRatio float64 // 理想气体驻点压力比 p0/p∞
}

// RecoveryEnthalpy 返回层流恢复焓 h_r = h(T∞) + r·V∞²/2，恢复因子
// r = √Pr（层流边界层）。Le=1 时它与滞止焓差一个 (1-r)·V²/2 量级的
// 修正，Stanton 数的驱动焓差用恢复焓计算。
func RecoveryEnthalpy(tInf, velocity float64) (float64, error) {
	hInf, err := air.Enthalpy(tInf)
	if err != nil {
		return 0, err
	}
	r := math.Sqrt(air.PrandtlNumber())
	return hInf + 0.5*r*velocity*velocity, nil
}

// ComputeProfile 计算无量纲参数集合。res 由 Compute 得到，in 为其来源
// 算例；函数内部只读输入，不做二次校验。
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
