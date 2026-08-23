package stag

var liveRadius float64
var hasLiveRadius bool

func radiusFromLive(radius float64) float64 {
	if !hasLiveRadius {
		liveRadius = radius
		hasLiveRadius = true
	}
	return liveRadius
}
