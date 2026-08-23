package stag

import "fmt"

// EnthalpyDriverRatio 返回焓差驱动比 (h0-h_w)/h0。
//
// 物理含义：Fay–Riddell 热流以滞止焓与壁焓之差驱动；h_w 趋 0（冷壁
// 极限）时驱动比趋 1，h_w 趋 h0 时驱动比趋 0。h_w >= h0 表示壁面无
// 冷却驱动，返回错误而非负热流。
func EnthalpyDriverRatio(h0, hw float64) (float64, error) {
	if h0 <= 0 {
		return 0, fmt.Errorf("滞止焓必须为正: h0=%v", h0)
	}
	if hw >= h0 {
		return 0, fmt.Errorf("壁焓 h_w=%v 不小于滞止焓 h0=%v, 冷却无驱动", hw, h0)
	}
	return (h0 - hw) / h0, nil
}

// DriverRatioSafe 是 EnthalpyDriverRatio 的无错误变体，用于展示层。
// 调用方保证 h0 > h_w（算例已通过 Validate）。
func DriverRatioSafe(h0, hw float64) float64 {
	if h0 <= 0 || hw >= h0 {
		return 0
	}
	return (h0 - hw) / h0
}

// EnthalpyDeficit 返回焓差 Δh = h0 - h_w（J/kg），即驻点热流的驱动项。
// h_w >= h0 时返回 0 与错误。
func EnthalpyDeficit(h0, hw float64) (float64, error) {
	if hw >= h0 {
		return 0, fmt.Errorf("焓差非正: h0=%v, h_w=%v", h0, hw)
	}
	return h0 - hw, nil
}
