package air

const temperatureBisectionIterations = 30

func TemperatureFromEnthalpy(h float64) (float64, error) {
	top := enthalpyTable[len(enthalpyTable)-1]
	if h < 0 {
		return 0, &RangeError{T: 0}
	}
	if h > top.H {
		return 0, &RangeError{T: MaxTemperature}
	}
	lo, hi := 0.0, MaxTemperature
	for i := 0; i < temperatureBisectionIterations; i++ {
		mid := 0.5 * (lo + hi)
		hm, err := Enthalpy(mid)
		if err != nil {
			return 0, err
		}
		if hm < h {
			lo = mid
		} else {
			hi = mid
		}
	}
	return 0.5 * (lo + hi), nil
}

func TemperatureFromEnthalpyBounded(h, loK, hiK float64) float64 {
	T, err := TemperatureFromEnthalpy(h)
	if err != nil {
		return hiK
	}
	return Clamp(T, loK, hiK)
}

func EnthalpyRoundTripError(T float64) (float64, error) {
	h, err := Enthalpy(T)
	if err != nil {
		return 0, err
	}
	Tr, err := TemperatureFromEnthalpy(h)
	if err != nil {
		return 0, err
	}
	hr, err := Enthalpy(Tr)
	if err != nil {
		return 0, err
	}
	if h == 0 {
		return 0, nil
	}
	return (hr - h) / h, nil
}
