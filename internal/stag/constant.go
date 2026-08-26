package stag

const ColdWallCoefficient = 1.83e-4

const SuttonGravesReference = "Sutton & Graves (1971), AIAA 71-414"

const LewisExponent = 0.52

const (
	MinSolveVelocity = 100.0
	MaxSolveVelocity = 20000.0

	MinSolveRadius = 1e-3
	MaxSolveRadius = 100.0

	MaxSolveIterations = 60

	SolveTolerance = 1e-3
)
