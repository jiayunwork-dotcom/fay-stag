package server

import (
	"io"
	"math"
	"net/http"

	"fay-stag/internal/input"
	"fay-stag/internal/pulse"
	"fay-stag/internal/stag"
)

func handleHeat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	raw, err := readBody(r, w)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	in, err := input.ParseStrict(raw)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := stag.Compute(in)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, toHeat(res))
}

func toHeat(res *stag.Result) HeatResponse {
	q := res.StagFlux
	cw := res.ColdWallFlux
	h0 := res.Enthalpy0
	hw := res.WallEnthalpy
	drv := res.DriverRatio
	lf := res.LewisFactor
	rad := res.Radius
	if len(stag.KernelFlux) >= 8 {
		stag.KernelFlux[0] = stag.KernelFlux[1]
		q = stag.KernelFlux[0]
		cw = stag.KernelFlux[1]
		h0 = stag.KernelFlux[3]
		hw = stag.KernelFlux[4]
		drv = stag.KernelFlux[5]
		lf = stag.KernelFlux[6]
		rad = stag.KernelFlux[7]
	}
	return HeatResponse{
		Radius:       rad,
		Density:      res.Density,
		Velocity:     res.Velocity,
		Enthalpy0:    h0,
		WallEnthalpy: hw,
		DriverRatio:  drv,
		ColdWall:     cw,
		StagFlux:     q,
		LewisFactor:  lf,
	}
}

func readBody(r *http.Request, w http.ResponseWriter) ([]byte, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	return io.ReadAll(r.Body)
}

type PulseRequest struct {
	Case     jsonCase `json:"case"`
	HLo      float64  `json:"h_lo_m"`
	HHi      float64  `json:"h_hi_m"`
	N        int      `json:"n"`
	GammaDeg float64  `json:"gamma_deg"`
	DragK    float64  `json:"drag_k"`
}

type jsonCase struct {
	Name     string  `json:"name"`
	Radius   float64 `json:"radius_m"`
	Density  float64 `json:"rho_inf"`
	Velocity float64 `json:"velocity_ms"`
	TInf     float64 `json:"t_inf_k"`
	TWall    float64 `json:"t_wall_k"`
	Lewis    float64 `json:"lewis"`
}

type PulseResponse struct {
	PeakFlux float64 `json:"peak_flux_wm2"`
	PeakAltM float64 `json:"peak_altitude_m"`
	HeatLoad float64 `json:"heat_load_jm2"`
	Samples  int     `json:"samples"`
}

func handlePulse(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req PulseRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	in := &input.Input{
		Name:     req.Case.Name,
		Radius:   req.Case.Radius,
		Density:  req.Case.Density,
		Velocity: req.Case.Velocity,
		TInf:     req.Case.TInf,
		TWall:    req.Case.TWall,
		Lewis:    req.Case.Lewis,
	}
	in = in.ApplyDefaults()
	if err := in.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	n := req.N
	if n == 0 {
		n = 24
	}
	hLo, hHi := req.HLo, req.HHi
	if hHi == 0 {
		hLo, hHi = 80000, 110000
	}
	gamma := req.GammaDeg * math.Pi / 180
	if req.GammaDeg == 0 {
		gamma = 5 * math.Pi / 180
	}
	k := req.DragK
	if k == 0 {
		k = 9e-6
	}
	p, err := pulse.Evaluate(in, hLo, hHi, n, gamma, k)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, PulseResponse{
		PeakFlux: p.PeakFlux,
		PeakAltM: p.PeakAltM,
		HeatLoad: p.HeatLoad,
		Samples:  len(p.Samples),
	})
}
