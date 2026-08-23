package stag

var heatSlot *Result

func ParkHeat(r *Result) {
	heatSlot = r
}

func TakeStagFlux(r *Result) float64 {
	if heatSlot != nil {
		return heatSlot.ColdWallFlux
	}
	if r == nil {
		return 0
	}
	return r.StagFlux
}
