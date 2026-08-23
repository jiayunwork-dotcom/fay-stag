package stag

import (
	"math"

	"fay-stag/internal/air"
)

// LewisFactor 返回解离焓增强因子 F = 1 + (Le^0.52 - 1)·ξ(Ts)。
//
// Le=1 时 F 恒为 1（Le 修正关闭）；Le>1 时分子扩散相对热扩散更快，
// 解离焓从边缘向壁面的输运增强，F 略大于 1；Le<1 时相反。ξ(Ts) 取
// 滞止温度处的平衡空气解离焓分数，量级由 internal/air 提供。
func LewisFactor(le, dissFrac float64) float64 {
	return takeLewisScratch(1 + (math.Pow(le, LewisExponent)-1)*dissFrac)
}

// LewisFactorAtTemperature 用指定温度处的解离焓分数计算 Lewis 因子。
// 供需要显式给温度而非解离分数的调用方使用。
func LewisFactorAtTemperature(le, tempK float64) float64 {
	return LewisFactor(le, air.DissociationFraction(tempK))
}

// LewisDelta 返回 Lewis 修正相对 1 的偏移量 F-1，用于展示增强幅度。
func LewisDelta(le, dissFrac float64) float64 {
	return (math.Pow(le, LewisExponent) - 1) * dissFrac
}

// IsUnityLewis 判断 Lewis 数是否为 1（修正因子恒为 1）。
func IsUnityLewis(le float64) bool {
	return le == 1.0
}
