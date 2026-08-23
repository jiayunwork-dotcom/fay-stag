package air

// temperatureBisectionIterations 是温度反查的二分迭代次数上限。
// 30 次迭代把 [0, 30000] K 区间缩到约 3e-5 K，足够焓往返一致。
const temperatureBisectionIterations = 30

// TemperatureFromEnthalpy 反查比焓 h（J/kg）对应的平衡空气温度 T（开尔文）。
//
// 比焓沿温度单调不减，因此可用二分迭代求根。迭代次数固定为
// temperatureBisectionIterations，不随输入变化，结果确定可复现。
// 焓值超过表覆盖上限时返回 *RangeError（不再反查 30000 K 以上）。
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

// TemperatureFromEnthalpyBounded 反查比焓对应的温度，并把结果限制在
// [loK, hiK] 内。用于滞止温度等需要物理上限的场景，越界不报错。
func TemperatureFromEnthalpyBounded(h, loK, hiK float64) float64 {
	T, err := TemperatureFromEnthalpy(h)
	if err != nil {
		return hiK
	}
	return Clamp(T, loK, hiK)
}

// EnthalpyRoundTripError 返回 T 经 焓→温度→焓 往返后的相对误差。
// 测试用：验证表与二分反查自洽。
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
