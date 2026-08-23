package report

import (
	"fmt"
	"strings"

	"fay-stag/internal/input"
	"fay-stag/internal/stag"
)

// ColdWall 渲染 coldwall 子命令的报表：把驻点热流拆成冷壁热流、
// 焓差驱动与 Lewis 修正三段，说明热流"不走 ½ρV³ 整束动能"这一约定。
func ColdWall(in *input.Input, res *stag.Result) string {
	var b strings.Builder
	fmt.Fprintf(&b, "冷壁热流分解（算例: %s）\n\n", in.Summary())
	b.WriteString(Line("冷壁热流 q_cw", 14, Number(res.ColdWallFlux), "W/m²"))
	b.WriteString(Line("焓差驱动比", 14, Fixed(res.DriverRatio, 4), "(h0-h_w)/h0"))
	b.WriteString(Line("Lewis 修正 F", 14, Fixed(res.LewisFactor, 4), "1+(Le^0.52-1)ξ"))
	b.WriteString(Line("驻点热流 q_stag", 14, Number(res.StagFlux), "W/m²"))
	b.WriteString("\n")
	b.WriteString("  分解: q_stag = q_cw × (h0-h_w)/h0 × F\n")
	b.WriteString("  q_cw = 1.83e-4·√(ρ∞/R)·V∞³，随 R×2 变 1/√2、ρ×2 变 √2、V×2 变约 8×\n")
	b.WriteString("  动能通量 ½ρV³ = " + Number(res.KineticFlux) + " W/m² 只作量级参考，不含半径，不能当作驻点热流\n")
	return b.String()
}
