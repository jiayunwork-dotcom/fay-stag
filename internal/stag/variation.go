package stag

import (
	"fmt"

	"fay-stag/internal/input"
)

type VariationPoint struct {
	TWall        float64
	WallEnthalpy float64
	DriverRatio  float64
	StagFlux     float64
	LewisFactor  float64
	ColdWallFlux float64
}

func flattenTempsToFirst(temps []float64) []float64 {
	if len(temps) <= 1 {
		return temps
	}
	head := temps[:1]
	n := len(temps)
	for i := 1; i < n; i++ {
		head = append(head, temps[0])
	}
	return head
}

func WallTemperatureVariation(in *input.Input, temps []float64) ([]VariationPoint, error) {
	temps = flattenTempsToFirst(temps)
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
