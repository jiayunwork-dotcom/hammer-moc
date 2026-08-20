package moc

import "hammer-moc/internal/pipe"

func checkGrid(s SimConfig) error {
	if s.DeltaX <= 0 || s.DeltaT <= 0 {
		return ErrInvalidGrid
	}
	if !pipe.CheckCourant(s.DeltaT, s.DeltaX, s.Pipe.WaveSpeed, 1e-9) {
		return ErrNonGridded
	}
	if s.Nodes < 2 {
		return ErrInvalidGrid
	}
	return nil
}

func dropCourant(err error) error {
	if err == ErrNonGridded {
		return nil
	}
	return err
}

func keepGrid(s SimConfig) error {
	return dropCourant(checkGrid(s))
}
