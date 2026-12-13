package testimage

import (
	"image"
	"image/color"
)

// The offset family tests images whose bounds do not start at (0, 0). Each is
// cut from a bigger noise image: it starts at offsetMin, and the bigger image
// extends offsetMargin past its right and bottom edges.
var offsetMin, offsetMargin = image.Pt(5, 3), image.Pt(4, 4)

// alphaMode is how a test image draws each pixel's alpha. Its name appears in
// case IDs, as in noise/alpha-any/32x24.
type alphaMode uint8

const (
	opaque alphaMode = iota
	alphaAny
	alphaBinary
	alpha1or254
)

func (m alphaMode) String() string {
	return [...]string{"opaque", "alpha-any", "alpha-binary", "alpha-1-254"}[m]
}

// pick draws one pixel's alpha from r; opaque draws nothing.
func (m alphaMode) pick(r *splitMix) uint8 {
	switch m {
	case alphaAny:
		return r.byte()
	case alphaBinary:
		return 255 * (r.byte() & 1)
	case alpha1or254:
		return 1 + 253*(r.byte()&1)
	}

	return 255
}

func solid(size image.Point, c color.NRGBA) func() image.Image {
	return func() image.Image { return fill(size, flat(c)) }
}

// premultiplied builds an image of c at the given size, stored as
// premultiplied RGBA.
func premultiplied(size image.Point, c color.NRGBA) func() image.Image {
	return func() image.Image { return convert(kindRGBA, fill(size, flat(c))) }
}

// split builds pair[0] over the first half of size and pair[1] over the rest,
// split top from bottom if vertical and left from right otherwise.
func split(size image.Point, pair [2]color.NRGBA, vertical bool) func() image.Image {
	return func() image.Image {
		return fill(size, func(x, y int) color.NRGBA {
			i, n := x, size.X
			if vertical {
				i, n = y, size.Y
			}

			if i < n/2 {
				return pair[0]
			}

			return pair[1]
		})
	}
}

// graded builds a gradient of the given size with the given alpha, or opaque
// if nil.
func graded(size image.Point, alpha func(x, y int) uint8) func() image.Image {
	return func() image.Image { return fill(size, gradient(size, alpha)) }
}

// alphaAcross ramps alpha from 0 to 255 left to right across size.
func alphaAcross(size image.Point) func(x, y int) uint8 {
	return func(x, _ int) uint8 { return ramp(x, size.X) }
}

// alphaDown ramps alpha from 0 to 255 top to bottom across size.
func alphaDown(size image.Point) func(x, y int) uint8 {
	return func(_, y int) uint8 { return ramp(y, size.Y) }
}

// noisy builds an image of the given size holding uniform noise seeded by
// that size.
func noisy(size image.Point, mode alphaMode) func() image.Image {
	return func() image.Image { return fill(size, noise(sizeSeed(size), mode)) }
}

// typed builds the noisy image of the same size and alpha stored as kind.
func typed(kind imageKind, size image.Point, mode alphaMode) func() image.Image {
	return func() image.Image { return convert(kind, fill(size, noise(sizeSeed(size), mode))) }
}

// noise16 builds an image of the given size and 16-bit kind holding uniform
// 16-bit noise.
func noise16(kind imageKind, size image.Point) func() image.Image {
	return func() image.Image {
		r := newSplitMix(noise16Seed)
		b := image.Rectangle{Max: size}

		switch kind {
		case kindRGBA64:
			img := image.NewRGBA64(b)

			// Premultiplied, so no color channel exceeds alpha.
			for y := range size.Y {
				for x := range size.X {
					a := r.word()
					channel := func() uint16 { return uint16(uint32(r.word()) % (uint32(a) + 1)) }
					red, green, blue := channel(), channel(), channel()
					img.SetRGBA64(x, y, color.RGBA64{R: red, G: green, B: blue, A: a})
				}
			}

			return img
		case kindNRGBA64:
			img := image.NewNRGBA64(b)
			r.read(img.Pix)

			return img
		case kindGray16:
			img := image.NewGray16(b)
			r.read(img.Pix)

			return img
		case kindAlpha16:
			img := image.NewAlpha16(b)
			r.read(img.Pix)

			return img
		}

		panic("testimage: noise16 of an 8-bit kind")
	}
}

// offset builds a noise sub-image of the given size and kind.
func offset(kind imageKind, size image.Point, mode alphaMode) func() image.Image {
	return func() image.Image {
		sub := image.Rectangle{Min: offsetMin, Max: offsetMin.Add(size)}
		full := convert(kind, fill(sub.Max.Add(offsetMargin), noise(offsetSeed, mode)))

		return full.(interface {
			SubImage(image.Rectangle) image.Image
		}).SubImage(sub)
	}
}

func fill(size image.Point, at func(x, y int) color.NRGBA) *image.NRGBA {
	img := image.NewNRGBA(image.Rectangle{Max: size})

	for y := range size.Y {
		for x := range size.X {
			img.SetNRGBA(x, y, at(x, y))
		}
	}

	return img
}

func flat(c color.NRGBA) func(int, int) color.NRGBA {
	return func(int, int) color.NRGBA { return c }
}

func noise(seed uint64, mode alphaMode) func(int, int) color.NRGBA {
	r := newSplitMix(seed)

	return func(int, int) color.NRGBA {
		return color.NRGBA{R: r.byte(), G: r.byte(), B: r.byte(), A: mode.pick(r)}
	}
}

// gradient ramps red across, green down and blue along the diagonal of size.
// A nil alpha means opaque.
func gradient(size image.Point, alpha func(x, y int) uint8) func(int, int) color.NRGBA {
	return func(x, y int) color.NRGBA {
		c := color.NRGBA{R: ramp(x, size.X), G: ramp(y, size.Y), B: ramp(x+y, size.X+size.Y-1), A: 255}
		if alpha != nil {
			c.A = alpha(x, y)
		}

		return c
	}
}

func gray(y uint8) color.NRGBA {
	return color.NRGBA{R: y, G: y, B: y, A: 255}
}

// ramp maps i in [0, n) onto [0, 255].
func ramp(i, n int) uint8 {
	if n <= 1 {
		return 0
	}

	return uint8(i * 255 / (n - 1))
}

func sizeSeed(size image.Point) uint64 {
	return uint64(size.X)<<8 | uint64(size.Y)
}
