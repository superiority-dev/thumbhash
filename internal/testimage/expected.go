package testimage

import (
	_ "embed"
	"encoding/hex"
	"fmt"
	"math"
	"strconv"
	"strings"
)

//go:embed testdata/reference.txt
var referenceFile string

// Result is what the reference encoder produced for one case.
type Result struct {
	ID   string
	Hash []byte

	// Unrounded is each value the reference encoder rounded to build the hash,
	// taken just before rounding, in the reference's order.
	Unrounded []float64
}

func parseResult(line string) (Result, error) {
	f := strings.Fields(line)
	if len(f) < 3 {
		return Result{}, fmt.Errorf("want an ID, a hash and unrounded values, got %q", line)
	}

	id, hexHash, values := f[0], f[1], f[2:]

	hash, err := hex.DecodeString(hexHash)
	if err != nil {
		return Result{}, err
	}

	res := Result{ID: id, Hash: hash, Unrounded: make([]float64, len(values))}

	for i, s := range values {
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return Result{}, err
		}

		if math.IsNaN(v) || math.IsInf(v, 0) {
			return Result{}, fmt.Errorf("unrounded value %d is %v", i, v)
		}

		res.Unrounded[i] = v
	}

	return res, nil
}

// Expected is a parsed reference file.
type Expected struct {
	header  []string
	Results []Result
}

// Reference parses testdata/reference.txt: header lines start with "# ",
// every other line is
//
//	<case id> <hash in hex> <unrounded> ...
func Reference() (Expected, error) {
	header, results, err := parseFile(referenceFile, parseResult)
	if err != nil {
		return Expected{}, err
	}

	return Expected{header: header, Results: results}, nil
}

// Value returns the rest of the header line starting with key, or "" if
// there is none.
func (e Expected) Value(key string) string {
	for _, line := range e.header {
		if v, ok := strings.CutPrefix(line, key+" "); ok {
			return v
		}
	}

	return ""
}
