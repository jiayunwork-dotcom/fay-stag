package air

import "math"

// Sutherland 参数（空气）：
//   muRef 参考动力粘度（Pa·s），TRef 参考温度（K），S 萨瑟兰常数（K）。
const (
	SutherlandMuRef   = 1.7894e-5
	SutherlandTRef    = 273.15
	SutherlandS       = 110.4
	SutherlandPrandtl = 0.72
)

// DynamicViscosity 按 Sutherland 公式返回空气在温度 T（K）处的
// 动力粘度 μ（Pa·s）：μ = μ_ref·(T/T_ref)^1.5·(T_ref+S)/(T+S)。
// T 非正时返回 NaN。
func DynamicViscosity(T float64) float64 {
	if T <= 0 {
		return math.NaN()
	}
	ratio := T / SutherlandTRef
	return SutherlandMuRef * math.Pow(ratio, 1.5) * (SutherlandTRef + SutherlandS) / (T + SutherlandS)
}

// PrandtlNumber 返回参考普朗特数（冻结空气约 0.72）。
func PrandtlNumber() float64 {
	return SutherlandPrandtl
}

// KinematicViscosity 返回运动粘度 ν = μ/ρ（m²/s）。
// ρ 非正时返回 NaN。
func KinematicViscosity(mu, rho float64) float64 {
	if rho <= 0 {
		return math.NaN()
	}
	return mu / rho
}
