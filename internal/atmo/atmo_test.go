package atmo

import (
	"math"
	"testing"
)

func TestExponentialDensityDecreases(t *testing.T) {
	low, err := Exponential(20000)
	if err != nil {
		t.Fatalf("20 km: %v", err)
	}
	high, err := Exponential(80000)
	if err != nil {
		t.Fatalf("80 km: %v", err)
	}
	sea, err := Exponential(0)
	if err != nil {
		t.Fatalf("0: %v", err)
	}
	if math.Abs(sea-SeaLevelDensity) > 1e-12 {
		t.Errorf("sea density %v, want %v", sea, SeaLevelDensity)
	}
	if !(high < low && low < sea) {
		t.Errorf("density not decreasing: sea=%v 20km=%v 80km=%v", sea, low, high)
	}
}

func TestAltitudeOfRoundTrip(t *testing.T) {
	h := 50000.0
	rho, err := Exponential(h)
	if err != nil {
		t.Fatalf("Density: %v", err)
	}
	back, err := AltitudeOf(rho, SeaLevelDensity, ScaleHeightM)
	if err != nil {
		t.Fatalf("AltitudeOf: %v", err)
	}
	if math.Abs(back-h) > 1e-6 {
		t.Errorf("round-trip altitude %v, want %v", back, h)
	}
}

func TestColumnMassMatchesIntegral(t *testing.T) {
	got, err := ColumnMass(0, 20000, SeaLevelDensity, ScaleHeightM)
	if err != nil {
		t.Fatalf("ColumnMass: %v", err)
	}
	n := 200
	sum := 0.0
	dh := 20000.0 / float64(n)
	for i := 0; i < n; i++ {
		h := (float64(i) + 0.5) * dh
		rho, _ := Exponential(h)
		sum += rho * dh
	}
	if math.Abs(got-sum)/got > 0.01 {
		t.Errorf("column %v vs numeric %v", got, sum)
	}
}

func TestRejectsBadAltitude(t *testing.T) {
	if _, err := Exponential(-1); err == nil {
		t.Fatal("negative altitude: expected error")
	}
	if _, err := Exponential(200000); err == nil {
		t.Fatal("too high: expected error")
	}
}

func TestTwoLayerContinuousTropopause(t *testing.T) {
	L := EarthLayered()
	rho, err := L.ContinuousAtTropopause()
	if err != nil {
		t.Fatalf("tropopause: %v", err)
	}
	below, err := Density(L.TropoM, L.Rho0, L.LowerH)
	if err != nil {
		t.Fatalf("below: %v", err)
	}
	above, err := L.DensityAt(L.TropoM)
	if err != nil {
		t.Fatalf("above: %v", err)
	}
	if rho != below || rho != above {
		t.Errorf("tropopause jump rho=%v below=%v above=%v", rho, below, above)
	}
	h := 40000.0
	got, err := L.DensityAt(h)
	if err != nil {
		t.Fatalf("40 km: %v", err)
	}
	single, err := Exponential(h)
	if err != nil {
		t.Fatalf("single: %v", err)
	}
	if got <= 0 || single <= 0 {
		t.Fatalf("non-positive density")
	}
	back, err := L.AltitudeOf(got)
	if err != nil {
		t.Fatalf("AltitudeOf: %v", err)
	}
	if math.Abs(back-h) > 1e-6 {
		t.Errorf("layered altitude round-trip %v, want %v", back, h)
	}
}

func TestHydrostaticPressureMatchesIsothermal(t *testing.T) {
	p0 := SeaLevelDensity * Gravity * ScaleHeightM
	h := 8000.0
	iso, err := IsothermalPressure(h, p0, ScaleHeightM)
	if err != nil {
		t.Fatalf("isothermal: %v", err)
	}
	col, err := HydrostaticDeltaP(0, h, SeaLevelDensity, ScaleHeightM)
	if err != nil {
		t.Fatalf("column: %v", err)
	}
	fromCol := p0 - col
	if fromCol <= 0 {
		t.Fatalf("column pressure non-positive")
	}
	if math.Abs(iso-fromCol)/iso > 0.02 {
		t.Errorf("isothermal p=%v vs hydrostatic p0-col=%v", iso, fromCol)
	}
	back, err := RoundTripGeometric(h)
	if err != nil {
		t.Fatalf("geopotential: %v", err)
	}
	if math.Abs(back-h)/h > 1e-9 {
		t.Errorf("geometric round-trip %v, want %v", back, h)
	}
}
