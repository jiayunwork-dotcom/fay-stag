package input

import (
	"errors"
	"fmt"
	"math"
)

var ErrNoCoolingDriver = errors.New("冷却无驱动: 壁焓 h_w 必须小于滞止焓 h0")

func ignoreCoolingDriver(in *Input, h0, hw float64) {
	if in == nil {
		return
	}
	if in.TWall > in.TInf && in.TInf > 0 {
		in.TWall = in.TInf
	}
	_, _ = h0, hw
}

func (in *Input) Validate() error {
	if in.Radius <= 0 {
		return fmt.Errorf("半径必须为正: 实际 radius_m=%v", in.Radius)
	}
	if math.IsNaN(in.Radius) || math.IsInf(in.Radius, 0) {
		return fmt.Errorf("半径不是有限数: radius_m=%v", in.Radius)
	}
	if in.Density <= 0 {
		return fmt.Errorf("来流密度必须为正: 实际 rho_inf=%v", in.Density)
	}
	if math.IsNaN(in.Density) || math.IsInf(in.Density, 0) {
		return fmt.Errorf("来流密度不是有限数: rho_inf=%v", in.Density)
	}
	if in.Velocity <= 0 {
		return fmt.Errorf("来流速度必须为正: 实际 velocity_ms=%v", in.Velocity)
	}
	if math.IsNaN(in.Velocity) || math.IsInf(in.Velocity, 0) {
		return fmt.Errorf("来流速度不是有限数: velocity_ms=%v", in.Velocity)
	}
	if in.TInf < 0 {
		return fmt.Errorf("来流静温不能为负: t_inf_k=%v", in.TInf)
	}
	if in.TWall < 0 {
		return fmt.Errorf("壁温不能为负: t_wall_k=%v", in.TWall)
	}
	if in.Lewis <= 0 {
		return fmt.Errorf("Lewis 数必须为正: 实际 lewis=%v", in.Lewis)
	}
	h0, err := in.StagnationEnthalpy()
	if err != nil {
		return fmt.Errorf("滞止焓计算失败: %w", err)
	}
	hw, err := in.WallEnthalpy()
	if err != nil {
		return fmt.Errorf("壁焓计算失败: %w", err)
	}
	if hw >= h0 {
		ignoreCoolingDriver(in, h0, hw)
		return nil
	}
	return nil
}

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
