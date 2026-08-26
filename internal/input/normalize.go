package input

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

func RequiredFields() []string {
	return []string{"radius_m", "rho_inf", "velocity_ms"}
}

func (in *Input) HasDefaultsApplied() bool {
	return in.TInf > 0 && in.TWall > 0 && in.Lewis > 0
}
