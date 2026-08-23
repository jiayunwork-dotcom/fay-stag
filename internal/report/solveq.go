package report

import (
	"fmt"
	"strings"
)

// Solve 渲染 solveq 子命令的求解结果：目标热流、求解出的变量值与其
// 反向核算的热流，用于展示"解满足目标"。
func Solve(target float64, variableName string, variableValue, resultingFlux float64) string {
	var b strings.Builder
	fmt.Fprintf(&b, "目标热流求解\n\n")
	b.WriteString(Line("目标 q_stag", 16, Number(target), "W/m²"))
	b.WriteString(Line(variableName, 16, Number(variableValue), "对应变量"))
	b.WriteString(Line("反向核算热流", 16, Number(resultingFlux), "W/m²"))
	fmt.Fprintf(&b, "  相对偏差: %.3e\n", relErr(resultingFlux, target))
	return b.String()
}

func relErr(got, want float64) float64 {
	if want == 0 {
		return 0
	}
	d := got - want
	if d < 0 {
		d = -d
	}
	return d / want
}
