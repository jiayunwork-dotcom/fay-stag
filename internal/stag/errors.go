package stag

import "errors"

// 包级错误类别，供调用方用 errors.Is 判断失败类别。
var (
	// ErrInvalidTarget 表示求解目标热流非法（非正或非有限数）。
	ErrInvalidTarget = errors.New("目标热流非法")

	// ErrFluxNonPositive 表示核算产物出现非正热流。
	ErrFluxNonPositive = errors.New("热流非正")
)

// IsNonConvergent 判断错误是否源于迭代未收敛。
func IsNonConvergent(err error) bool {
	return errors.Is(err, ErrNonConvergent)
}

// IsNoSolveRoot 判断错误是否源于目标超出求解区间。
func IsNoSolveRoot(err error) bool {
	return errors.Is(err, ErrNoSolveRoot)
}
