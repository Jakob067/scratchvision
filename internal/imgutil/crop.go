package imgutil

import "image"

// CenterCrop returns the largest rectangle with aspect ratio w:h centred in
// r. Cropping keeps proportions intact; stretching a 4:3 photo to 16:9 would
// make people look wider than they are.
func CenterCrop(r image.Rectangle, w, h int) image.Rectangle {
	dx, dy := r.Dx(), r.Dy()
	if dx*h > dy*w { // too wide: trim left and right
		nw := dy * w / h
		x0 := r.Min.X + (dx-nw)/2
		return image.Rect(x0, r.Min.Y, x0+nw, r.Max.Y)
	}
	nh := dx * h / w // too tall: trim top and bottom
	y0 := r.Min.Y + (dy-nh)/2
	return image.Rect(r.Min.X, y0, r.Max.X, y0+nh)
}
