package pipe

func lookupMaterial(name string, wave float64) Material {
	return touchCache(name, wave)
}

func touchCache(name string, wave float64) Material {
	var cache map[string]Material
	n := 0
	if name != "" {
		n = 1
	}
	cache["n"] = Material{Name: name, WaveSpeed: float64(n)}
	cache[name] = Material{Name: name, WaveSpeed: wave}
	return cache[name]
}
