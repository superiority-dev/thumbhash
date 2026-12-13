package codec

import (
	"math"
	"sync/atomic"

	"github.com/superiority-dev/thumbhash/internal/fdlibm"
	"github.com/superiority-dev/thumbhash/internal/format"
)

const (
	// cosStride is the number of slots a pixel's cosines along x take:
	// [format.LumLong], padded to a power of two.
	cosStride = 8
	// cosMask keeps an index inside one pixel's slots.
	cosMask = cosStride - 1
)

// The cosines of each side length, built on first use and then shared. A
// table is stored only once complete; when two calls build the same one, both
// use the first stored.
var (
	encodeCache [format.MaxSize + 1]atomic.Pointer[encodeTables]
	decodeCache [DecodedSize + 1]atomic.Pointer[decodeTables]
)

// encodeTables holds one side length's encoder cosines for [format.LumLong]
// components, fx padded to cosStride a pixel.
type encodeTables struct{ fx, fy []float64 }

// decodeTables holds one side length's decoder cosines, a row per pixel.
type decodeTables struct {
	fx, fy [][cosStride]float64
}

// encodeCosines returns the encoder's cosines for side n: fx[i*cosStride+c] and
// fy[c*n+i] are both the cosine of [math.Pi]/n*c*(i+0.5), multiplied in that
// order.
func encodeCosines(n int) *encodeTables {
	if t := encodeCache[n].Load(); t != nil {
		return t
	}

	t := &encodeTables{fx: make([]float64, cosStride*n), fy: make([]float64, format.LumLong*n)}
	for i := range n {
		for c := range format.LumLong {
			v := fdlibm.Cos(math.Pi / float64(n) * float64(c) * (float64(i) + 0.5))
			t.fx[i*cosStride+c], t.fy[c*n+i] = v, v
		}
	}

	if !encodeCache[n].CompareAndSwap(nil, t) {
		t = encodeCache[n].Load()
	}

	return t
}

// decodeCosines returns the decoder's cosines for side n: fx[i][c] is the
// cosine of [math.Pi]/n*(i+0.5)*c, multiplied in that order, and fy[i][c] is
// twice it.
func decodeCosines(n int) *decodeTables {
	if t := decodeCache[n].Load(); t != nil {
		return t
	}

	t := &decodeTables{fx: make([][cosStride]float64, n), fy: make([][cosStride]float64, n)}
	for i := range n {
		for c := range format.LumLong {
			v := fdlibm.Cos(math.Pi / float64(n) * (float64(i) + 0.5) * float64(c))
			t.fx[i][c], t.fy[i][c] = v, v*2
		}
	}

	if !decodeCache[n].CompareAndSwap(nil, t) {
		t = decodeCache[n].Load()
	}

	return t
}
