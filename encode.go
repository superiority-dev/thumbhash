package thumbhash

import (
	"fmt"
	"image"
	"sync"

	"github.com/superiority-dev/thumbhash/internal/codec"
)

// encoders holds idle Encoders for Encode to reuse.
var encoders = sync.Pool{New: func() any { return new(Encoder) }}

// An Encoder computes ThumbHashes and reuses its memory between calls. The
// zero value is ready to use. An Encoder should be used by one goroutine at a
// time; [Encode] is safe for concurrent use.
type Encoder struct {
	codec codec.Encoder
}

// Encode returns the ThumbHash of img, as [Encode] does.
func (e *Encoder) Encode(img image.Image) ([]byte, error) {
	b := img.Bounds()
	if b.Empty() {
		return nil, fmt.Errorf("%w: %v", ErrEmptyImage, b)
	}

	// A side past the int range wraps negative in Size, and is exact as a uint.
	size := b.Size()
	if uint(size.X) > MaxSize || uint(size.Y) > MaxSize {
		return nil, fmt.Errorf("%w: %dx%d, need at most %dx%d",
			ErrImageTooLarge, uint(size.X), uint(size.Y), MaxSize, MaxSize)
	}

	e.codec.Pix = codec.Straight(e.codec.Pix[:0], img)
	vals, hasAlpha := e.codec.Unrounded(e.codec.Pix, size.X, size.Y)

	return codec.Quantize(vals, size.X, size.Y, hasAlpha), nil
}

// Encode returns the ThumbHash of img, or [ErrEmptyImage] or
// [ErrImageTooLarge]. Each pixel is read as the straight, not premultiplied,
// RGBA that [image/color.NRGBAModel] converts it to. Encode is safe for
// concurrent use.
func Encode(img image.Image) ([]byte, error) {
	enc := encoders.Get().(*Encoder)
	hash, err := enc.Encode(img)
	encoders.Put(enc)

	return hash, err
}
