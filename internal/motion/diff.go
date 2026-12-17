// Package motion detects movement by frame differencing: if nothing moves,
// consecutive frames are nearly identical.
package motion

import (
	"fmt"
	"image"
)

// diff returns cur minus prev for every pixel, row by row. The result is
// signed: positive means the pixel got brighter.
func diff(prev, cur *image.Gray) ([]int, error) {
	size := cur.Rect.Size()
	if prev.Rect.Size() != size {
		return nil, fmt.Errorf("motion: frame size changed from %v to %v", prev.Rect.Size(), size)
	}
	if size.X == 0 || size.Y == 0 {
		return nil, fmt.Errorf("motion: empty frame")
	}
	d := make([]int, 0, size.X*size.Y)
	for y := range size.Y {
		// Stride can exceed the width (for example in sub-images), so index
		// each row separately.
		p := prev.Pix[y*prev.Stride:][:size.X]
		c := cur.Pix[y*cur.Stride:][:size.X]
		for x := range c {
			d = append(d, int(c[x])-int(p[x]))
		}
	}
	return d, nil
}
