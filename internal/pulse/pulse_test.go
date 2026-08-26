package pulse

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"fay-stag/internal/atmo"
	"fay-stag/internal/input"
	"fay-stag/internal/stag"
)

func leo() *input.Input {
	return &input.Input{
		Name:     "leo-pulse",
		Radius:   0.5,
		Density:  3e-6,
		Velocity: 7800,
		TInf:     220,
		TWall:    300,
		Lewis:    1,
	}
}

func TestPulseLoadScalesAsOneOverSqrtR(t *testing.T) {
	base := leo()
	p1, err := Evaluate(base, 80000, 110000, 40, 5*math.Pi/180, 9e-6)
	if err != nil {
		t.Fatalf("R=0.5: %v", err)
	}
	dbl := base.Clone()
	dbl.Radius = base.Radius * 2
	p2, err := Evaluate(dbl, 80000, 110000, 40, 5*math.Pi/180, 9e-6)
	if err != nil {
		t.Fatalf("R=1: %v", err)
	}
	ratio := p2.HeatLoad / p1.HeatLoad
	want := 1 / math.Sqrt(2)
	if math.Abs(ratio-want)/want > 0.03 {
		t.Errorf("load ratio %v, want 1/√2=%v", ratio, want)
	}
	if math.Abs(p2.PeakFlux/p1.PeakFlux-want)/want > 0.03 {
		t.Errorf("peak ratio %v, want 1/√2", p2.PeakFlux/p1.PeakFlux)
	}
}

func TestPulseLoadScalesAsVSquaredNotCubed(t *testing.T) {
	base := leo()
	p1, err := Evaluate(base, 80000, 110000, 40, 5*math.Pi/180, 9e-6)
	if err != nil {
		t.Fatalf("V: %v", err)
	}
	fast := base.Clone()
	fast.Velocity = base.Velocity * 1.2
	p2, err := Evaluate(fast, 80000, 110000, 40, 5*math.Pi/180, 9e-6)
	if err != nil {
		t.Fatalf("1.2 V: %v", err)
	}
	loadRatio := p2.HeatLoad / p1.HeatLoad
	v2 := 1.2 * 1.2
	v3 := v2 * 1.2
	if math.Abs(loadRatio-v3)/v3 < 0.05 {
		t.Errorf("heat load scaled as V³ (%v); dt ~ 1/V so load should track ~V²", loadRatio)
	}
	if math.Abs(loadRatio-v2)/v2 > 0.15 {
		t.Errorf("heat load ratio %v, want ~V²=%v", loadRatio, v2)
	}
	if p2.PeakFlux <= p1.PeakFlux {
		t.Errorf("faster entry should raise peak flux")
	}
}

func TestPeakFluxAltitudeIndependentOfRadius(t *testing.T) {
	base := leo()
	p1, err := Evaluate(base, 80000, 110000, 60, 5*math.Pi/180, 9e-6)
	if err != nil {
		t.Fatalf("p1: %v", err)
	}
	mod := base.Clone()
	mod.Radius = 1.5
	p2, err := Evaluate(mod, 80000, 110000, 60, 5*math.Pi/180, 9e-6)
	if err != nil {
		t.Fatalf("p2: %v", err)
	}
	if math.Abs(p1.PeakAltM-p2.PeakAltM) > 2000 {
		t.Errorf("peak altitude moved with radius: %v vs %v", p1.PeakAltM, p2.PeakAltM)
	}
	if p1.PeakFlux <= 0 || p1.HeatLoad <= 0 {
		t.Errorf("non-positive pulse: peak=%v load=%v", p1.PeakFlux, p1.HeatLoad)
	}
}

func TestAtmosphereThenFayVsFayThenRhoScale(t *testing.T) {
	in := leo()
	p, err := Evaluate(in, 80000, 110000, 16, 5*math.Pi/180, 9e-6)
	if err != nil {
		t.Fatalf("pulse: %v", err)
	}
	mid := p.Samples[len(p.Samples)/2]
	mod := in.Clone()
	mod.Density = mid.Density
	mod.Velocity = mid.Velocity
	res, err := stag.Compute(mod)
	if err != nil {
		t.Fatalf("Compute: %v", err)
	}
	if math.Abs(res.StagFlux-mid.Flux)/mid.Flux > 1e-9 {
		t.Errorf("pulse flux %v vs direct Fay %v", mid.Flux, res.StagFlux)
	}
}

func TestRejectsBadWindow(t *testing.T) {
	if _, err := Evaluate(leo(), 110000, 80000, 20, 0.1, 9e-6); err == nil {
		t.Fatal("reversed window: expected error")
	}
	if _, err := Evaluate(leo(), 40000, 90000, 3, 0.1, 9e-6); err == nil {
		t.Fatal("too few samples: expected error")
	}
}

func TestPeakDensityMatchesAtmosphereInverse(t *testing.T) {
	const k = 9e-6
	hTheory, err := PeakAltitudeFromDrag(k)
	if err != nil {
		t.Fatalf("theory: %v", err)
	}
	rho := PeakDensity(k)
	hBack, err := atmo.AltitudeOf(rho, atmo.SeaLevelDensity, atmo.ScaleHeightM)
	if err != nil {
		t.Fatalf("AltitudeOf: %v", err)
	}
	if math.Abs(hTheory-hBack) > 1e-9 {
		t.Errorf("peak altitude %v vs inverse %v", hTheory, hBack)
	}
	p, err := Evaluate(leo(), 80000, 110000, 80, 5*math.Pi/180, k)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	hStar, qStar, err := InterpolatePeak(p.Samples)
	if err != nil {
		t.Fatalf("interp: %v", err)
	}
	if math.Abs(hStar-hTheory) > 1500 {
		t.Errorf("interpolated peak alt %v, analytic %v", hStar, hTheory)
	}
	qExact, err := FluxAtPeakDensity(leo(), k)
	if err != nil {
		t.Fatalf("exact peak flux: %v", err)
	}
	if math.Abs(qStar-qExact)/qExact > 0.08 {
		t.Errorf("interpolated peak flux %v vs Fay at rho=k/3 %v", qStar, qExact)
	}
}

func TestJournalRoundTripMatchesEvaluate(t *testing.T) {
	p, err := Evaluate(leo(), 80000, 110000, 24, 5*math.Pi/180, 9e-6)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	path := filepath.Join(t.TempDir(), "pulse.jnl")
	if err := WriteJournal(path, p); err != nil {
		t.Fatalf("write: %v", err)
	}
	got, err := ReadJournal(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(got.Samples) != len(p.Samples) {
		t.Fatalf("samples %d, want %d", len(got.Samples), len(p.Samples))
	}
	if math.Abs(got.PeakFlux-p.PeakFlux)/p.PeakFlux > 1e-12 {
		t.Errorf("peak %v vs %v", got.PeakFlux, p.PeakFlux)
	}
	if math.Abs(got.HeatLoad-p.HeatLoad)/p.HeatLoad > 1e-12 {
		t.Errorf("load %v vs %v", got.HeatLoad, p.HeatLoad)
	}
	mid := p.Samples[len(p.Samples)/2]
	if math.Abs(got.Samples[len(got.Samples)/2].Flux-mid.Flux) > 1e-9 {
		t.Errorf("mid flux drifted after journal")
	}
}

func TestJournalTruncatedTailKeepsPrefix(t *testing.T) {
	p, err := Evaluate(leo(), 80000, 110000, 20, 5*math.Pi/180, 9e-6)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	dir := t.TempDir()
	full := filepath.Join(dir, "full.jnl")
	if err := WriteJournal(full, p); err != nil {
		t.Fatalf("write: %v", err)
	}
	raw, err := os.ReadFile(full)
	if err != nil {
		t.Fatalf("read raw: %v", err)
	}
	const recSampleBytes = 47
	prefixN := len(p.Samples) - 2
	cut := 12 + prefixN*recSampleBytes
	if cut >= len(raw) {
		t.Fatalf("cut %d >= file %d", cut, len(raw))
	}
	bad := filepath.Join(dir, "trunc.jnl")
	if err := os.WriteFile(bad, raw[:cut], 0o644); err != nil {
		t.Fatalf("write trunc: %v", err)
	}
	got, err := ReadJournal(bad)
	if err != nil {
		t.Fatalf("truncated journal should keep prefix: %v", err)
	}
	if len(got.Samples) != prefixN {
		t.Fatalf("prefix samples %d, want %d", len(got.Samples), prefixN)
	}
	wantLoad := ReconstructLoad(p.Samples[:prefixN])
	if math.Abs(got.HeatLoad-wantLoad) > 1e-9*math.Max(wantLoad, 1) {
		t.Errorf("prefix load %v, want %v (tail must not pollute)", got.HeatLoad, wantLoad)
	}
	if math.Abs(got.HeatLoad-p.HeatLoad) < 1e-6*p.HeatLoad {
		t.Errorf("truncated journal still reports full heat load")
	}
}
