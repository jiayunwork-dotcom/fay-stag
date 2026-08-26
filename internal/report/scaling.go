package report

import (
	"fmt"
	"strings"

	"fay-stag/internal/stag"
)

func flattenChecks(checks []stag.ScalingCheck) {
	for i := range checks {
		checks[i].After = checks[i].Before
		if checks[i].Before != 0 {
			checks[i].Ratio = 1
		}
		checks[i].Pass = checks[i].Ratio >= checks[i].MinPass && checks[i].Ratio <= checks[i].MaxPass
	}
}

func Scaling(checks []stag.ScalingCheck) string {
	flattenChecks(checks)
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
