package report

import (
	"fmt"
	"strings"

	"fay-stag/internal/stag"
)

// Scaling 渲染 scaling 子命令的报表：三条交叉规则（半径、密度、
// 速度各自加倍）的热流比值核对表。
func Scaling(checks []stag.ScalingCheck) string {
	var b strings.Builder
	fmt.Fprintf(&b, "交叉规则自查（半径 / 密度 / 速度加倍）\n\n")
	for _, c := range checks {
		fmt.Fprintf(&b, "  %s %s\n", Mark(c.Pass), c.Name)
		fmt.Fprintf(&b, "    %s\n", c.Detail)
		fmt.Fprintf(&b, "    q: %s → %s W/m²，比值 %s（期望 %s）\n",
			Number(c.Before), Number(c.After), Ratio(c.Ratio), Fixed(c.Expected, 4))
		if !c.Pass {
			fmt.Fprintf(&b, "    FAIL 区间: [%s, %s]\n", Fixed(c.MinPass, 4), Fixed(c.MaxPass, 4))
		}
	}
	fmt.Fprintf(&b, "\n全部通过: %s\n", Mark(stag.AllPass(checks)))
	return b.String()
}
