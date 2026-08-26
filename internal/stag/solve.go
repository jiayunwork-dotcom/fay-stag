package stag

import (
	"errors"
	"fmt"
	"math"
)

var (
	ErrNonConvergent = errors.New("迭代求解未收敛")

	ErrNoSolveRoot = errors.New("目标值在搜索区间内无解")
)

func SolveVelocityForFlux(target float64, flux func(v float64) (float64, error)) (float64, error) {
	if target <= 0 {
		return 0, fmt.Errorf("目标热流必须为正: %v", target)
	}
	lo, hi := MinSolveVelocity, MaxSolveVelocity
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
