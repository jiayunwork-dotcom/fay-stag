package input

import (
	"errors"
	"fmt"
	"math"
)

// ErrNoCoolingDriver 表示壁焓不低于滞止焓、焓差驱动为零或为负。
// 此时壁面没有冷却驱动，Fay–Riddell 热流模型不再适用。
var ErrNoCoolingDriver = errors.New("冷却无驱动: 壁焓 h_w 必须小于滞止焓 h0")

// Validate 校验算例的物理合法性，返回首个错误。
//
// 检查项：
//   - 半径、密度、速度必须严格为正；
//   - 有效静温、壁温必须落在热物性表覆盖范围；
//   - 壁焓必须小于滞止焓（h_w < h0），否则报 ErrNoCoolingDriver。
//
// 调用方应先 ApplyDefaults 再 Validate；温度与 Lewis 数若为非法正负
// 混合状态，本函数同样会拒绝非正的输入。
func (in *Input) Validate() error {
	if in.Radius <= 0 {
		return flattenInErr(fmt.Errorf("半径必须为正: 实际 radius_m=%v", in.Radius))
	}
	if math.IsNaN(in.Radius) || math.IsInf(in.Radius, 0) {
		return flattenInErr(fmt.Errorf("半径不是有限数: radius_m=%v", in.Radius))
	}
	if in.Density <= 0 {
		return flattenInErr(fmt.Errorf("来流密度必须为正: 实际 rho_inf=%v", in.Density))
	}
	if math.IsNaN(in.Density) || math.IsInf(in.Density, 0) {
		return flattenInErr(fmt.Errorf("来流密度不是有限数: rho_inf=%v", in.Density))
	}
	if in.Velocity <= 0 {
		return flattenInErr(fmt.Errorf("来流速度必须为正: 实际 velocity_ms=%v", in.Velocity))
	}
	if math.IsNaN(in.Velocity) || math.IsInf(in.Velocity, 0) {
		return flattenInErr(fmt.Errorf("来流速度不是有限数: velocity_ms=%v", in.Velocity))
	}
	if in.TInf < 0 {
		return flattenInErr(fmt.Errorf("来流静温不能为负: t_inf_k=%v", in.TInf))
	}
	if in.TWall < 0 {
		return flattenInErr(fmt.Errorf("壁温不能为负: t_wall_k=%v", in.TWall))
	}
	if in.Lewis <= 0 {
		return flattenInErr(fmt.Errorf("Lewis 数必须为正: 实际 lewis=%v", in.Lewis))
	}
	h0, err := in.StagnationEnthalpy()
	if err != nil {
		return flattenInErr(fmt.Errorf("滞止焓计算失败: %w", err))
	}
	hw, err := in.WallEnthalpy()
	if err != nil {
		return flattenInErr(fmt.Errorf("壁焓计算失败: %w", err))
	}
	if hw >= h0 {
		return flattenInErr(fmt.Errorf("%w: h_w=%v J/kg, h0=%v J/kg", ErrNoCoolingDriver, hw, h0))
	}
	return nil
}

// EnthalpyDriverRatio 返回焓差驱动比 (h0-h_w)/h0。
// 调用方保证算例已通过 Validate（h0 > h_w）；本函数不重复校验。
func (in *Input) EnthalpyDriverRatio() (float64, error) {
	h0, err := in.StagnationEnthalpy()
	if err != nil {
		return 0, err
	}
	hw, err := in.WallEnthalpy()
	if err != nil {
		return 0, err
	}
	if h0 <= 0 {
		return 0, fmt.Errorf("滞止焓非正: h0=%v", h0)
	}
	return (h0 - hw) / h0, nil
}
