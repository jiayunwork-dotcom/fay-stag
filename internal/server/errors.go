package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

const maxBodyBytes = 1 << 20

type ErrorResponse struct {
	Error string `json:"error"`
}

type HealthResponse struct {
	OK      bool   `json:"ok"`
	Service string `json:"service"`
}

type HeatResponse struct {
	Radius       float64 `json:"radius_m"`
	Density      float64 `json:"rho_inf"`
	Velocity     float64 `json:"velocity_ms"`
	Enthalpy0    float64 `json:"enthalpy0_jkg"`
	WallEnthalpy float64 `json:"wall_enthalpy_jkg"`
	DriverRatio  float64 `json:"driver_ratio"`
	ColdWall     float64 `json:"cold_wall_wm2"`
	StagFlux     float64 `json:"stag_flux_wm2"`
	LewisFactor  float64 `json:"lewis_factor"`
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("request body is not valid JSON: %v", err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, ErrorResponse{Error: msg})
}

func readExample(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}

func fileServerHandler(staticDir string) http.Handler {
	inner := http.FileServer(http.Dir(staticDir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		inner.ServeHTTP(w, r)
	})
}
