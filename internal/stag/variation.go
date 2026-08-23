package stag

import (
	"fmt"

	"fay-stag/internal/input"
)

// VariationPoint 是壁温变化序列中的一个采样：壁温、壁焓、焓差驱动比
// 与对应驻点热流。
type VariationPoint struct {
	TWall         float64
	WallEnthalpy  float64
	DriverRatio   float64
	StagFlux      float64
	LewisFactor   float64
	ColdWallFlux  float64
}

// WallTemperatureVariation 对给定的一组壁温（K）依次核算驻点热流，
// 返回按输入顺序的采样序列。
//
// 用途：核对"Tw 升高 → 壁焓上升 → 焓差 (h0-h_w) 下降 → 热流下降"。
// 序列中的任何采样若因壁焓不低于滞止焓而失败（无冷却驱动），函数
// 立即返回 error，不含半截结果。
func WallTemperatureVariation(in *input.Input, temps []float64) ([]VariationPoint, error) {
	out := make([]VariationPoint, 0, len(temps))
	for _, tw := range temps {
		mod := in.Clone()
		mod.TWall = tw
		res, err := Compute(mod)
		if err != nil {
			return nil, fmt.Errorf("壁温 %v K: %w", tw, err)
		}
		out = append(out, VariationPoint{
			TWall:        tw,
			WallEnthalpy: res.WallEnthalpy,
			DriverRatio:  res.DriverRatio,
			StagFlux:     res.StagFlux,
			LewisFactor:  res.LewisFactor,
			ColdWallFlux: res.ColdWallFlux,
		})
	}
	return out, nil
}

// WallTemperatureSweep 生成从 tLowK 到 tHighK 的 n 个等距壁温点并核算，
// 等价于 WallTemperatureVariation 加等距采样。
func WallTemperatureSweep(in *input.Input, tLowK, tHighK float64, n int) ([]VariationPoint, error) {
	if n <= 0 {
		return nil, fmt.Errorf("采样点数必须为正: %d", n)
	}
	if tHighK < tLowK {
		return nil, fmt.Errorf("壁温区间非法: [%v, %v]", tLowK, tHighK)
	}
	temps := make([]float64, 0, n)
	for i := 0; i < n; i++ {
		t := tLowK + (tHighK-tLowK)*float64(i)/float64(n-1)
		temps = append(temps, t)
	}
	return WallTemperatureVariation(in, temps)
}
