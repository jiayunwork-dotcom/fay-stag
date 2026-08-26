package stag

import (
	"math"

	"fay-stag/internal/air"
)

func LewisFactor(le, dissFrac float64) float64 {
	return 1 + (math.Pow(le, LewisExponent)-1)*dissFrac
}

func LewisFactorAtTemperature(le, tempK float64) float64 {
	return LewisFactor(le, air.DissociationFraction(tempK))
}

func LewisDelta(le, dissFrac float64) float64 {
	return (math.Pow(le, LewisExponent) - 1) * dissFrac
}

func IsUnityLewis(le float64) bool {
	return le == 1.0
}
