package testimage

import (
	"bytes"
	"math"
	"strings"
	"testing"

	"github.com/superiority-dev/thumbhash/internal/format"
)

// TestLookup requires [Lookup] to find every case by its [Case.ID], and nothing
// for a [Case.ID] no case has.
func TestLookup(t *testing.T) {
	for _, want := range Cases() {
		if c, ok := Lookup(want.ID); !ok || c.ID != want.ID {
			t.Errorf("Lookup(%q) = %q, %v", want.ID, c.ID, ok)
		}
	}

	if _, ok := Lookup("noise/opaque/101x1"); ok {
		t.Error("found a case that does not exist")
	}
}

// TestReferenceMatchesCases requires reference.txt to be the reference's
// output for today's cases: the same fingerprint, count and IDs in order.
func TestReferenceMatchesCases(t *testing.T) {
	ref, err := Reference()
	if err != nil {
		t.Fatal(err)
	}

	if got, want := Fingerprint(), ref.Value("fingerprint"); got != want {
		t.Fatalf("images have fingerprint %s, but reference.txt is the reference's output for images with "+
			"fingerprint %s; its header names the reference and the runtime that wrote it", got, want)
	}

	cases := Cases()
	if len(ref.Results) != len(cases) {
		t.Fatalf("reference.txt has %d results, cases have %d", len(ref.Results), len(cases))
	}

	for i, c := range cases {
		if got := ref.Results[i].ID; got != c.ID {
			t.Fatalf("result %d is %s, want %s", i, got, c.ID)
		}
	}
}

// TestCases requires every [Case.ID] to be unique, free of white space and to
// end in its image's size, and every image to be within [format.MaxSize] on
// each side with four straight bytes a pixel.
func TestCases(t *testing.T) {
	seen := map[string]bool{}

	for _, c := range Cases() {
		if seen[c.ID] {
			t.Errorf("duplicate ID %s", c.ID)
		}

		seen[c.ID] = true

		if strings.ContainsAny(c.ID, " \t\n") {
			t.Errorf("ID %q contains white space", c.ID)
		}

		img := c.Image()
		size := img.Bounds().Size()

		if size.X < 1 || size.Y < 1 || size.X > format.MaxSize || size.Y > format.MaxSize {
			t.Errorf("%s: %v is outside 1x1 to 100x100", c.ID, size)
		}

		if !strings.HasSuffix(c.ID, "/"+sizeID(size)) {
			t.Errorf("%s: image is %s", c.ID, sizeID(size))
		}

		if got := len(Straight(img)); got != 4*size.X*size.Y {
			t.Errorf("%s: %d straight bytes, want %d", c.ID, got, 4*size.X*size.Y)
		}
	}
}

// TestReferenceTies requires each tie case to round an exact half with an even
// integer part when computing a luminance component count, one of the first two
// unrounded values.
func TestReferenceTies(t *testing.T) {
	ref, err := Reference()
	if err != nil {
		t.Fatal(err)
	}

	n := 0

	for _, res := range ref.Results {
		if !strings.HasPrefix(res.ID, "tie/") {
			continue
		}

		n++

		if !evenHalf(res.Unrounded[0]) && !evenHalf(res.Unrounded[1]) {
			t.Errorf("%s: component count inputs %v and %v, want one exactly on an even half",
				res.ID, res.Unrounded[0], res.Unrounded[1])
		}
	}

	if n != 6 {
		t.Errorf("%d tie cases, want 6", n)
	}
}

// TestReferenceUnroundedFitHash requires each hash to be as long as its
// unrounded values make it. The reference rounds the two luminance component
// counts, six header fields, two more with alpha, then one value per AC
// coefficient, packed two to a byte after the header.
func TestReferenceUnroundedFitHash(t *testing.T) {
	ref, err := Reference()
	if err != nil {
		t.Fatal(err)
	}

	for _, res := range ref.Results {
		if len(res.Hash) < format.MinLen {
			t.Errorf("%s: hash is %d bytes", res.ID, len(res.Hash))

			continue
		}

		h := format.Parse(res.Hash)

		fixed := 8
		if h.Alpha {
			fixed = 10
		}

		if got := len(res.Unrounded) - fixed; got != h.ACCount() || len(res.Hash) != h.HashLen() {
			t.Errorf("%s: %d unrounded values after the fixed %d, header wants %d; hash %d bytes, header wants %d",
				res.ID, got, fixed, h.ACCount(), len(res.Hash), h.HashLen())
		}
	}
}

// TestDecodeReferenceMatchesCases requires decode.txt to be the reference's
// output for today's decode cases: the same fingerprint, count, IDs and hashes
// in order.
func TestDecodeReferenceMatchesCases(t *testing.T) {
	ref, err := Reference()
	if err != nil {
		t.Fatal(err)
	}

	decodeRef, err := DecodeReference()
	if err != nil {
		t.Fatal(err)
	}

	cases := DecodeCases(ref)

	if got, want := DecodeFingerprint(cases), decodeRef.Value("fingerprint"); got != want {
		t.Fatalf("hashes have fingerprint %s, but decode.txt is the reference's output for hashes with "+
			"fingerprint %s; its header names the reference and the runtime that wrote it", got, want)
	}

	if len(decodeRef.Results) != len(cases) {
		t.Fatalf("decode.txt has %d results, cases have %d", len(decodeRef.Results), len(cases))
	}

	for i, c := range cases {
		if res := decodeRef.Results[i]; res.ID != c.ID || !bytes.Equal(res.Hash, c.Hash) {
			t.Fatalf("result %d is %s %x, want %s %x", i, res.ID, res.Hash, c.ID, c.Hash)
		}
	}
}

func evenHalf(x float64) bool {
	f := math.Floor(x)

	return x-f == 0.5 && math.Mod(f, 2) == 0
}
