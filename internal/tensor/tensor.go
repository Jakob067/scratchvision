// Package tensor holds multi-dimensional arrays of numbers, the data that
// flows through a neural network.
package tensor

import "fmt"

// Tensor is an n-dimensional array. An image with 8 channels of 32x32 pixels
// has the shape [8, 32, 32]. The numbers are stored in one flat slice in
// row-major order: the last index changes fastest, so the pixels of one row
// lie next to each other in memory.
type Tensor struct {
	Shape []int
	Data  []float64
}

// New returns a tensor of zeros. Like make with a negative length, it panics
// if a dimension is not positive: that is a bug in the calling code.
func New(shape ...int) *Tensor {
	return &Tensor{Shape: append([]int(nil), shape...), Data: make([]float64, Size(shape))}
}

// Size is the number of elements a tensor of the given shape holds.
func Size(shape []int) int {
	n := 1
	for _, d := range shape {
		if d <= 0 {
			panic(fmt.Sprintf("tensor: invalid shape %v", shape))
		}
		n *= d
	}
	return n
}

// Clone returns an independent copy.
func (t *Tensor) Clone() *Tensor {
	c := New(t.Shape...)
	copy(c.Data, t.Data)
	return c
}

// Zero sets every element to 0.
func (t *Tensor) Zero() {
	clear(t.Data)
}

// Index returns the position of an element in Data. For shape [C, H, W] the
// element (c, y, x) is at (c*H + y)*W + x. It panics if idx does not fit the
// shape.
func (t *Tensor) Index(idx ...int) int {
	if len(idx) != len(t.Shape) {
		panic(fmt.Sprintf("tensor: %d indices for shape %v", len(idx), t.Shape))
	}
	i := 0
	for d, n := range t.Shape {
		if idx[d] < 0 || idx[d] >= n {
			panic(fmt.Sprintf("tensor: index %v out of range for shape %v", idx, t.Shape))
		}
		i = i*n + idx[d]
	}
	return i
}

// At returns the element at idx.
func (t *Tensor) At(idx ...int) float64 { return t.Data[t.Index(idx...)] }

// Set stores v at idx.
func (t *Tensor) Set(v float64, idx ...int) { t.Data[t.Index(idx...)] = v }
