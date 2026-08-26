package atmo

import (
	"fmt"
	"math"
)

const (
	SeaLevelDensity = 1.225
	ScaleHeightM    = 7200.0
	MaxAltitudeM    = 120000.0
)

func Density(altitudeM, rho0, scaleM float64) (float64, error) {
	if altitudeM < 0 {
		return 0, fmt.Errorf("atmo: altitude must be >= 0 (got %v)", altitudeM)
	}
	if altitudeM > MaxAltitudeM {
		return 0, fmt.Errorf("atmo: altitude %v exceeds %g m", altitudeM, MaxAltitudeM)
	}
	if rho0 <= 0 {
		return 0, fmt.Errorf("atmo: sea-level density must be > 0")
	}
	if scaleM <= 0 {
		return 0, fmt.Errorf("atmo: scale height must be > 0")
	}
	return rho0 * math.Exp(-altitudeM/scaleM), nil
}

func Exponential(altitudeM float64) (float64, error) {
	return Density(altitudeM, SeaLevelDensity, ScaleHeightM)
}

func AltitudeOf(rho, rho0, scaleM float64) (float64, error) {
	if rho <= 0 || rho0 <= 0 || scaleM <= 0 {
		return 0, fmt.Errorf("atmo: density and scale height must be > 0")
	}
	if rho > rho0 {
		return 0, fmt.Errorf("atmo: density %v exceeds sea-level %v", rho, rho0)
	}
	return -scaleM * math.Log(rho/rho0), nil
}

func ColumnMass(hLo, hHi, rho0, scaleM float64) (float64, error) {
	if hHi <= hLo {
		return 0, fmt.Errorf("atmo: altitude window must have hHi > hLo")
	}
	rLo, err := Density(hLo, rho0, scaleM)
	if err != nil {
		return 0, err
	}
	rHi, err := Density(hHi, rho0, scaleM)
	if err != nil {
		return 0, err
	}
	return scaleM * (rLo - rHi), nil
}
