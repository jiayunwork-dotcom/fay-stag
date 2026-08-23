package air

// Enthalpy 返回平衡空气在温度 T（开尔文）处的比焓 h(T)（J/kg）。
//
// 实现：在 Cp 分段表上定位温度所在段，段内 Cp 按线性变化解析积分。
// h 从 0 K 起累计，因此 h(0)=0，随温度单调不减。温度越界返回
// *RangeError，不做静默外推。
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

// EnthalpyAtK 是 Enthalpy 的无错误变体，仅用于表内温度（0..30000 K）。
// 调用方保证 T 在覆盖范围内；越界时返回边界处的焓值。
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

// CpAt 返回温度 T 处的平衡空气定压比热（J/(kg·K)）。
// 越界时按边界断点回退，不报错（表外常作为焓计算的输入前先被校验）。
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

// CpTableTemps 返回 Cp 表的温度断点切片副本，供外部展示或测试。
func CpTableTemps() []float64 {
	out := make([]float64, len(cpTable))
	for i, p := range cpTable {
		out[i] = p.T
	}
	return out
}

// CpTableValues 返回 Cp 表的比热值切片副本，供外部展示或测试。
func CpTableValues() []float64 {
	out := make([]float64, len(cpTable))
	for i, p := range cpTable {
		out[i] = p.Cp
	}
	return out
}

// ReferenceSpecificHeat 返回低温冻结空气的参考比热（J/(kg·K)）。
// 它是 0 K 到约 600 K 区间 Cp 的代表值，用于量级说明。
const ReferenceSpecificHeat = 1005.0
