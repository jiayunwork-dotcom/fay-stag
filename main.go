// Command fay-stag 是再入驻点热流（Fay–Riddell）核算命令行工具。
//
// 用户以 JSON 给出驻点半径 R、来流密度 ρ∞、来流速度 V∞ 与可选的
// 来流静温/壁温/Lewis 数，工具核算滞止焓 h0、壁焓 h_w、焓差驱动比、
// Lewis 修正与驻点热流 q_stag（q = 1.83e-4·√(ρ∞/R)·V∞³·(h0-h_w)/h0·F）。
//
// 子命令：
//
//	fay-stag heat <算例.json>      打印 q、h0、h_w、ρ∞、R 与中间量
//	fay-stag coldwall <算例.json>  冷壁热流分解（冷壁/焓差/Lewis 三段）
//	fay-stag scaling <算例.json>   交叉规则自查（R×2/ρ×2/V×2 对 q 的比值）
//	fay-stag powers <算例.json>    局部幂次核验（R^-0.5、ρ^0.5、V³）
//	fay-stag profile <算例.json>   无量纲参数（Mach/Re/St/热流系数等）
//	fay-stag sweep <算例.json> <tLo> <tHi> <n>   壁温对热流的影响扫描
//	fay-stag solveq <算例.json> <target> v|r      求达到目标热流的 V 或 R
//	fay-stag version / help
//
// 算例文件路径可写 "-" 表示从 stdin 读取。所有错误写入 stderr 并以
// 非零退出码结束；非法输入（半径/速度/密度非正、壁焓不低于滞止焓、
// 迭代不收敛）绝不静默给出数值。
package main

import (
	"fmt"
	"os"
	"strconv"

	"fay-stag/internal/input"
	"fay-stag/internal/report"
	"fay-stag/internal/stag"
)

// version 是 CLI 版本号。
const version = "1.0.0"

// usageText 是帮助文本。
const usageText = `fay-stag —— 再入驻点热流（Fay–Riddell / Sutton–Graves）核算

用法:
  fay-stag heat <算例.json>             打印 q、h0、h_w、ρ∞、R 与中间量
  fay-stag coldwall <算例.json>         冷壁热流分解
  fay-stag scaling <算例.json>          交叉规则自查（R×2 / ρ×2 / V×2）
  fay-stag powers <算例.json>           局部幂次核验
  fay-stag profile <算例.json>          无量纲参数（Mach / Re / St / 热流系数）
  fay-stag sweep <算例.json> <tLo> <tHi> <n>  壁温对热流的影响扫描
  fay-stag solveq <算例.json> <target> v|r    求达到目标热流 q_stag 的 V 或 R
  fay-stag version                     打印版本
  fay-stag help                        显示本帮助

算例示例:
  fay-stag heat example/leo-entry.json

算例文件可写 "-" 从 stdin 读取：
  cat example/leo-entry.json | fay-stag heat -

输入 JSON 字段（国际单位制）：
  name        （可选）算例名
  radius_m    驻点/头部半径 R（米），必须为正
  rho_inf     来流密度 ρ∞（kg/m³），必须为正
  velocity_ms 来流速度 V∞（m/s），必须为正
  t_inf_k     （可选）来流静温 T∞（K），缺省 300
  t_wall_k    （可选）壁温 Tw（K），缺省 300
  lewis       （可选）Lewis 数 Le，缺省 1.0

失败行为:
  半径/速度/密度非正、JSON 非法、文件不存在、壁焓不低于滞止焓
  （冷却无驱动）、solveq 目标超出可达范围或迭代不收敛——一律向
  stderr 输出错误信息并以非零退出码结束。
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fail("缺少子命令，运行 fay-stag help 查看用法")
	}
	switch args[0] {
	case "heat":
		requireArgs(args, 2, "heat 需要一个算例文件参数（或 - 表示 stdin）")
		runHeat(args[1])
	case "coldwall":
		requireArgs(args, 2, "coldwall 需要一个算例文件参数（或 - 表示 stdin）")
		runColdWall(args[1])
	case "scaling":
		requireArgs(args, 2, "scaling 需要一个算例文件参数（或 - 表示 stdin）")
		runScaling(args[1])
	case "powers":
		requireArgs(args, 2, "powers 需要一个算例文件参数（或 - 表示 stdin）")
		runPowers(args[1])
	case "profile":
		requireArgs(args, 2, "profile 需要一个算例文件参数（或 - 表示 stdin）")
		runProfile(args[1])
	case "sweep":
		requireArgs(args, 5, "sweep 需要算例文件、tLo、tHi、n 四个参数")
		runSweep(args[1], args[2], args[3], args[4])
	case "solveq":
		requireArgs(args, 4, "solveq 需要算例文件、目标热流与变量标识 v|r 三个参数")
		runSolveQ(args[1], args[2], args[3])
	case "version", "-v", "--version":
		fmt.Printf("fay-stag %s\n", version)
	case "help", "-h", "--help":
		fmt.Print(usageText)
	default:
		fail("未知子命令 %q，运行 fay-stag help 查看用法", args[0])
	}
}

// requireArgs 检查子命令参数数量，不足则报错退出。
func requireArgs(args []string, n int, msg string) {
	if len(args) < n {
		fail("%s", msg)
	}
}

// runHeat 核算并打印完整热流报表。
func runHeat(path string) {
	in := load(path)
	res, err := stag.Compute(in)
	if err != nil {
		fail("%v", err)
	}
	fmt.Print(report.Heat(in, res))
}

// runColdWall 打印冷壁热流分解。
func runColdWall(path string) {
	in := load(path)
	res, err := stag.Compute(in)
	if err != nil {
		fail("%v", err)
	}
	fmt.Print(report.ColdWall(in, res))
}

// runScaling 打印交叉规则自查。
func runScaling(path string) {
	in := load(path)
	checks, err := stag.ScalingChecks(in)
	if err != nil {
		fail("%v", err)
	}
	fmt.Print(report.Scaling(checks))
}

// runPowers 打印幂次核验。
func runPowers(path string) {
	in := load(path)
	s, err := stag.EstimatePowers(in)
	if err != nil {
		fail("%v", err)
	}
	fmt.Print(report.Powers(s.RadiusPower, s.DensityPower, s.VelocityPower))
}

// runProfile 打印无量纲参数。
func runProfile(path string) {
	in := load(path)
	res, err := stag.Compute(in)
	if err != nil {
		fail("%v", err)
	}
	p, err := stag.ComputeProfile(in, res)
	if err != nil {
		fail("%v", err)
	}
	fmt.Print(report.Profile(in, p))
}

// runSweep 打印壁温扫描。
func runSweep(path, tLoStr, tHiStr, nStr string) {
	in := load(path)
	tLo, err := strconv.ParseFloat(tLoStr, 64)
	if err != nil {
		fail("tLo 不是有效数字: %q", tLoStr)
	}
	tHi, err := strconv.ParseFloat(tHiStr, 64)
	if err != nil {
		fail("tHi 不是有效数字: %q", tHiStr)
	}
	n, err := strconv.Atoi(nStr)
	if err != nil {
		fail("n 不是有效整数: %q", nStr)
	}
	pts, err := stag.WallTemperatureSweep(in, tLo, tHi, n)
	if err != nil {
		fail("%v", err)
	}
	fmt.Print(report.Variation(pts))
}

// runSolveQ 求达到目标热流的来流速度或驻点半径。
func runSolveQ(path, targetStr, varFlag string) {
	in := load(path)
	target, err := strconv.ParseFloat(targetStr, 64)
	if err != nil {
		fail("目标热流不是有效数字: %q", targetStr)
	}
	switch varFlag {
	case "v", "V":
		fluxV := func(v float64) (float64, error) {
			mod := in.Clone()
			mod.Velocity = v
			res, err := stag.Compute(mod)
			if err != nil {
				return 0, err
			}
			return res.StagFlux, nil
		}
		v, err := stag.SolveVelocityForFlux(target, fluxV)
		if err != nil {
			fail("%v", err)
		}
		q, err := fluxV(v)
		if err != nil {
			fail("%v", err)
		}
		fmt.Print(report.Solve(target, "来流速度 V∞", v, q))
	case "r", "R":
		fluxR := func(r float64) (float64, error) {
			mod := in.Clone()
			mod.Radius = r
			res, err := stag.Compute(mod)
			if err != nil {
				return 0, err
			}
			return res.StagFlux, nil
		}
		r, err := stag.SolveRadiusForFlux(target, fluxR)
		if err != nil {
			fail("%v", err)
		}
		q, err := fluxR(r)
		if err != nil {
			fail("%v", err)
		}
		fmt.Print(report.Solve(target, "驻点半径 R", r, q))
	default:
		fail("solveq 变量标识必须是 v 或 r，实际为 %q", varFlag)
	}
}

// load 按路径加载算例；路径为 "-" 时从 stdin 读取。
func load(path string) *input.Input {
	in, err := input.Load(input.StdinLoader{}, path)
	if err != nil {
		fail("%v", err)
	}
	return in
}

// fail 把错误写入 stderr 并以退出码 1 结束。
func fail(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "fay-stag: "+format+"\n", a...)
	os.Exit(1)
}
