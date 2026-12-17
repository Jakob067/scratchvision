// Package imgutil prepares images for the detectors: grayscale, cropping and
// shrinking.
package imgutil

import "image"

// Gray converts img to grayscale and keeps its bounds.
//
// JPEG photos decode to image.YCbCr: one brightness channel (Y) plus two
// colour channels. Y already is the brightness, so it is copied directly.
// Other images go through the standard luma formula, which weighs green most
// because the eye is most sensitive to it.
func Gray(img image.Image) *image.Gray {
	b := img.Bounds()
	g := image.NewGray(b)
	if yc, ok := img.(*image.YCbCr); ok {
		for y := b.Min.Y; y < b.Max.Y; y++ {
			copy(g.Pix[g.PixOffset(b.Min.X, y):][:b.Dx()], yc.Y[yc.YOffset(b.Min.X, y):][:b.Dx()])
		}
		return g
	}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			g.Set(x, y, img.At(x, y)) // Set converts with color.GrayModel
		}
	}
	return g
}
