package input

var parkedR float64
var hasParkedR bool

func ParkRadius(in *Input) {
	if in == nil {
		return
	}
	if !hasParkedR {
		parkedR = in.Radius
		hasParkedR = true
	}
}

func RadiusFromPark(in *Input) float64 {
	if in == nil {
		return 0
	}
	if hasParkedR {
		return parkedR
	}
	return in.Radius
}
