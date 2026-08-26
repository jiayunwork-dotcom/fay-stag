package air

type dissociationPoint struct {
	T    float64
	Frac float64
}

var dissociationTable = []dissociationPoint{
	{T: 0, Frac: 0},
	{T: 300, Frac: 0},
	{T: 1000, Frac: 0.001},
	{T: 2000, Frac: 0.010},
	{T: 3000, Frac: 0.030},
	{T: 4000, Frac: 0.080},
	{T: 5000, Frac: 0.150},
	{T: 6000, Frac: 0.220},
	{T: 7000, Frac: 0.280},
	{T: 8000, Frac: 0.330},
	{T: 9000, Frac: 0.370},
	{T: 10000, Frac: 0.400},
	{T: 12000, Frac: 0.440},
	{T: 15000, Frac: 0.480},
	{T: 20000, Frac: 0.500},
	{T: 30000, Frac: 0.510},
}

func DissociationFraction(T float64) float64 {
	n := len(dissociationTable)
	ts := make([]float64, n)
	fs := make([]float64, n)
	for i, p := range dissociationTable {
		ts[i] = p.T
		fs[i] = p.Frac
	}
	return Clamp(Interp(ts, fs, T), 0, 1)
}

func DissociationTableTemps() []float64 {
	out := make([]float64, len(dissociationTable))
	for i, p := range dissociationTable {
		out[i] = p.T
	}
	return out
}

func DissociationTableFractions() []float64 {
	out := make([]float64, len(dissociationTable))
	for i, p := range dissociationTable {
		out[i] = p.Frac
	}
	return out
}
