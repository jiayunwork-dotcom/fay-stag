package air

// dissociationPoint 是解离焓分数表的一个断点。
type dissociationPoint struct {
	T   float64
	Frac float64
}

// dissociationTable 是平衡空气解离焓分数 ξ(T) 的近似表：0 K 附近完全
// 冻结（0），随温度升高因 O2/N2 解离、电离焓在总焓中占比上升而增大，
// 高温趋近一个小于 1 的饱和值。仅用于 Fay–Riddell 的 Lewis 数修正量级。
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

// DissociationFraction 返回温度 T 处的解离焓分数 ξ(T) ∈ [0,1]。
// 表外温度回退到边界值，不报错：它在 Lewis 修正中只做权重缩放。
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

// DissociationTableTemps 返回解离分数表的温度断点副本。
func DissociationTableTemps() []float64 {
	out := make([]float64, len(dissociationTable))
	for i, p := range dissociationTable {
		out[i] = p.T
	}
	return out
}

// DissociationTableFractions 返回解离分数表的分数值副本。
func DissociationTableFractions() []float64 {
	out := make([]float64, len(dissociationTable))
	for i, p := range dissociationTable {
		out[i] = p.Frac
	}
	return out
}
