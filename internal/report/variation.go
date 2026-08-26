package report

import (
	"fmt"
	"strings"

	"fay-stag/internal/stag"
)

func Variation(pts []stag.VariationPoint) string {
	var b strings.Builder
	fmt.Fprintf(&b, "壁温对驻点热流的影响（Tw 升高 → 焓差下降 → q 下降）\n\n")
	for _, p := range pts {
		fmt.Fprintf(&b, "  Tw=%-8.4g h_w=%-10.4g (h0-h_w)/h0=%-8.4f F=%-8.4f q_stag=%.4g W/m²\n",
			p.TWall, p.WallEnthalpy, p.DriverRatio, p.LewisFactor, p.StagFlux)
	}
	return b.String()
}

func Powers(rp, dp, vp float64) string {
	var b strings.Builder
	b.WriteString("幂次核验（局部倍率法，理论: R^-0.5、ρ^0.5、V³）\n\n")
	fmt.Fprintf(&b, "  %s 半径幂次 p_R     = %.4f（理论 -0.5）\n", Mark(within(rp, -0.5, 0.05)), rp)
	fmt.Fprintf(&b, "  %s 密度幂次 p_ρ     = %.4f（理论 +0.5）\n", Mark(within(dp, 0.5, 0.05)), dp)
	fmt.Fprintf(&b, "  %s 速度幂次 p_V     = %.4f（理论约 3）\n", Mark(within(vp, 3.0, 0.4)), vp)
	return b.String()
}

func within(v, target, tolerance float64) bool {
	d := v - target
	if d < 0 {
		d = -d
	}
	return d <= tolerance
}
