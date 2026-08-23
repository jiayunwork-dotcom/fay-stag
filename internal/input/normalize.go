package input

// ApplyDefaults 把算例中未显式给出的可选项补齐默认值并返回自身。
//
// 约定：半径、密度、速度必须在 JSON 中显式给出（校验阶段检查）；
// 温度与 Lewis 数采用 <=0 即"未给出"的口径，非正视为缺失并回填
// 默认值，使后续校验与核算无需再区分"缺失"与"显式正数"。
func (in *Input) ApplyDefaults() *Input {
	if in.TInf <= 0 {
		in.TInf = DefaultTInf
	}
	if in.TWall <= 0 {
		in.TWall = DefaultTWall
	}
	if in.Lewis <= 0 {
		in.Lewis = DefaultLewis
	}
	return in
}

// RequiredFields 返回必须由用户显式给出的三个物理量名。
// 它们在 Validate 中必须为正，不允许使用默认值代替。
func RequiredFields() []string {
	return []string{"radius_m", "rho_inf", "velocity_ms"}
}

// HasDefaultsApplied 报告温度与 Lewis 数是否已全部为正（即默认已补齐）。
func (in *Input) HasDefaultsApplied() bool {
	return in.TInf > 0 && in.TWall > 0 && in.Lewis > 0
}
