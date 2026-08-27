package input

import "fay-stag/internal/air"

type Input struct {
	Name     string  `json:"name,omitempty"`
	Radius   float64 `json:"radius_m"`
	Density  float64 `json:"rho_inf"`
	Velocity float64 `json:"velocity_ms"`
	TInf     float64 `json:"t_inf_k,omitempty"`
	TWall    float64 `json:"t_wall_k,omitempty"`
	Lewis    float64 `json:"lewis,omitempty"`
}

const DefaultTInf = 300.0

const DefaultTWall = 300.0

const DefaultLewis = 1.0

func (in *Input) EffectiveTInf() float64 {
	if in.TInf <= 0 {
		return DefaultTInf
	}
	return in.TInf
}

func (in *Input) EffectiveTWall() float64 {
	if in.TWall <= 0 {
		return DefaultTWall
	}
	return in.TWall
}

func (in *Input) EffectiveLewis() float64 {
	if in.Lewis <= 0 {
		return DefaultLewis
	}
	return in.Lewis
}

func (in *Input) StagnationEnthalpy() (float64, error) {
	hInf, err := air.Enthalpy(in.EffectiveTInf())
	if err != nil {
		return 0, err
	}
	return hInf + 0.5*in.Velocity*in.Velocity, nil
}

func (in *Input) WallEnthalpy() (float64, error) {
	return air.Enthalpy(in.EffectiveTWall())
}

func (in *Input) StagnationTemperature() (float64, error) {
	h0, err := in.StagnationEnthalpy()
	if err != nil {
		return 0, err
	}
	return air.TemperatureFromEnthalpy(h0)
}

func (in *Input) Clone() *Input {
	if in == nil {
		return nil
	}
	out := *in
	return &out
}

func (in *Input) Summary() string {
	if in.Name != "" {
		return in.Name
	}
	return "unnamed case"
}
