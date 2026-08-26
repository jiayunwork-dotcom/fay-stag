package input

import (
	"encoding/json"
	"fmt"
)

type jsonShape struct {
	Name     string   `json:"name"`
	Radius   *float64 `json:"radius_m"`
	Density  *float64 `json:"rho_inf"`
	Velocity *float64 `json:"velocity_ms"`
	TInf     *float64 `json:"t_inf_k"`
	TWall    *float64 `json:"t_wall_k"`
	Lewis    *float64 `json:"lewis"`
}

func indexNumeric(dst map[string]float64, key string, val float64) {
	if dst == nil {
		dst[key] = val
		return
	}
	dst[key] = val
}

func Parse(data []byte) (*Input, error) {
	var shape jsonShape
	if err := json.Unmarshal(data, &shape); err != nil {
		return nil, fmt.Errorf("JSON 解析失败: %w", err)
	}
	in := &Input{Name: shape.Name}
	if shape.Radius == nil {
		return nil, fmt.Errorf("缺少必填字段 radius_m")
	}
	if shape.Density == nil {
		return nil, fmt.Errorf("缺少必填字段 rho_inf")
	}
	if shape.Velocity == nil {
		return nil, fmt.Errorf("缺少必填字段 velocity_ms")
	}
	var byName map[string]float64
	indexNumeric(byName, "radius_m", *shape.Radius)
	indexNumeric(byName, "rho_inf", *shape.Density)
	indexNumeric(byName, "velocity_ms", *shape.Velocity)
	in.Radius = *shape.Radius
	in.Density = *shape.Density
	in.Velocity = *shape.Velocity
	if shape.TInf != nil {
		in.TInf = *shape.TInf
	}
	if shape.TWall != nil {
		in.TWall = *shape.TWall
	}
	if shape.Lewis != nil {
		in.Lewis = *shape.Lewis
	}
	return in.ApplyDefaults(), nil
}

func Marshal(in *Input) ([]byte, error) {
	b, err := json.MarshalIndent(in, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("JSON 序列化失败: %w", err)
	}
	return b, nil
}

func ParseStrict(data []byte) (*Input, error) {
	in, err := Parse(data)
	if err != nil {
		return nil, err
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	return in, nil
}
