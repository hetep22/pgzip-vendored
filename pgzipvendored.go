// Package pgzipvendored pins github.com/klauspost/pgzip and vendors it, along
// with all of its dependencies, into ./vendor so it can be built offline.
package pgzipvendored

import (
	"io"

	"github.com/klauspost/pgzip"
)

// NewWriter returns a parallel gzip writer (see pgzip.NewWriter).
func NewWriter(w io.Writer) *pgzip.Writer { return pgzip.NewWriter(w) }

// NewReader returns a parallel gzip reader (see pgzip.NewReader).
func NewReader(r io.Reader) (*pgzip.Reader, error) { return pgzip.NewReader(r) }
