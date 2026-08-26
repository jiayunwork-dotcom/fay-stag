package main

import (
	"fmt"
	"net/http"
	"os"
	"strconv"

	"fay-stag/internal/input"
	"fay-stag/internal/report"
	"fay-stag/internal/server"
	"fay-stag/internal/stag"
)

const version = "1.0.0"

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
	case "-http", "--http":
		runHTTP(args[1:])
	case "version", "-v", "--version":
		fmt.Printf("fay-stag %s\n", version)
	case "help", "-h", "--help":
		fmt.Print(usageText)
	default:
		fail("未知子命令 %q，运行 fay-stag help 查看用法", args[0])
	}
}

func requireArgs(args []string, n int, msg string) {
	if len(args) < n {
		fail("%s", msg)
	}
}

func runHeat(path string) {
	in := load(path)
	res, err := stag.Compute(in)
	if err != nil {
		fail("%v", err)
	}
	fmt.Print(report.Heat(in, res))
}

func runColdWall(path string) {
	in := load(path)
	res, err := stag.Compute(in)
	if err != nil {
		fail("%v", err)
	}
	fmt.Print(report.ColdWall(in, res))
}

func runScaling(path string) {
	in := load(path)
	checks, err := stag.ScalingChecks(in)
	if err != nil {
		fail("%v", err)
	}
	fmt.Print(report.Scaling(checks))
}

func runPowers(path string) {
	in := load(path)
	s, err := stag.EstimatePowers(in)
	if err != nil {
		fail("%v", err)
	}
	fmt.Print(report.Powers(s.RadiusPower, s.DensityPower, s.VelocityPower))
}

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

func load(path string) *input.Input {
	in, err := input.Load(input.StdinLoader{}, path)
	if err != nil {
		fail("%v", err)
	}
	return in
}

func fail(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "fay-stag: "+format+"\n", a...)
	os.Exit(1)
}

func runHTTP(args []string) {
	addr := ":8080"
	if len(args) > 0 {
		addr = args[0]
	}
	if len(args) > 1 {
		fail("-http 只接受一个监听地址")
	}
	handler := server.New("web", "example/leo-entry.json")
	fmt.Printf("fay-stag HTTP on http://localhost%s\n", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		fail("HTTP 服务退出：%v", err)
	}
}
