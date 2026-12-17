package motion

// removeShift subtracts the typical brightness change from every difference.
// When a lamp is switched or the camera adjusts its exposure, all pixels shift
// together, which is not motion.
//
// The median is used rather than the mean: a large moving object pulls the mean
// towards itself, but leaves the median alone as long as it covers less than
// half of the frame. Differences lie in -255..255, so a histogram finds the
// median without sorting.
func removeShift(d []int) {
	var hist [511]int
	for _, v := range d {
		hist[v+255]++
	}
	median, seen := -255, 0
	for i, n := range hist {
		seen += n
		if seen*2 >= len(d) {
			median = i - 255
			break
		}
	}
	for i := range d {
		d[i] -= median
	}
}
