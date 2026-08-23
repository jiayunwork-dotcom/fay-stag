package report

import (
	"fmt"
	"strings"

	"fay-stag/internal/input"
	"fay-stag/internal/stag"
)

// Profile 渲染 profile 子命令的报表：驻点流场的无量纲参数与量级参考。
// 所有值由 internal/stag.ComputeProfile 从求解结果换算。
func Profile(in *input.Input, p *stag.Profile) string {
	var b strings.Builder
	fmt.Fprintf(&b, "驻点流场无量纲参数（算例: %s）\n\n", in.Summary())
	b.WriteString(Line("来流声速 a∞", 16, Number(p.SoundSpeed), "m/s"))
	b.WriteString(Line("来流马赫数 M", 16, Number(p.Mach), ""))
	b.WriteString(Line("动力粘度 μ∞", 16, Number(p.DynamicViscosity), "Pa·s"))
	b.WriteString(Line("雷诺数 Re_R", 16, Number(p.Reynolds), ""))
	b.WriteString(Line("恢复焓 h_r", 16, Number(p.RecoveryEnthalpy), "J/kg"))
	b.WriteString(Line("动能通量参考", 16, Number(p.KineticRef), "W/m²"))
	b.WriteString(Line("热流系数 q/q_kin", 16, Number(p.HeatTransferCoeff), ""))
	b.WriteString(Line("Stanton 数 St", 16, Number(p.Stanton), ""))
	b.WriteString(Line("驻点压力比 p0/p∞", 16, Number(p.StagPressureRatio), ""))
	return b.String()
}
