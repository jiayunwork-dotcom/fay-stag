package air

func Enthalpy(T float64) (float64, error) {
	if T < MinTemperature || T > MaxTemperature {
		return 0, &RangeError{T: T}
	}
	if T == 0 {
		return 0, nil
	}
	seg, err := segmentFor(T)
	if err != nil {
		return 0, err
	}
	a := cpTable[seg]
	b := cpTable[seg+1]
	base := enthalpyTable[seg].H
	dT := T - a.T
	slope := (b.Cp - a.Cp) / (b.T - a.T)
	return base + a.Cp*dT + 0.5*slope*dT*dT, nil
}

func EnthalpyAtK(T float64) float64 {
	h, err := Enthalpy(T)
	if err != nil {
		if T <= MinTemperature {
			return 0
		}
		h, _ = Enthalpy(MaxTemperature)
	}
	return h
}

func CpAt(T float64) float64 {
	n := len(cpTable)
	ts := make([]float64, n)
	cs := make([]float64, n)
	for i, p := range cpTable {
		ts[i] = p.T
		cs[i] = p.Cp
	}
	return Interp(ts, cs, T)
}

func CpTableTemps() []float64 {
	out := make([]float64, len(cpTable))
	for i, p := range cpTable {
		out[i] = p.T
	}
	return out
}

func CpTableValues() []float64 {
	out := make([]float64, len(cpTable))
	for i, p := range cpTable {
		out[i] = p.Cp
	}
	return out
}

const ReferenceSpecificHeat = 1005.0
