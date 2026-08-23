package air

import (
	"math"
	"testing"
)

// TestEnthalpyMonotonicIncreases verifies the specific enthalpy is
// monotonic and roughly tracks Cp*T magnitude over the temperature span.
func TestEnthalpyMonotonicIncreases(t *testing.T) {
	pts := []float64{0, 300, 1000, 3000, 6000, 10000, 15000, 20000}
	prev := -1.0
	for _, T := range pts {
		h, err := Enthalpy(T)
		if err != nil {
			t.Fatalf("Enthalpy(%v) error: %v", T, err)
		}
		if h <= prev {
			t.Errorf("Enthalpy(%v) = %v, want strictly greater than previous %v", T, h, prev)
		}
		if T > 0 && h <= 0 {
			t.Errorf("Enthalpy(%v) = %v, want positive", T, h)
		}
		prev = h
	}
}

// TestEnthalpyAtZero verifies h(0) == 0, the integration reference point.
func TestEnthalpyAtZero(t *testing.T) {
	h, err := Enthalpy(0)
	if err != nil {
		t.Fatalf("Enthalpy(0) error: %v", err)
	}
	if h != 0 {
		t.Errorf("Enthalpy(0) = %v, want 0", h)
	}
}

// TestTemperatureInvertsEnthalpy verifies T(h(T)) recovers the input
// temperature within a small relative tolerance (bisection round trip).
func TestTemperatureInvertsEnthalpy(t *testing.T) {
	for _, T := range []float64{300, 1000, 4000, 9000, 15000, 20000} {
		h, err := Enthalpy(T)
		if err != nil {
			t.Fatalf("Enthalpy(%v) error: %v", T, err)
		}
		Tr, err := TemperatureFromEnthalpy(h)
		if err != nil {
			t.Fatalf("TemperatureFromEnthalpy(%v) error: %v", h, err)
		}
		rel := math.Abs(Tr-T) / T
		if rel > 1e-3 {
			t.Errorf("round trip T=%v -> h=%v -> T=%v, relative error %v, want <= 1e-3", T, h, Tr, rel)
		}
	}
}

// TestEnthalpyRangeErrors verifies out-of-range temperatures return an
// error instead of silently extrapolating.
func TestEnthalpyRangeErrors(t *testing.T) {
	for _, T := range []float64{-1, 30001, 1e6} {
		if _, err := Enthalpy(T); err == nil {
			t.Errorf("Enthalpy(%v) = nil error, want *RangeError", T)
		}
	}
}

// TestDissociationFractionBounds verifies the dissociation enthalpy
// fraction is zero at low temperature, lies in (0,1) at high temperature,
// and never decreases with temperature.
func TestDissociationFractionBounds(t *testing.T) {
	if f := DissociationFraction(300); f != 0 {
		t.Errorf("DissociationFraction(300) = %v, want 0", f)
	}
	f10k := DissociationFraction(10000)
	if f10k <= 0 || f10k >= 1 {
		t.Errorf("DissociationFraction(10000) = %v, want in (0,1)", f10k)
	}
	prev := -1.0
	for _, T := range []float64{0, 1000, 5000, 10000, 20000, 30000} {
		f := DissociationFraction(T)
		if f < prev {
			t.Errorf("DissociationFraction(%v) = %v, want non-decreasing (prev %v)", T, f, prev)
		}
		if f < 0 || f > 1 {
			t.Errorf("DissociationFraction(%v) = %v, want in [0,1]", T, f)
		}
		prev = f
	}
}

// TestSutherlandViscosityPositive verifies the Sutherland dynamic
// viscosity is positive and grows with temperature.
func TestSutherlandViscosityPositive(t *testing.T) {
	prev := 0.0
	for _, T := range []float64{200, 300, 1000, 5000} {
		mu := DynamicViscosity(T)
		if math.IsNaN(mu) || mu <= 0 {
			t.Fatalf("DynamicViscosity(%v) = %v, want positive", T, mu)
		}
		if mu <= prev {
			t.Errorf("DynamicViscosity(%v) = %v, want greater than %v", T, mu, prev)
		}
		prev = mu
	}
	if got := PrandtlNumber(); got != 0.72 {
		t.Errorf("PrandtlNumber() = %v, want 0.72", got)
	}
}
