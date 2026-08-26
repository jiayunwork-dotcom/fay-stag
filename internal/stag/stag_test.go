package stag

import (
	"math"
	"strings"
	"testing"

	"fay-stag/internal/input"
)

func validCase() *input.Input {
	return (&input.Input{
		Name:     "test-case",
		Radius:   0.5,
		Density:  3.0e-6,
		Velocity: 7800.0,
		TInf:     220.0,
		TWall:    300.0,
		Lewis:    1.0,
	}).ApplyDefaults()
}

func TestRadiusDoublingReducesFlux(t *testing.T) {
	in := validCase()
	res1, err := Compute(in)
	if err != nil {
		t.Fatalf("Compute(base) error: %v", err)
	}
	mod := in.Clone()
	mod.Radius *= 2
	res2, err := Compute(mod)
	if err != nil {
		t.Fatalf("Compute(doubled radius) error: %v", err)
	}
	ratio := res2.StagFlux / res1.StagFlux
	want := 1.0 / math.Sqrt2
	if math.Abs(ratio-want) > 1e-3 {
		t.Errorf("radius doubled: q ratio = %v, want %v (1/sqrt(2))", ratio, want)
	}
}

func TestDensityDoublingRaisesFlux(t *testing.T) {
	in := validCase()
	res1, err := Compute(in)
	if err != nil {
		t.Fatalf("Compute(base) error: %v", err)
	}
	mod := in.Clone()
	mod.Density *= 2
	res2, err := Compute(mod)
	if err != nil {
		t.Fatalf("Compute(doubled density) error: %v", err)
	}
	ratio := res2.StagFlux / res1.StagFlux
	want := math.Sqrt2
	if math.Abs(ratio-want) > 1e-3 {
		t.Errorf("density doubled: q ratio = %v, want %v (sqrt(2))", ratio, want)
	}
}

func TestVelocityDoublingRaisesFlux(t *testing.T) {
	in := validCase()
	res1, err := Compute(in)
	if err != nil {
		t.Fatalf("Compute(base) error: %v", err)
	}
	mod := in.Clone()
	mod.Velocity *= 2
	res2, err := Compute(mod)
	if err != nil {
		t.Fatalf("Compute(doubled velocity) error: %v", err)
	}
	ratio := res2.StagFlux / res1.StagFlux
	if ratio < 7.0 || ratio > 9.0 {
		t.Errorf("velocity doubled: q ratio = %v, want inside [7, 9]", ratio)
	}
}

func TestWallRiseLowersFlux(t *testing.T) {
	in := validCase()
	pts, err := WallTemperatureVariation(in, []float64{300, 600, 1200, 2000, 3000})
	if err != nil {
		t.Fatalf("WallTemperatureVariation error: %v", err)
	}
	if len(pts) != 5 {
		t.Fatalf("variation points = %d, want 5", len(pts))
	}
	for i := 1; i < len(pts); i++ {
		if pts[i].StagFlux >= pts[i-1].StagFlux {
			t.Errorf("q must decrease as Tw rises: q(Tw=%v)=%v not below q(Tw=%v)=%v",
				pts[i].TWall, pts[i].StagFlux, pts[i-1].TWall, pts[i-1].StagFlux)
		}
		if pts[i].DriverRatio >= pts[i-1].DriverRatio {
			t.Errorf("driver ratio must decrease as Tw rises: %v not below %v",
				pts[i].DriverRatio, pts[i-1].DriverRatio)
		}
	}
}

func TestKineticFluxRadiusInvariance(t *testing.T) {
	in := validCase()
	res1, err := Compute(in)
	if err != nil {
		t.Fatalf("Compute(base) error: %v", err)
	}
	mod := in.Clone()
	mod.Radius *= 2
	res2, err := Compute(mod)
	if err != nil {
		t.Fatalf("Compute(doubled radius) error: %v", err)
	}
	if res1.KineticFlux != res2.KineticFlux {
		t.Errorf("kinetic flux must be radius invariant: %v vs %v", res1.KineticFlux, res2.KineticFlux)
	}
	if res1.StagFlux == res2.StagFlux {
		t.Errorf("stagnation flux must depend on radius, got equal %v", res1.StagFlux)
	}
	ratio := res2.StagFlux / res1.StagFlux
	want := 1.0 / math.Sqrt2
	if math.Abs(ratio-want) > 1e-3 {
		t.Errorf("radius cross-rule broken: ratio = %v, want %v", ratio, want)
	}
}

func TestLewisUnityFactor(t *testing.T) {
	for _, diss := range []float64{0, 0.1, 0.4, 0.5} {
		if f := LewisFactor(1.0, diss); f != 1.0 {
			t.Errorf("LewisFactor(1.0, %v) = %v, want 1.0", diss, f)
		}
	}
}

func TestLewisFactorGreaterThanUnity(t *testing.T) {
	f := LewisFactor(1.4, 0.4)
	if f <= 1.0 {
		t.Errorf("LewisFactor(1.4, 0.4) = %v, want > 1", f)
	}
}

func TestSolveVelocityConverges(t *testing.T) {
	in := validCase()
	target := 2.1e5
	fluxV := func(v float64) (float64, error) {
		mod := in.Clone()
		mod.Velocity = v
		res, err := Compute(mod)
		if err != nil {
			return 0, err
		}
		return res.StagFlux, nil
	}
	v, err := SolveVelocityForFlux(target, fluxV)
	if err != nil {
		t.Fatalf("SolveVelocityForFlux(%v) error: %v", target, err)
	}
	if v < MinSolveVelocity || v > MaxSolveVelocity {
		t.Errorf("solved velocity = %v, want inside [%v, %v]", v, MinSolveVelocity, MaxSolveVelocity)
	}
	q, err := fluxV(v)
	if err != nil {
		t.Fatalf("fluxV(%v) error: %v", v, err)
	}
	rel := math.Abs(q-target) / target
	if rel > SolveTolerance*10 {
		t.Errorf("back-computed flux = %v, target %v, relative error %v, want <= %v", q, target, rel, SolveTolerance*10)
	}
}

func TestSolveRadiusMonotonic(t *testing.T) {
	in := validCase()
	target := 1.5e5
	fluxR := func(r float64) (float64, error) {
		mod := in.Clone()
		mod.Radius = r
		res, err := Compute(mod)
		if err != nil {
			return 0, err
		}
		return res.StagFlux, nil
	}
	r, err := SolveRadiusForFlux(target, fluxR)
	if err != nil {
		t.Fatalf("SolveRadiusForFlux(%v) error: %v", target, err)
	}
	if r <= 0 {
		t.Errorf("solved radius = %v, want positive", r)
	}
	q, err := fluxR(r)
	if err != nil {
		t.Fatalf("fluxR(%v) error: %v", r, err)
	}
	rel := math.Abs(q-target) / target
	if rel > SolveTolerance*10 {
		t.Errorf("back-computed flux = %v, target %v, relative error %v", q, target, rel)
	}
}

func TestScalingChecksPass(t *testing.T) {
	in := validCase()
	checks, err := ScalingChecks(in)
	if err != nil {
		t.Fatalf("ScalingChecks error: %v", err)
	}
	if len(checks) != 3 {
		t.Fatalf("checks = %d, want 3", len(checks))
	}
	for _, c := range checks {
		if !c.Pass {
			t.Errorf("check %q ratio=%v not inside [%v, %v]", c.Name, c.Ratio, c.MinPass, c.MaxPass)
		}
	}
	if !AllPass(checks) {
		t.Error("AllPass(checks) = false, want true")
	}
}

func TestComputeRejectsInvalid(t *testing.T) {
	in := validCase()
	in.Radius = 0
	_, err := Compute(in)
	if err == nil {
		t.Fatal("Compute(zero radius) = nil error, want error")
	}
	if !strings.Contains(err.Error(), "半径") {
		t.Errorf("Compute error = %q, want mention of radius", err.Error())
	}
}

func TestScalingCheckDetail(t *testing.T) {
	in := validCase()
	c, err := RadiusScalingCheck(in)
	if err != nil {
		t.Fatalf("RadiusScalingCheck error: %v", err)
	}
	if !strings.Contains(c.Detail, "R") {
		t.Errorf("detail = %q, want mention of R", c.Detail)
	}
}

func TestRadiusDoublingSplitsConvectiveAndRadiative(t *testing.T) {
	in := (&input.Input{
		Name:     "superorbital",
		Radius:   0.3,
		Density:  2.0e-4,
		Velocity: 14000.0,
		TInf:     220.0,
		TWall:    300.0,
		Lewis:    1.0,
	}).ApplyDefaults()
	conv, err := RadiusScalingConvective(in)
	if err != nil {
		t.Fatalf("convective scale: %v", err)
	}
	rad, err := RadiusScalingRadiative(in)
	if err != nil {
		t.Fatalf("radiative scale: %v", err)
	}
	wantConv := 1 / math.Sqrt(2)
	wantRad := math.Pow(2, RadiativeRadiusExp)
	if math.Abs(conv-wantConv) > 1e-3 {
		t.Errorf("convective R×2 ratio %v, want %v", conv, wantConv)
	}
	if math.Abs(rad-wantRad)/wantRad > 1e-9 {
		t.Errorf("radiative R×2 ratio %v, want %v", rad, wantRad)
	}
	base, err := ComputeCombined(in)
	if err != nil {
		t.Fatalf("base combined: %v", err)
	}
	mod := in.Clone()
	mod.Radius *= 2
	dbl, err := ComputeCombined(mod)
	if err != nil {
		t.Fatalf("doubled combined: %v", err)
	}
	totRatio := dbl.Total / base.Total
	if math.Abs(totRatio-wantConv) < 1e-3 {
		t.Errorf("total flux tracked convective 1/√2; radiative share must pull the ratio")
	}
	if totRatio <= 0 {
		t.Errorf("non-positive total ratio")
	}
}
