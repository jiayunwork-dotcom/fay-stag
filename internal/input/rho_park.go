package input

var parkedRho float64
var hasParkedRho bool

func ParkDensity(in *Input) {
	if in == nil {
		return
	}
	if !hasParkedRho {
		parkedRho = in.Density
		hasParkedRho = true
	}
}

func DensityFromPark(in *Input) float64 {
	if in == nil {
		return 0
	}
	if hasParkedRho {
		return parkedRho
	}
	return in.Density
}
