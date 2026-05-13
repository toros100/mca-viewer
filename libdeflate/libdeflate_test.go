package libdeflate

import (
	"bytes"
	"compress/zlib"
	_ "embed"
	"errors"
	"slices"
	"testing"
)

// TODO: more tests (compression, different types, errors)

// zlib compressed data (one chunk)
//
//go:embed testdata/465-compressed.dat
var data []byte

const expectedDecompressedLen = 30693

func TestDecompressZlib(t *testing.T) {
	d, err := NewDecompressor()
	if err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, expectedDecompressedLen)
	_, o, err := d.Decompress(buf, data, Zlib)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if o != expectedDecompressedLen {
		t.Fatalf("expected decompressed len %d , got %d", expectedDecompressedLen, o)
	}

	zr, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("internal error: %v", err)
	}

	b := bytes.NewBuffer(nil)
	n, err := b.ReadFrom(zr)

	if err != nil || int(n) != expectedDecompressedLen {
		t.Fatalf("internal error: %v", err)
	}

	if !slices.Equal(b.Bytes(), buf) {
		t.Fatal("decompressed data did not match")
	}

	buf = buf[:expectedDecompressedLen-1]
	_, _, err = d.Decompress(buf, data, Zlib)
	if !errors.Is(err, ErrInsufficientSpace) {
		t.Fatalf("expected ErrInsufficientSpace, got %v", err)
	}
}

func BenchmarkDecompressStdlib(b *testing.B) {
	b.SetBytes(int64(expectedDecompressedLen))
	b.StopTimer()
	buf := bytes.NewBuffer(make([]byte, 0, expectedDecompressedLen))
	zr, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		b.Fatal(err)
	}
	defer zr.Close()
	b.StartTimer()

	for b.Loop() {
		_, err = buf.ReadFrom(zr)
		if err != nil {
			b.Fatal(err)
		}

		b.StopTimer()
		buf.Reset()
		res := zr.(zlib.Resetter)
		err = res.Reset(bytes.NewReader(data), nil)
		if err != nil {
			b.Fatal(err)
		}
		b.StartTimer()
	}
}

func BenchmarkDecompressLibdeflate(b *testing.B) {
	b.SetBytes(int64(expectedDecompressedLen))
	b.StopTimer()
	d, err := NewDecompressor()
	if err != nil {
		b.Fatal(err)
	}
	buf := make([]byte, expectedDecompressedLen)
	b.StartTimer()

	for b.Loop() {
		_, _, err := d.Decompress(buf, data, Zlib)
		if err != nil {
			b.Fatal(err)
		}
	}
}
