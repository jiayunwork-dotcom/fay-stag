package air

import "math"

const (
	SutherlandMuRef   = 1.7894e-5
	SutherlandTRef    = 273.15
	SutherlandS       = 110.4
	SutherlandPrandtl = 0.72
)

func DynamicViscosity(T float64) float64 {
	if T <= 0 {
		return math.NaN()
	}
	ratio := T / SutherlandTRef
	return SutherlandMuRef * math.Pow(ratio, 1.5) * (SutherlandTRef + SutherlandS) / (T + SutherlandS)
}

func PrandtlNumber() float64 {
	return SutherlandPrandtl
}

func KinematicViscosity(mu, rho float64) float64 {
	if rho <= 0 {
		return math.NaN()
	}
	return mu / rho
}
