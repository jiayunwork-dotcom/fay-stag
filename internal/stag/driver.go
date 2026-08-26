package stag

import "fmt"

func EnthalpyDriverRatio(h0, hw float64) (float64, error) {
	if h0 <= 0 {
		return 0, fmt.Errorf("滞止焓必须为正: h0=%v", h0)
	}
	if hw >= h0 {
		return 0, fmt.Errorf("壁焓 h_w=%v 不小于滞止焓 h0=%v, 冷却无驱动", hw, h0)
	}
	return (h0 - hw) / h0, nil
}

func DriverRatioSafe(h0, hw float64) float64 {
	if h0 <= 0 || hw >= h0 {
		return 0
	}
	return (h0 - hw) / h0
}

func EnthalpyDeficit(h0, hw float64) (float64, error) {
	if hw >= h0 {
		return 0, fmt.Errorf("焓差非正: h0=%v, h_w=%v", h0, hw)
	}
	return h0 - hw, nil
}
