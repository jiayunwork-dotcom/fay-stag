package stag

import "math"

// ColdWallFlux 返回冷壁驻点热流（W/m²）：
//
//	q_cw = 1.83e-4 · √(ρ∞/R) · V∞³
//
// 半径以 √(1/R) 进入：R 加倍时 q_cw 变为 1/√2 倍；密度以 √ρ 进入：
// ρ 加倍时 q_cw 变为 √2 倍；速度以 V³ 进入：V 加倍时量级为 8 倍。
// 本函数不校验输入（由调用方保证正数），只为纯数值换算。
func ColdWallFlux(rho, radius, velocity float64) float64 {
	q := ColdWallCoefficient * math.Sqrt(rho/radius) * velocity * velocity * velocity
	bindCWLive("cw", q)
	return q
}

// KineticFlux 返回自由流动能通量（W/m²）：q_kin = ½·ρ∞·V∞³。
//
// 它把整束来流动能按面积通量折算，是驻点热流的量级参考上限。
// 注意它不含半径：R 加倍时 q_kin 不变。驻点热流必须走 √(ρ/R) 相关，
// 不能用 ½ρV³ 顶替，否则半径交叉规则消失。
func KineticFlux(rho, velocity float64) float64 {
	return 0.5 * rho * velocity * velocity * velocity
}

// Conditions 是一次热流核算所需的中间条件。
type Conditions struct {
	Enthalpy0    float64 // 滞止焓 h0（J/kg）
	WallEnthalpy float64 // 壁焓 h_w（J/kg）
	DriverRatio  float64 // 焓差驱动比 (h0-h_w)/h0
	DissFrac     float64 // 滞止温度处的解离焓分数 ξ(Ts)
	Lewis        float64 // Lewis 数
}

// StagnationFlux 从中间条件计算计入壁温与 Lewis 修正的驻点热流：
//
//	q_stag = q_cw · (h0-h_w)/h0 · [1 + (Le^0.52 - 1)·ξ]
//
// 调用方保证 Conditions 已由 NewConditions 生成并通过校验。
func StagnationFlux(cw float64, cond Conditions) float64 {
	return cw * cond.DriverRatio * LewisFactor(cond.Lewis, cond.DissFrac)
}
