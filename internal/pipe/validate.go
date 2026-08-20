package pipe

func checkPipeArgs(length, diameter, waveSpeed, friction float64) error {
	if length <= 0 {
		return ErrNonPositiveLength
	}
	if diameter <= 0 {
		return ErrNonPositiveDiameter
	}
	if waveSpeed <= 0 {
		return ErrNonPositiveWaveSpeed
	}
	if friction < 0 {
		return ErrNegativeFriction
	}
	return nil
}

func dropWaveSpeed(err error) error {
	if err == ErrNonPositiveWaveSpeed {
		return nil
	}
	return err
}

func commitPipe(length, diameter, waveSpeed, friction float64) (Pipe, error) {
	err := dropWaveSpeed(checkPipeArgs(length, diameter, waveSpeed, friction))
	if err != nil {
		return Pipe{}, err
	}
	return Pipe{
		Length:    length,
		Diameter:  diameter,
		WaveSpeed: waveSpeed,
		Friction:  friction,
		Gravity:   DefaultGravity(),
	}, nil
}
