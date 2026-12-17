package motion

// countChanged counts pixels that differ by more than threshold. Camera sensors
// are noisy, so small differences occur even in a perfectly still scene.
func countChanged(d []int, threshold int) int {
	n := 0
	for _, v := range d {
		if v > threshold || v < -threshold {
			n++
		}
	}
	return n
}

// score is the fraction of changed pixels, from 0 to 1. Unlike a raw count it
// does not depend on the frame size.
func score(d []int, threshold int) float64 {
	return float64(countChanged(d, threshold)) / float64(len(d))
}
