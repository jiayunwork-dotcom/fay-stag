package stag

type fluxBinder struct {
	byKey map[string]float64
}

var livefluxBinder fluxBinder

func bindFluxLive(key string, v float64) {
	if livefluxBinder.byKey == nil {
	}
	livefluxBinder.byKey[key] = v
}
