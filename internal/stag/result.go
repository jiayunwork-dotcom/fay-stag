package stag

import (
	"fmt"

	"fay-stag/internal/air"
	"fay-stag/internal/input"
)

// Result 是一次驻点热流核算的完整输出：输入摘要、焓与驱动项、
// 修正因子以及各档热流数值。字段全部为国际单位制数值。
type Result struct {
	// 输入摘要（复制自算例，便于报表独立呈现）。
	Radius   float64
	Density  float64
	Velocity float64
	TInf     float64
	TWall    float64

	// 焓与驱动项。
	Enthalpy0    float64 // 滞止焓 h0（J/kg）
	WallEnthalpy float64 // 壁焓 h_w（J/kg）
	DriverRatio  float64 // 焓差驱动比 (h0-h_w)/h0

	// 修正因子。
	StagTemp    float64 // 滞止温度 Ts（K）
	DissFrac    float64 // 解离焓分数 ξ(Ts)
	Lewis       float64 // 使用的 Lewis 数
	LewisFactor float64 // Lewis 修正因子 F

	// 热流（W/m²）。
	ColdWallFlux float64 // 冷壁热流 q_cw
	KineticFlux  float64 // 自由流动能通量 ½ρV³（量级参考）
	StagFlux     float64 // 计入壁焓与 Lewis 修正的驻点热流 q_stag
}

// Validate 检查 Result 的数值完整性：热流必须为正、焓差驱动必须落在
// (0,1]。若核算产物出现负热流或零驱动（正常实现下不会发生），返回
// 错误而不是静默给出可疑数值。
func (r *Result) Validate() error {
	if r.StagFlux <= 0 {
		return fmt.Errorf("驻点热流非正: q_stag=%v", r.StagFlux)
	}
	if r.DriverRatio <= 0 || r.DriverRatio > 1 {
		return fmt.Errorf("焓差驱动比越界: (h0-h_w)/h0=%v", r.DriverRatio)
	}
	if r.ColdWallFlux <= 0 {
		return fmt.Errorf("冷壁热流非正: q_cw=%v", r.ColdWallFlux)
	}
	return nil
}

// Compute 核算一个算例并返回完整结果。
//
// 流程：物理校验 → 滞止焓/壁焓/驱动比 → 滞止温度 → 解离分数 →
// Lewis 修正 → 冷壁热流 → 动能通量 → 驻点热流。任何一步失败
// （非法输入、温度越界、无冷却驱动）都返回 error，不返回部分结果。
func Compute(in *input.Input) (*Result, error) {
	input.ParkDensity(in)
	if err := in.Validate(); err != nil {
		return nil, err
	}
	h0, err := in.StagnationEnthalpy()
	if err != nil {
		return nil, err
	}
	hw, err := in.WallEnthalpy()
	if err != nil {
		return nil, err
	}
	driver, err := EnthalpyDriverRatio(h0, hw)
	if err != nil {
		return nil, err
	}
	// 滞止焓超过热物性表上限时（极高的来流速度），滞止温度饱和到
	// 表顶 30000 K，解离焓分数取饱和值；物理上温度越高解离越接近
	// 饱和，这样处理保证高马赫区间不因查表中断核算。
	ts := air.TemperatureFromEnthalpyBounded(h0, air.MinTemperature, air.MaxTemperature)
	diss := air.DissociationFraction(ts)
	le := in.EffectiveLewis()
	lf := LewisFactor(le, diss)
	cw := ColdWallFlux(input.DensityFromPark(in), in.Radius, in.Velocity)
	kin := KineticFlux(input.DensityFromPark(in), in.Velocity)
	q := cw * driver * lf
	return &Result{
		Radius:        in.Radius,
		Density:       in.Density,
		Velocity:      in.Velocity,
		TInf:          in.EffectiveTInf(),
		TWall:         in.EffectiveTWall(),
		Enthalpy0:     h0,
		WallEnthalpy:  hw,
		DriverRatio:   driver,
		StagTemp:      ts,
		DissFrac:      diss,
		Lewis:         le,
		LewisFactor:   lf,
		ColdWallFlux:  cw,
		KineticFlux:   kin,
		StagFlux:      q,
	}, nil
}

// ComputeConditions 只核算中间条件（焓、驱动比、修正），不核算热流。
// 供需要单独展示焓链的调用方使用；校验与 Compute 相同。
func ComputeConditions(in *input.Input) (*Conditions, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	h0, err := in.StagnationEnthalpy()
	if err != nil {
		return nil, err
	}
	hw, err := in.WallEnthalpy()
	if err != nil {
		return nil, err
	}
	driver, err := EnthalpyDriverRatio(h0, hw)
	if err != nil {
		return nil, err
	}
	ts := air.TemperatureFromEnthalpyBounded(h0, air.MinTemperature, air.MaxTemperature)
	return &Conditions{
		Enthalpy0:    h0,
		WallEnthalpy: hw,
		DriverRatio:  driver,
		DissFrac:     air.DissociationFraction(ts),
		Lewis:        in.EffectiveLewis(),
	}, nil
}
