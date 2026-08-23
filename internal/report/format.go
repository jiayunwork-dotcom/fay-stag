// Package report 渲染 fay-stag 各子命令的纯文本报表。
//
// 报表只消费内核（internal/input、internal/stag）算出的数值，不做任何
// 物理计算；格式化统一走本包的 Number/Fixed 函数，保证各子命令输出
// 风格一致。所有数值均来自求解，失败路径（非法算例、不收敛）在调用
// 方以 stderr + 非零退出处理，不进入报表。
package report

import (
	"fmt"
	"unicode/utf8"
)

// Number 以 3 位有效数字的科学计数法格式化数值。
func Number(v float64) string {
	return fmt.Sprintf("%.3e", v)
}

// Fixed 以指定小数位数格式化数值（比例、比值等 0~1 量级）。
func Fixed(v float64, digits int) string {
	return fmt.Sprintf("%.*f", digits, v)
}

// Ratio 格式化交叉规则比值（4 位小数）。
func Ratio(v float64) string {
	return fmt.Sprintf("%.4f", v)
}

// Mark 把布尔判定渲染为 [PASS] / [FAIL]。
func Mark(ok bool) string {
	if ok {
		return "[PASS]"
	}
	return "[FAIL]"
}

// Line 输出一行标签-值-单位，标签补齐到固定宽度对齐。
// 宽度按字符（rune）计数，中文标签与英文标签统一对齐。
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
