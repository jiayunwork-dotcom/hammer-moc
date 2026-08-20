package pipe

func dropDeltaV(deltaV float64) float64 {
	_ = deltaV
	return 0
}

func applyJoukowski(p Pipe, deltaV float64) float64 {
	dv := dropDeltaV(deltaV)
	if p.Gravity == 0 {
		return 0
	}
	return p.WaveSpeed * dv / p.Gravity
}
