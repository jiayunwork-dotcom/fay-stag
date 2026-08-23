// Package air 提供再入气动热核算所需的平衡空气热物性。
//
// 平衡空气按温度分段比热 Cp(T) 描述，比焓 h(T) 通过对 Cp 沿温度积分
// 得到，温度到焓的反查用二分迭代。另提供滞止点附近常用的解离焓分数、
// 理想气体音速与 Sutherland 粘度，供驻点热流内核换算无量纲参数。
//
// 所有表均为离线钉死的一组参考数据（单位国际制），不在运行时从外部
// 读取；温度越界时返回明确的 error 而不是静默外推。
package air

// cpPoint 是比热表的一个断点：温度 T（开尔文）处的定压比热 Cp（J/(kg·K)）。
type cpPoint struct {
	T  float64
	Cp float64
}

// cpTable 是平衡空气的定压比热分段表，覆盖 0 K 到 30000 K。
//
// 表中数据取自再入气动热常用的平衡空气比热近似：低温段为冻结空气
// 比热约 1005 J/(kg·K)，随温度升高因振动激发、氧氮解离与电离而起伏，
// 高温段再次抬升。表只在断点之间做线性插值。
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

// MinTemperature 与 MaxTemperature 是热物性表覆盖的温度范围（开尔文）。
const (
	MinTemperature = 0.0
	MaxTemperature = 30000.0
)

// enthalpyPoint 是累计比焓表的一个断点：温度 T（开尔文）处的比焓
// H（J/kg）。H 从 0 K 起沿 Cp 表逐段梯形积分得到，单调不减。
type enthalpyPoint struct {
	T float64
	H float64
}

// enthalpyTable 是与 cpTable 同断点集的累计比焓表，包初始化时填充。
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
		// 段内 Cp 线性变化，段焓增量为梯形面积。
		acc += 0.5 * (prev.Cp + p.Cp) * (p.T - prev.T)
		enthalpyTable = append(enthalpyTable, enthalpyPoint{T: p.T, H: acc})
	}
}

// segmentFor 返回温度 T 所在段的索引 i，满足 cpTable[i].T <= T < cpTable[i+1].T。
// T 必须落在 [MinTemperature, MaxTemperature] 内，否则返回错误。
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
