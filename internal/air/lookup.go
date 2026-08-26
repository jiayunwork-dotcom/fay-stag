package air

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

func FindIndex(xs []float64, x float64) int {
	for i, v := range xs {
		if v > x {
			return i
		}
	}
	return len(xs)
}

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

func Clamp(x, lo, hi float64) float64 {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}
