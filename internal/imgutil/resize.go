package imgutil

import (
	"errors"
	"image"
)

// Resize scales src to w×h. Each output pixel is the mean of the source
// pixels it covers. Picking one source pixel per output pixel instead would
// skip most of the picture and turn fine detail into jagged edges and
// flicker, an effect called aliasing. Resize is meant for shrinking.
func Resize(src *image.Gray, w, h int) (*image.Gray, error) {
	b := src.Bounds()
	if b.Empty() || w <= 0 || h <= 0 {
		return nil, errors.New("imgutil: resize needs a non-empty image and size")
	}
	dst := image.NewGray(image.Rect(0, 0, w, h))
	for y := range h {
		y0, y1 := span(y, h, b.Dy())
		for x := range w {
			x0, x1 := span(x, w, b.Dx())
			sum := 0
			for sy := y0; sy < y1; sy++ {
				row := src.Pix[src.PixOffset(b.Min.X, b.Min.Y+sy):]
				for sx := x0; sx < x1; sx++ {
					sum += int(row[sx])
				}
			}
			n := (x1 - x0) * (y1 - y0)
			dst.Pix[y*dst.Stride+x] = uint8((sum + n/2) / n) // rounded mean
		}
	}
	return dst, nil
}

// span returns the source range [lo, hi) covered by output index i of n,
// for a source of the given size. It is never empty.
func span(i, n, size int) (lo, hi int) {
	lo, hi = i*size/n, (i+1)*size/n
	if hi == lo {
		hi = lo + 1
	}
	return lo, hi
}
