package atmo

import (
	"fmt"
	"math"
)

const (
	TropopauseM      = 11000.0
	LowerScaleHeight = 8500.0
	UpperScaleHeight = 6400.0
)

type Layered struct {
	Rho0   float64
	TropoM float64
	LowerH float64
	UpperH float64
}

func EarthLayered() Layered {
	return Layered{
		Rho0:   SeaLevelDensity,
		TropoM: TropopauseM,
		LowerH: LowerScaleHeight,
		UpperH: UpperScaleHeight,
	}
}

func (L Layered) Validate() error {
	if L.Rho0 <= 0 {
		return fmt.Errorf("atmo: layered sea-level density must be > 0")
	}
	if L.TropoM <= 0 || L.TropoM >= MaxAltitudeM {
		return fmt.Errorf("atmo: tropopause %v out of (0, %g)", L.TropoM, MaxAltitudeM)
	}
	if L.LowerH <= 0 || L.UpperH <= 0 {
		return fmt.Errorf("atmo: both scale heights must be > 0")
	}
	return nil
}

func (L Layered) TropopauseDensity() (float64, error) {
	if err := L.Validate(); err != nil {
		return 0, err
	}
	return Density(L.TropoM, L.Rho0, L.LowerH)
}

func (L Layered) DensityAt(h float64) (float64, error) {
	if err := L.Validate(); err != nil {
		return 0, err
	}
	if h < 0 {
		return 0, fmt.Errorf("atmo: altitude must be >= 0 (got %v)", h)
	}
	if h > MaxAltitudeM {
		return 0, fmt.Errorf("atmo: altitude %v exceeds %g m", h, MaxAltitudeM)
	}
	if h <= L.TropoM {
		return Density(h, L.Rho0, L.LowerH)
	}
	rhoTrop, err := L.TropopauseDensity()
	if err != nil {
		return 0, err
	}
	return rhoTrop * math.Exp(-(h-L.TropoM)/L.UpperH), nil
}

func (L Layered) AltitudeOf(rho float64) (float64, error) {
	if err := L.Validate(); err != nil {
		return 0, err
	}
	if rho <= 0 {
		return 0, fmt.Errorf("atmo: density must be > 0")
	}
	if rho > L.Rho0 {
		return 0, fmt.Errorf("atmo: density %v exceeds sea-level %v", rho, L.Rho0)
	}
	rhoTrop, err := L.TropopauseDensity()
	if err != nil {
		return 0, err
	}
	if rho >= rhoTrop {
		return AltitudeOf(rho, L.Rho0, L.LowerH)
	}
	return L.TropoM + L.UpperH*math.Log(rhoTrop/rho), nil
}

func (L Layered) ColumnMass(hLo, hHi float64) (float64, error) {
	if hHi <= hLo {
		return 0, fmt.Errorf("atmo: altitude window must have hHi > hLo")
	}
	if hLo < 0 || hHi > MaxAltitudeM {
		return 0, fmt.Errorf("atmo: column window [%v, %v] outside [0, %g]", hLo, hHi, MaxAltitudeM)
	}
	if hHi <= L.TropoM {
		return ColumnMass(hLo, hHi, L.Rho0, L.LowerH)
	}
	if hLo >= L.TropoM {
		rLo, err := L.DensityAt(hLo)
		if err != nil {
			return 0, err
		}
		rHi, err := L.DensityAt(hHi)
		if err != nil {
			return 0, err
		}
		return L.UpperH * (rLo - rHi), nil
	}
	lower, err := ColumnMass(hLo, L.TropoM, L.Rho0, L.LowerH)
	if err != nil {
		return 0, err
	}
	rTrop, err := L.TropopauseDensity()
	if err != nil {
		return 0, err
	}
	rHi, err := L.DensityAt(hHi)
	if err != nil {
		return 0, err
	}
	return lower + L.UpperH*(rTrop-rHi), nil
}

func (L Layered) ContinuousAtTropopause() (float64, error) {
	below, err := Density(L.TropoM, L.Rho0, L.LowerH)
	if err != nil {
		return 0, err
	}
	above, err := L.DensityAt(L.TropoM)
	if err != nil {
		return 0, err
	}
	if below != above {
		return 0, fmt.Errorf("atmo: tropopause density jump %v vs %v", below, above)
	}
	return below, nil
}
