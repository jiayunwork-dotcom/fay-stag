package atmo

import (
	"fmt"
	"math"
)

const Gravity = 9.80665

const EarthRadiusM = 6371000.0

func Geopotential(geometricM float64) (float64, error) {
	if geometricM < 0 {
		return 0, fmt.Errorf("atmo: geometric altitude must be >= 0")
	}
	if geometricM > MaxAltitudeM {
		return 0, fmt.Errorf("atmo: geometric altitude %v exceeds %g m", geometricM, MaxAltitudeM)
	}
	return geometricM * EarthRadiusM / (EarthRadiusM + geometricM), nil
}

func GeometricFromGeopotential(H float64) (float64, error) {
	if H < 0 {
		return 0, fmt.Errorf("atmo: geopotential altitude must be >= 0")
	}
	if H >= EarthRadiusM {
		return 0, fmt.Errorf("atmo: geopotential %v reaches Earth radius", H)
	}
	return H * EarthRadiusM / (EarthRadiusM - H), nil
}

func HydrostaticDeltaP(hLo, hHi, rho0, scaleM float64) (float64, error) {
	col, err := ColumnMass(hLo, hHi, rho0, scaleM)
	if err != nil {
		return 0, err
	}
	return col * Gravity, nil
}

func PressureFromColumn(h, rho0, scaleM, p0 float64) (float64, error) {
	if p0 <= 0 {
		return 0, fmt.Errorf("atmo: surface pressure must be > 0")
	}
	if h < 0 {
		return 0, fmt.Errorf("atmo: altitude must be >= 0")
	}
	if h == 0 {
		return p0, nil
	}
	dp, err := HydrostaticDeltaP(0, h, rho0, scaleM)
	if err != nil {
		return 0, err
	}
	p := p0 - dp
	if p <= 0 {
		return 0, fmt.Errorf("atmo: hydrostatic pressure non-positive at %v m", h)
	}
	return p, nil
}

func IsothermalPressure(h, p0, scaleM float64) (float64, error) {
	if p0 <= 0 || scaleM <= 0 {
		return 0, fmt.Errorf("atmo: surface pressure and scale height must be > 0")
	}
	if h < 0 {
		return 0, fmt.Errorf("atmo: altitude must be >= 0")
	}
	if h > MaxAltitudeM {
		return 0, fmt.Errorf("atmo: altitude %v exceeds %g m", h, MaxAltitudeM)
	}
	return p0 * math.Exp(-h/scaleM), nil
}

func ScaleHeightFromTemperature(T, Rspec float64) (float64, error) {
	if T <= 0 || Rspec <= 0 {
		return 0, fmt.Errorf("atmo: temperature and gas constant must be > 0")
	}
	return Rspec * T / Gravity, nil
}

func DensityFromHydrostatic(p, T, Rspec float64) (float64, error) {
	if p <= 0 || T <= 0 || Rspec <= 0 {
		return 0, fmt.Errorf("atmo: p, T and R must be > 0")
	}
	return p / (Rspec * T), nil
}

func RoundTripGeometric(h float64) (float64, error) {
	H, err := Geopotential(h)
	if err != nil {
		return 0, err
	}
	back, err := GeometricFromGeopotential(H)
	if err != nil {
		return 0, err
	}
	return back, nil
}
