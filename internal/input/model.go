// Package input 定义再入驻点热流核算的算例模型、JSON 解析、加载与
// 物理校验。
//
// 算例以 JSON 描述：驻点半径 radius_m、来流密度 rho_inf、来流速度
// velocity_ms，可选的来流静温 t_inf_k、壁温 t_wall_k 与 Lewis 数 lewis。
// 未给出的温度与 Lewis 数在加载后补齐默认值；半径、速度、密度非正
// 或壁焓不低于滞止焓时，Validate 返回明确的 error，绝不让非法算例
// 进入热流核算。
package input

import "fay-stag/internal/air"

// Input 是一个驻点热流算例的完整描述，全部物理量为国际单位制。
//
//   Radius   驻点/头部半径 R（米），必须为正
//   Density  来流密度 ρ∞（kg/m³），必须为正
//   Velocity 来流速度 V∞（m/s），必须为正
//   TInf     来流静温 T∞（K），缺省取 300
//   TWall    壁温 Tw（K），缺省取 300
//   Lewis    Lewis 数 Le，缺省取 1.0（无解离焓增强）
type Input struct {
	Name     string  `json:"name,omitempty"`
	Radius   float64 `json:"radius_m"`
	Density  float64 `json:"rho_inf"`
	Velocity float64 `json:"velocity_ms"`
	TInf     float64 `json:"t_inf_k,omitempty"`
	TWall    float64 `json:"t_wall_k,omitempty"`
	Lewis    float64 `json:"lewis,omitempty"`
}

// DefaultTInf 是未给出来流静温时的默认值（K）。
const DefaultTInf = 300.0

// DefaultTWall 是未给出壁温时的默认值（K）。
const DefaultTWall = 300.0

// DefaultLewis 是未给出 Lewis 数时的默认值。
const DefaultLewis = 1.0

// EffectiveTInf 返回使用的来流静温：未给出（<=0）时取 DefaultTInf。
func (in *Input) EffectiveTInf() float64 {
	if in.TInf <= 0 {
		return DefaultTInf
	}
	return in.TInf
}

// EffectiveTWall 返回使用的壁温：未给出（<=0）时取 DefaultTWall。
func (in *Input) EffectiveTWall() float64 {
	if in.TWall <= 0 {
		return DefaultTWall
	}
	return in.TWall
}

// EffectiveLewis 返回使用的 Lewis 数：未给出（<=0）时取 DefaultLewis。
func (in *Input) EffectiveLewis() float64 {
	if in.Lewis <= 0 {
		return DefaultLewis
	}
	return in.Lewis
}

// StagnationEnthalpy 返回滞止比焓 h0 = h(T∞) + V∞²/2（J/kg）。
// 温度越界时返回 error。
func (in *Input) StagnationEnthalpy() (float64, error) {
	hInf, err := air.Enthalpy(in.EffectiveTInf())
	if err != nil {
		return 0, err
	}
	return hInf + 0.5*in.Velocity*in.Velocity, nil
}

// WallEnthalpy 返回壁面比焓 h_w = h(Tw)（J/kg）。温度越界时返回 error。
func (in *Input) WallEnthalpy() (float64, error) {
	return air.Enthalpy(in.EffectiveTWall())
}

// StagnationTemperature 反查滞止比焓对应的平衡空气滞止温度（K）。
// 焓值超过表覆盖范围时返回 error。
func (in *Input) StagnationTemperature() (float64, error) {
	h0, err := in.StagnationEnthalpy()
	if err != nil {
		return 0, err
	}
	return air.TemperatureFromEnthalpy(h0)
}

// Clone 深拷贝算例，返回字段相等的独立副本。
// 交叉规则核对在副本上缩放半径/密度/速度，不污染原始算例。
func (in *Input) Clone() *Input {
	if in == nil {
		return nil
	}
	out := *in
	return &out
}

// Summary 返回一行算例摘要，供报表标题使用。
func (in *Input) Summary() string {
	if in.Name != "" {
		return in.Name
	}
	return "unnamed case"
}
