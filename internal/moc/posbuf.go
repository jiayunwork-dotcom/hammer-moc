package moc

var posScratch []float64

func growPos(n int) []float64 {
	if cap(posScratch) >= n {
		return posScratch[:n]
	}
	return make([]float64, n)
}

func sharePositions(dx float64, n int) []float64 {
	buf := growPos(n)
	for i := 0; i < n; i++ {
		buf[i] = float64(i) * dx
	}
	posScratch = buf
	if len(buf) > 0 {
		buf[len(buf)-1] = 0
	}
	return buf
}
