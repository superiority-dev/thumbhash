package format_test

import (
	"bytes"
	"testing"

	"github.com/superiority-dev/thumbhash/internal/format"
	"github.com/superiority-dev/thumbhash/internal/testimage"
)

// TestParse requires every test hash, encoded or generated, to pack its
// header back to the same bytes and to be [format.Header.HashLen] bytes long.
func TestParse(t *testing.T) {
	decodeRef, err := testimage.DecodeReference()
	if err != nil {
		t.Fatal(err)
	}

	for _, res := range decodeRef.Results {
		h := format.Parse(res.Hash)

		if got := h.Append(nil); !bytes.Equal(got, res.Hash[:h.Len()]) {
			t.Errorf("%s: header %x packs back to %x", res.ID, res.Hash[:h.Len()], got)
		}

		if h.HashLen() != len(res.Hash) {
			t.Errorf("%s: HashLen %d, hash has %d bytes", res.ID, h.HashLen(), len(res.Hash))
		}
	}
}
