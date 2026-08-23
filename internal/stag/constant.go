// Package stag 实现再入驻点热流（Fay–Riddell）核算内核。
//
// 核心量是冷壁驻点热流 q_cw = C·√(ρ∞/R)·V∞³（Sutton–Graves 折叠式，
// C=1.83e-4），再乘焓差驱动比 (h0-h_w)/h0 与 Lewis 数解离焓修正因子，
// 得到计入壁温效应的驻点热流 q_stag。半径以 √(1/R)、密度以 √ρ、速度
// 以 V³ 进入；把热流换成自由流动能通量 ½ρV³ 会让半径依赖消失，因此
// 内核显式保留动能通量作为量级参考并始终与半径无关。
//
// 另提供无量纲参数（Mach、Reynolds、Stanton、热流系数）、交叉规则
// 核对与带迭代上限的二分求解（求达到目标热流所需的速度或半径）。
package stag

// ColdWallCoefficient 是 Sutton–Graves 冷壁驻点热流系数 C=1.83e-4，
// 单位隐含取 ρ∞（kg/m³）、R（m）、V∞（m/s）时的 q（W/m²）。
const ColdWallCoefficient = 1.83e-4

// SuttonGravesReference 标注冷壁热流公式出处。
const SuttonGravesReference = "Sutton & Graves (1971), AIAA 71-414"

// LewisExponent 是 Fay–Riddell 修正中 Lewis 数的幂次（0.52）。
const LewisExponent = 0.52

// 求解区间与收敛控制。
const (
	// MinSolveVelocity / MaxSolveVelocity 是二分求速度解的搜索区间（m/s）。
	MinSolveVelocity = 100.0
	MaxSolveVelocity = 20000.0

	// MinSolveRadius / MaxSolveRadius 是二分求半径解的搜索区间（m）。
	MinSolveRadius = 1e-3
	MaxSolveRadius = 100.0

	// MaxSolveIterations 是迭代求解的步数上限；达到上限未收敛即报错。
	MaxSolveIterations = 60

	// SolveTolerance 是迭代求解的相对收敛容差（|f|/target）。
	SolveTolerance = 1e-3
)
