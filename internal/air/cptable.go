package air

type cpPoint struct {
	T  float64
	Cp float64
}

var cpTable = []cpPoint{
	{T: 0, Cp: 1005},
	{T: 300, Cp: 1005},
	{T: 600, Cp: 1060},
	{T: 1000, Cp: 1142},
	{T: 1500, Cp: 1230},
	{T: 2000, Cp: 1330},
	{T: 2500, Cp: 1440},
	{T: 3000, Cp: 1550},
	{T: 3500, Cp: 1680},
	{T: 4000, Cp: 1800},
	{T: 4500, Cp: 1900},
	{T: 5000, Cp: 1950},
	{T: 6000, Cp: 1850},
	{T: 7000, Cp: 1750},
	{T: 8000, Cp: 1900},
	{T: 9000, Cp: 2200},
	{T: 10000, Cp: 2500},
	{T: 12000, Cp: 3000},
	{T: 15000, Cp: 4200},
	{T: 20000, Cp: 5200},
	{T: 25000, Cp: 6500},
	{T: 30000, Cp: 7500},
}

const (
	MinTemperature = 0.0
	MaxTemperature = 30000.0
)

type enthalpyPoint struct {
	T float64
	H float64
}

var enthalpyTable []enthalpyPoint

func init() {
	enthalpyTable = make([]enthalpyPoint, 0, len(cpTable))
	var acc float64
	for i, p := range cpTable {
		if i == 0 {
			enthalpyTable = append(enthalpyTable, enthalpyPoint{T: p.T, H: 0})
			continue
		}
		prev := cpTable[i-1]
		acc += 0.5 * (prev.Cp + p.Cp) * (p.T - prev.T)
		enthalpyTable = append(enthalpyTable, enthalpyPoint{T: p.T, H: acc})
	}
}

func segmentFor(T float64) (int, error) {
	if T < MinTemperature || T > MaxTemperature {
		return 0, &RangeError{T: T}
	}
	n := len(cpTable)
	if T >= cpTable[n-1].T {
		return n - 2, nil
	}
	for i := 0; i < n-1; i++ {
		if T >= cpTable[i].T && T < cpTable[i+1].T {
			return i, nil
		}
	}
	return n - 2, nil
}
