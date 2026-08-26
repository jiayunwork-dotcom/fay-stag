package air

import "math"

const SpecificGasConstant = 287.05

const GammaFrozen = 1.4

func SoundSpeed(T float64) float64 {
	if T < 0 {
		return math.NaN()
	}
	return math.Sqrt(GammaFrozen * SpecificGasConstant * T)
}

func MachNumber(v, T float64) float64 {
	a := SoundSpeed(T)
	if math.IsNaN(a) {
		return math.NaN()
	}
	return v / a
}

func DensityFromIdealGas(p, T float64) float64 {
	if T <= 0 {
		return math.NaN()
	}
	return p / (SpecificGasConstant * T)
}

func StagnationPressureRatio(M float64) float64 {
	base := 1 + 0.5*(GammaFrozen-1)*M*M
	return math.Pow(base, GammaFrozen/(GammaFrozen-1))
}
