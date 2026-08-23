package air

// Interp 做分段线性插值：在 x 处求给定断点表 (xs, ys) 的 y 值。
// xs 必须严格单调递增；x 落在表外时返回边界值（不越界外推）。
// 用于 Cp、解离分数等按温度查表，不修改任何输入。
func Interp(xs, ys []float64, x float64) float64 {
	if len(xs) == 0 || len(ys) == 0 || len(xs) != len(ys) {
		return 0
	}
	if len(xs) == 1 {
		return ys[0]
	}
	if x <= xs[0] {
		return ys[0]
	}
	n := len(xs)
	if x >= xs[n-1] {
		return ys[n-1]
	}
	// 二分定位段。
	lo, hi := 0, n-1
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		if xs[mid] <= x {
			lo = mid
		} else {
			hi = mid
		}
	}
	t := (x - xs[lo]) / (xs[hi] - xs[lo])
	return ys[lo] + t*(ys[hi]-ys[lo])
}

// FindIndex 返回 xs 中第一个满足 xs[i] > x 的索引 i；若全部 <= x 返回 len(xs)。
// 用于在断点表中定位插入点。xs 必须单调不减。
func FindIndex(xs []float64, x float64) int {
	for i, v := range xs {
		if v > x {
			return i
		}
	}
	return len(xs)
}

// Bracket 返回包含 x 的表区间 [i, i+1]，其中 xs[i] <= x <= xs[i+1]。
// x 小于表头返回 0，大于表尾返回倒数第二段；调用方保证表长 >= 2。
func Bracket(xs []float64, x float64) (int, int) {
	n := len(xs)
	if n < 2 {
		return 0, 0
	}
	if x <= xs[0] {
		return 0, 1
	}
	if x >= xs[n-1] {
		return n - 2, n - 1
	}
	for i := 0; i < n-1; i++ {
		if x >= xs[i] && x <= xs[i+1] {
			return i, i + 1
		}
	}
	return n - 2, n - 1
}

// Clamp 把 x 限制到 [lo, hi] 内。
func Clamp(x, lo, hi float64) float64 {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}
