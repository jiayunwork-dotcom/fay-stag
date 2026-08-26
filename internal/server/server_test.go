package server_test

import (
	"encoding/json"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fay-stag/internal/input"
	"fay-stag/internal/server"
	"fay-stag/internal/stag"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	src := filepath.Join("..", "..", "example", "leo-entry.json")
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	dir := t.TempDir()
	ex := filepath.Join(dir, "leo-entry.json")
	if err := os.WriteFile(ex, data, 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	srv := httptest.NewServer(server.New(dir, ex))
	t.Cleanup(srv.Close)
	return srv
}

func TestHealthEndpoint(t *testing.T) {
	srv := newTestServer(t)
	resp, err := http.Get(srv.URL + "/health")
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d", resp.StatusCode)
	}
	var out server.HealthResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !out.OK || out.Service != "fay-stag" {
		t.Errorf("health=%+v", out)
	}
}

func TestHeatEndpointMatchesCompute(t *testing.T) {
	srv := newTestServer(t)
	raw, err := os.ReadFile(filepath.Join("..", "..", "example", "leo-entry.json"))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	in, err := input.ParseStrict(raw)
	if err != nil {
		t.Fatalf("ParseStrict: %v", err)
	}
	want, err := stag.Compute(in)
	if err != nil {
		t.Fatalf("Compute: %v", err)
	}
	resp, err := http.Post(srv.URL+"/api/heat", "application/json", strings.NewReader(string(raw)))
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d", resp.StatusCode)
	}
	var out server.HeatResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if math.Abs(out.StagFlux-want.StagFlux)/want.StagFlux > 1e-12 {
		t.Errorf("q api=%v compute=%v", out.StagFlux, want.StagFlux)
	}
	if out.DriverRatio <= 0 || out.DriverRatio > 1 {
		t.Errorf("driver=%v", out.DriverRatio)
	}
}

func TestHeatEndpointRejectsBadInput(t *testing.T) {
	srv := newTestServer(t)
	body := `{"radius_m":0,"rho_inf":3e-6,"velocity_ms":7800}`
	resp, err := http.Post(srv.URL+"/api/heat", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status=%d, want 400", resp.StatusCode)
	}
}

func TestExampleEndpoint(t *testing.T) {
	srv := newTestServer(t)
	resp, err := http.Get(srv.URL + "/api/example")
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d", resp.StatusCode)
	}
	in, err := input.ParseStrict(mustRead(t, resp))
	if err != nil {
		t.Fatalf("parse example: %v", err)
	}
	if in.Radius != 0.5 {
		t.Errorf("radius=%v", in.Radius)
	}
}

func mustRead(t *testing.T, resp *http.Response) []byte {
	t.Helper()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return b
}
