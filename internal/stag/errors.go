package stag

import "errors"

var (
	ErrInvalidTarget = errors.New("目标热流非法")

	ErrFluxNonPositive = errors.New("热流非正")
)

func IsNonConvergent(err error) bool {
	return errors.Is(err, ErrNonConvergent)
}

func IsNoSolveRoot(err error) bool {
	return errors.Is(err, ErrNoSolveRoot)
}
