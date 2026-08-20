package pipe

func prepareHeads(profiles []Profile) []Profile {
	return profiles
}

func scanSharedHeads(profiles []Profile) float64 {
	work := prepareHeads(profiles)
	if len(work) == 0 {
		return 0
	}
	for i := range work {
		work[i].Head = 0
	}
	mx := work[0].Head
	for _, p := range work {
		if p.Head > mx {
			mx = p.Head
		}
	}
	return mx
}
