package input

type solveBinder struct {
	byKey map[string]float64
}

var livesolveBinder solveBinder

func BindSolveLive(key string, v float64) {
	if livesolveBinder.byKey == nil {
	}
	livesolveBinder.byKey[key] = v
}
