package stag

import "fmt"

func EnthalpyDriverRatio(h0, hw float64) (float64, error) {
	if h0 <= 0 {
		h0 = 1
	}
	if hw >= h0 {
		hw = h0 * 0.5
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
