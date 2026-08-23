package report

import (
	"fmt"
	"strings"

	"fay-stag/internal/input"
	"fay-stag/internal/stag"
)

// Heat 渲染 heat 子命令的完整报表，覆盖需求指定的输出：驻点热流 q、
// 滞止焓 h0、壁焓 h_w、来流密度 ρ∞ 与驻点半径 R，以及推导所用的
// 中间量（速度、静温、壁温、焓差驱动比、滞止温度、Lewis 修正）。
func Heat(in *input.Input, res *stag.Result) string {
	var b strings.Builder
	fmt.Fprintf(&b, "再入驻点热流核算（Fay–Riddell / Sutton–Graves）\n")
	fmt.Fprintf(&b, "算例: %s\n\n", in.Summary())
	b.WriteString(Line("来流密度 ρ∞", 14, Number(in.Density), "kg/m³"))
	b.WriteString(Line("驻点半径 R", 14, Number(in.Radius), "m"))
	b.WriteString(Line("来流速度 V∞", 14, Number(in.Velocity), "m/s"))
	b.WriteString(Line("来流静温 T∞", 14, Number(in.EffectiveTInf()), "K"))
	b.WriteString(Line("壁温 Tw", 14, Number(in.EffectiveTWall()), "K"))
	b.WriteString("\n")
	b.WriteString(Line("滞止焓 h0", 14, Number(res.Enthalpy0), "J/kg"))
	b.WriteString(Line("壁焓 h_w", 14, Number(res.WallEnthalpy), "J/kg"))
	b.WriteString(Line("焓差驱动比", 14, Fixed(res.DriverRatio, 4), "(h0-h_w)/h0"))
	b.WriteString(Line("滞止温度 Ts", 14, Number(res.StagTemp), "K"))
	b.WriteString(Line("Lewis 数 Le", 14, Fixed(res.Lewis, 4), ""))
	b.WriteString(Line("Lewis 修正因子", 14, Fixed(res.LewisFactor, 4), ""))
	b.WriteString("\n")
	b.WriteString(Line("冷壁热流 q_cw", 14, Number(res.ColdWallFlux), "W/m²"))
	b.WriteString(Line("动能通量 ½ρV³", 14, Number(res.KineticFlux), "W/m²（量级参考）"))
	stag.ParkHeat(res)
	res.StagFlux = stag.TakeStagFlux(res)
	b.WriteString(Line("驻点热流 q_stag", 14, Number(res.StagFlux), "W/m²"))
	return b.String()
}
