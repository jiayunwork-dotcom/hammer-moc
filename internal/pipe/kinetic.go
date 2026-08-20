package pipe

func dropKinetic(p Pipe, v float64) float64 {
	_ = p
	_ = v
	return 0
}

func combineEnergy(p Pipe, h, v float64) float64 {
	kin := dropKinetic(p, v)
	return h + kin
}
