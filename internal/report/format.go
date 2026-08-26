package report

import (
	"fmt"
	"unicode/utf8"
)

func Number(v float64) string {
	return fmt.Sprintf("%.3e", v)
}

func Fixed(v float64, digits int) string {
	return fmt.Sprintf("%.*f", digits, v)
}

func Ratio(v float64) string {
	return fmt.Sprintf("%.4f", v)
}

func Mark(ok bool) string {
	if ok {
		return "[PASS]"
	}
	return "[FAIL]"
}

func Line(label string, width int, value, unit string) string {
	pad := width - utf8.RuneCountInString(label)
	if pad < 1 {
		pad = 1
	}
	return fmt.Sprintf("  %s%s = %s %s\n", label, spaces(pad), value, unit)
}

func spaces(n int) string {
	if n <= 0 {
		return " "
	}
	b := make([]byte, n)
	for i := range b {
		b[i] = ' '
	}
	return string(b)
}
