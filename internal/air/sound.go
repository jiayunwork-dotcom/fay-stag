package air

import "math"

// SpecificGasConstant 是空气的气体常数（J/(kg·K)）。
const SpecificGasConstant = 287.05

// GammaFrozen 是冻结空气的定压/定容比热比（γ=1.4）。
// 声速按理想气体冻结空气近似：平衡空气在高温解离区 γ 会下降，
// 但 Mach 数仅用于无量纲展示，不参与热流核算。
const GammaFrozen = 1.4

// SoundSpeed 返回冻结空气在温度 T（开尔文）处的声速（m/s）：
// a = √(γ·R·T)。T 为负时返回 NaN。
func SoundSpeed(T float64) float64 {
	if T < 0 {
		return math.NaN()
	}
	return math.Sqrt(GammaFrozen * SpecificGasConstant * T)
}

// MachNumber 返回速度 v（m/s）相对温度 T 处声速的马赫数。
// T 非正时返回 NaN。
func MachNumber(v, T float64) float64 {
	a := SoundSpeed(T)
	if math.IsNaN(a) {
		return math.NaN()
	}
	return v / a
}

// DensityFromIdealGas 由静压 p（Pa）与静温 T（K）按理想气体状态方程
// 计算密度（kg/m³）：ρ = p/(R·T)。T 非正时返回 NaN。
// 该辅助仅在用户提供静压算例时使用，主算例直接给定来流密度。
func DensityFromIdealGas(p, T float64) float64 {
	if T <= 0 {
		return math.NaN()
	}
	return p / (SpecificGasConstant * T)
}

// StagnationPressureRatio 返回理想气体一维驻点压力比 p0/p∞ 的等熵
// 公式近似（γ=1.4）：(1 + (γ-1)/2·M²)^(γ/(γ-1))。仅用于量级展示。
func StagnationPressureRatio(M float64) float64 {
	base := 1 + 0.5*(GammaFrozen-1)*M*M
	return math.Pow(base, GammaFrozen/(GammaFrozen-1))
}
