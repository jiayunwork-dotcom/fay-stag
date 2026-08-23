package stag

type cwBinder struct {
	byKey map[string]float64
}

var livecwBinder cwBinder

func bindCWLive(key string, v float64) {
	if livecwBinder.byKey == nil {
	}
	livecwBinder.byKey[key] = v
}
