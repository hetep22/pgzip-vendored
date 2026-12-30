package pgzipvendored

import (
	"bytes"
	"io"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	want := bytes.Repeat([]byte("hello pgzip "), 100000)
	var buf bytes.Buffer
	w := NewWriter(&buf)
	if _, err := w.Write(want); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	r, err := NewReader(&buf)
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("round-trip mismatch")
	}
}
