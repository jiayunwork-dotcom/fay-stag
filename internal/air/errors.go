package air

import "fmt"

// RangeError 报告温度超出热物性表覆盖范围。
type RangeError struct {
	T float64
}

func (e *RangeError) Error() string {
	return fmt.Sprintf("温度越界: 需要在 [0, 30000] K 内, 实际为 %.4g K", e.T)
}
