package report

import (
	"strings"
	"testing"

	"fay-stag/internal/input"
	"fay-stag/internal/stag"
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

func TestHeatReportFields(t *testing.T) {
	in := validCase()
	res, err := stag.Compute(in)
	if err != nil {
		t.Fatalf("Compute error: %v", err)
	}
	text := Heat(in, res)
	for _, want := range []string{"q_stag", "h0", "h_w", "ρ∞", "R", "2.106e+05"} {
		if !strings.Contains(text, want) {
			t.Errorf("Heat report missing %q; got:\n%s", want, text)
		}
	}
	if !strings.Contains(text, "test-case") {
		t.Errorf("Heat report missing case name; got:\n%s", text)
	}
}

func TestColdWallReportFields(t *testing.T) {
	in := validCase()
	res, err := stag.Compute(in)
	if err != nil {
		t.Fatalf("Compute error: %v", err)
	}
	text := ColdWall(in, res)
	for _, want := range []string{"q_cw", "q_stag", "Lewis", "½ρV³", "1.83e-4"} {
		if !strings.Contains(text, want) {
			t.Errorf("ColdWall report missing %q; got:\n%s", want, text)
		}
	}
}

func TestScalingReportMarks(t *testing.T) {
	in := validCase()
	checks, err := stag.ScalingChecks(in)
	if err != nil {
		t.Fatalf("ScalingChecks error: %v", err)
	}
	text := Scaling(checks)
	for _, want := range []string{"PASS", "0.707", "1.414", "8"} {
		if !strings.Contains(text, want) {
			t.Errorf("Scaling report missing %q; got:\n%s", want, text)
		}
	}
	if strings.Contains(text, "FAIL") {
		t.Errorf("Scaling report contains FAIL for valid case; got:\n%s", text)
	}
}

func TestProfileReportFields(t *testing.T) {
	in := validCase()
	res, err := stag.Compute(in)
	if err != nil {
		t.Fatalf("Compute error: %v", err)
	}
	p, err := stag.ComputeProfile(in, res)
	if err != nil {
		t.Fatalf("ComputeProfile error: %v", err)
	}
	text := Profile(in, p)
	for _, want := range []string{"马赫数", "雷诺数", "Stanton", "声速"} {
		if !strings.Contains(text, want) {
			t.Errorf("Profile report missing %q; got:\n%s", want, text)
		}
	}
}

func TestSolveReport(t *testing.T) {
	text := Solve(2.1e5, "来流速度 V∞", 7800.0, 2.1001e5)
	for _, want := range []string{"2.100e+05", "7.800e+03"} {
		if !strings.Contains(text, want) {
			t.Errorf("Solve report missing %q; got:\n%s", want, text)
		}
	}
}

func TestVariationReportRows(t *testing.T) {
	in := validCase()
	pts, err := stag.WallTemperatureVariation(in, []float64{300, 1200})
	if err != nil {
		t.Fatalf("WallTemperatureVariation error: %v", err)
	}
	text := Variation(pts)
	if got := strings.Count(text, "q_stag="); got != 2 {
		t.Errorf("variation rows = %d, want 2; got:\n%s", got, text)
	}
}
