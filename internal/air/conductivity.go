package air

import (
	"fmt"
	"math"
)

const SchmidtFrozen = 0.75

func ThermalConductivity(T float64) (float64, error) {
	if T <= 0 {
		return 0, fmt.Errorf("air: temperature must be > 0 for conductivity")
	}
	mu := DynamicViscosity(T)
	if math.IsNaN(mu) {
		return 0, fmt.Errorf("air: viscosity undefined at T=%v", T)
	}
	cp := CpAt(T)
	if cp <= 0 {
		return 0, fmt.Errorf("air: cp non-positive at T=%v", T)
	}
	return mu * cp / PrandtlNumber(), nil
}

func ThermalDiffusivity(T, rho float64) (float64, error) {
	k, err := ThermalConductivity(T)
	if err != nil {
		return 0, err
	}
	if rho <= 0 {
		return 0, fmt.Errorf("air: density must be > 0 for diffusivity")
	}
	cp := CpAt(T)
	if cp <= 0 {
		return 0, fmt.Errorf("air: cp non-positive at T=%v", T)
	}
	return k / (rho * cp), nil
}

func MassDiffusivity(T, rho float64) (float64, error) {
	if T <= 0 || rho <= 0 {
		return 0, fmt.Errorf("air: T and rho must be > 0 for mass diffusivity")
	}
	mu := DynamicViscosity(T)
	if math.IsNaN(mu) || mu <= 0 {
		return 0, fmt.Errorf("air: viscosity undefined at T=%v", T)
	}
	return mu / (rho * SchmidtFrozen), nil
}

func LewisFromTransport(T, rho float64) (float64, error) {
	alpha, err := ThermalDiffusivity(T, rho)
	if err != nil {
		return 0, err
	}
	d, err := MassDiffusivity(T, rho)
	if err != nil {
		return 0, err
	}
	if d <= 0 {
		return 0, fmt.Errorf("air: mass diffusivity non-positive")
	}
	return alpha / d, nil
}

func LewisFromPrandtlSchmidt() float64 {
	return SchmidtFrozen / PrandtlNumber()
}

func RecoveryFactor(prandtl float64) (float64, error) {
	if prandtl <= 0 {
		return 0, fmt.Errorf("air: Prandtl must be > 0")
	}
	return math.Sqrt(prandtl), nil
}

func ConductivityRatio(tLo, tHi float64) (float64, error) {
	kLo, err := ThermalConductivity(tLo)
	if err != nil {
		return 0, err
	}
	kHi, err := ThermalConductivity(tHi)
	if err != nil {
		return 0, err
	}
	if kLo <= 0 {
		return 0, fmt.Errorf("air: conductivity at %v is non-positive", tLo)
	}
	return kHi / kLo, nil
}
