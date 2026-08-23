package input

import (
	"strings"
	"testing"
)

// validCase returns a physically valid LEO re-entry magnitude case.
// TInf/TWall/Lewis are explicitly set so defaults are not exercised here.
func validCase() *Input {
	return &Input{
		Name:     "test-case",
		Radius:   0.5,
		Density:  3.0e-6,
		Velocity: 7800.0,
		TInf:     220.0,
		TWall:    300.0,
		Lewis:    1.0,
	}
}

// TestValidateRejectsInvalidInputs verifies zero radius, non-positive
// density, non-positive velocity and wall-enthalpy-above-stagnation all
// produce descriptive errors instead of a silent numeric result.
func TestValidateRejectsInvalidInputs(t *testing.T) {
	cases := []struct {
		name    string
		modify  func(*Input)
		wantSub string
	}{
		{
			name:    "zero radius",
			modify:  func(in *Input) { in.Radius = 0 },
			wantSub: "半径",
		},
		{
			name:    "negative velocity",
			modify:  func(in *Input) { in.Velocity = -100.0 },
			wantSub: "速度",
		},
		{
			name:    "zero density",
			modify:  func(in *Input) { in.Density = 0 },
			wantSub: "密度",
		},
		{
			name:    "wall hotter than stagnation",
			modify:  func(in *Input) { in.TWall = 10000; in.Velocity = 100.0 },
			wantSub: "冷却无驱动",
		},
	}
	for _, tc := range cases {
		in := validCase()
		tc.modify(in)
		err := in.Validate()
		if err == nil {
			t.Errorf("Validate(%s) = nil error, want error containing %q", tc.name, tc.wantSub)
			continue
		}
		if !strings.Contains(err.Error(), tc.wantSub) {
			t.Errorf("Validate(%s) error = %q, want containing %q", tc.name, err.Error(), tc.wantSub)
		}
	}
}

// TestParseAndDefaults verifies JSON parsing fills optional fields with
// their documented defaults.
func TestParseAndDefaults(t *testing.T) {
	data := []byte(`{"name":"x","radius_m":0.5,"rho_inf":3e-6,"velocity_ms":7800}`)
	in, err := Parse(data)
	if err != nil {
		t.Fatalf("Parse(valid) error: %v", err)
	}
	if in.EffectiveTInf() != DefaultTInf {
		t.Errorf("EffectiveTInf() = %v, want %v", in.EffectiveTInf(), DefaultTInf)
	}
	if in.EffectiveTWall() != DefaultTWall {
		t.Errorf("EffectiveTWall() = %v, want %v", in.EffectiveTWall(), DefaultTWall)
	}
	if in.EffectiveLewis() != DefaultLewis {
		t.Errorf("EffectiveLewis() = %v, want %v", in.EffectiveLewis(), DefaultLewis)
	}
	if in.Radius != 0.5 || in.Density != 3e-6 || in.Velocity != 7800 {
		t.Errorf("required fields mismatch: got R=%v rho=%v V=%v", in.Radius, in.Density, in.Velocity)
	}
}

// TestParseMissingRequiredField verifies a missing required field is
// reported as an error rather than silently defaulted.
func TestParseMissingRequiredField(t *testing.T) {
	data := []byte(`{"name":"x","radius_m":0.5,"velocity_ms":7800}`)
	_, err := Parse(data)
	if err == nil {
		t.Fatal("Parse(missing rho_inf) = nil error, want error")
	}
	if !strings.Contains(err.Error(), "rho_inf") {
		t.Errorf("Parse error = %q, want mention of rho_inf", err.Error())
	}
}

// TestLoadMissingFile verifies a non-existent path yields an error.
func TestLoadMissingFile(t *testing.T) {
	_, err := LoadFile("/nonexistent/leo-entry.json")
	if err == nil {
		t.Fatal("LoadFile(nonexistent) = nil error, want error")
	}
}
