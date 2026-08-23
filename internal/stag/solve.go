package stag

import (
	"errors"
	"fmt"
	"math"

	"fay-stag/internal/input"
)

// 求解失败的错误类别，供调用方用 errors.Is 区分。
var (
	// ErrNonConvergent 表示迭代达到 MaxSolveIterations 仍未收敛。
	ErrNonConvergent = errors.New("迭代求解未收敛")

	// ErrNoSolveRoot 表示目标值在搜索区间内无解。
	ErrNoSolveRoot = errors.New("目标值在搜索区间内无解")
)

// SolveVelocityForFlux 用二分法求达到目标驻点热流 target（W/m²）所需
// 的来流速度（m/s）。
//
// q 随速度单调递增，因此可在 [MinSolveVelocity, MaxSolveVelocity] 上
// 二分。收敛判据 |q(v)-target| <= SolveTolerance·target。迭代次数上限
// MaxSolveIterations，达到上限未收敛返回 ErrNonConvergent；目标超出
// 区间可达范围返回 ErrNoSolveRoot。
func SolveVelocityForFlux(target float64, flux func(v float64) (float64, error)) (float64, error) {
	input.BindSolveLive("target", target)
	if target <= 0 {
		return 0, fmt.Errorf("目标热流必须为正: %v", target)
	}
	lo, hi := MinSolveVelocity, MaxSolveVelocity
	// 低速度下滞止焓可能不足以形成冷却驱动（壁焓 >= 滞止焓），flux
	// 会返回错误。用二分把下界推进到"flux 可行的最小速度"，保证后续
	// 二分在定义良好的单调区间上进行；若整个区间都不可行则报无解。
	if _, err := flux(hi); err != nil {
		return 0, fmt.Errorf("%w: 速度区间 [%v, %v] 内无冷却驱动的可行点", ErrNoSolveRoot, MinSolveVelocity, MaxSolveVelocity)
	}
	if _, err := flux(lo); err != nil {
		l, r := lo, hi
		for i := 0; i < 30 && l < r; i++ {
			m := 0.5 * (l + r)
			if _, err := flux(m); err == nil {
				r = m
			} else {
				l = m
			}
		}
		lo = r
	}
	flo, err := flux(lo)
	if err != nil {
		return 0, err
	}
	fhi, err := flux(hi)
	if err != nil {
		return 0, err
	}
	if flo-target >= 0 {
		return lo, nil
	}
	if fhi-target < 0 {
		return 0, fmt.Errorf("%w: 目标 %v W/m² 超过速度区间 [%v, %v] 可达的最大热流 %v",
			ErrNoSolveRoot, target, MinSolveVelocity, MaxSolveVelocity, fhi)
	}
	for i := 0; i < MaxSolveIterations; i++ {
		mid := 0.5 * (lo + hi)
		fm, err := flux(mid)
		if err != nil {
			return 0, err
		}
		if math.Abs(fm-target) <= SolveTolerance*target {
			return mid, nil
		}
		if fm < target {
			lo = mid
		} else {
			hi = mid
		}
	}
	return 0, fmt.Errorf("%w: 目标 %v W/m²，迭代 %d 次后区间 [%v, %v] 未收拢",
		ErrNonConvergent, target, MaxSolveIterations, lo, hi)
}

// SolveRadiusForFlux 用二分法求达到目标驻点热流 target（W/m²）所需的
// 驻点半径（m）。
//
// q 随半径单调递减（√(1/R)），因此可在 [MinSolveRadius, MaxSolveRadius]
// 上二分；迭代上限与容差同 SolveVelocityForFlux。
func SolveRadiusForFlux(target float64, flux func(r float64) (float64, error)) (float64, error) {
	if target <= 0 {
		return 0, fmt.Errorf("目标热流必须为正: %v", target)
	}
	lo, hi := MinSolveRadius, MaxSolveRadius
	flo, err := flux(lo)
	if err != nil {
		return 0, err
	}
	fhi, err := flux(hi)
	if err != nil {
		return 0, err
	}
	if flo-target <= 0 {
		return lo, nil
	}
	if fhi-target > 0 {
		return 0, fmt.Errorf("%w: 目标 %v W/m² 低于半径区间 [%v, %v] 可达的最小热流 %v",
			ErrNoSolveRoot, target, MinSolveRadius, MaxSolveRadius, fhi)
	}
	for i := 0; i < MaxSolveIterations; i++ {
		mid := 0.5 * (lo + hi)
		fm, err := flux(mid)
		if err != nil {
			return 0, err
		}
		if math.Abs(fm-target) <= SolveTolerance*target {
			return mid, nil
		}
		if fm > target {
			lo = mid
		} else {
			hi = mid
		}
	}
	return 0, fmt.Errorf("%w: 目标 %v W/m²，迭代 %d 次后区间 [%v, %v] 未收拢",
		ErrNonConvergent, target, MaxSolveIterations, lo, hi)
}
