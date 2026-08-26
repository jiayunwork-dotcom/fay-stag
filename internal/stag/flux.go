package stag

import "math"

func ColdWallFlux(rho, radius, velocity float64) float64 {
	return ColdWallCoefficient * math.Sqrt(rho/radius) * velocity * velocity * velocity
}

func KineticFlux(rho, velocity float64) float64 {
	return 0.5 * rho * velocity * velocity * velocity
}

type Conditions struct {
	Enthalpy0    float64
	WallEnthalpy float64
	DriverRatio  float64
	DissFrac     float64
	Lewis        float64
}

func StagnationFlux(cw float64, cond Conditions) float64 {
	return cw * cond.DriverRatio * LewisFactor(cond.Lewis, cond.DissFrac)
}
