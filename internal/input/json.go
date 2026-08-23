package input

import (
	"encoding/json"
	"fmt"
)

// jsonShape 是 JSON 解码的中间形态，用于识别"字段缺失"与"显式写 0"
// 的区别：缺失的指针为 nil。这里仅用于给出更友好的缺失字段报错。
type jsonShape struct {
	Name     string   `json:"name"`
	Radius   *float64 `json:"radius_m"`
	Density  *float64 `json:"rho_inf"`
	Velocity *float64 `json:"velocity_ms"`
	TInf     *float64 `json:"t_inf_k"`
	TWall    *float64 `json:"t_wall_k"`
	Lewis    *float64 `json:"lewis"`
}

// Parse 把 JSON 字节流解析为算例，缺失的必填物理量直接报错。
// 温度与 Lewis 数允许缺失（随后 ApplyDefaults 回填）。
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

// Marshal 把算例序列化为 JSON，供写回或调试使用。
func Marshal(in *Input) ([]byte, error) {
	b, err := json.MarshalIndent(in, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("JSON 序列化失败: %w", err)
	}
	return b, nil
}

// ParseStrict 解析 JSON 并立即 Validate，任何非法输入都会返回 error。
// 它是加载管线的快捷入口：Parse → ApplyDefaults → Validate。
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
