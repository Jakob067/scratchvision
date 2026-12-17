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
