// Package libdeflate is a thin wrapper around https://github.com/ebiggers/libdeflate
package libdeflate

/*
#cgo pkg-config: libdeflate
#include <libdeflate.h>
*/
import "C"

import (
	"runtime"
	"sync"
	"unsafe"
)

// TODO: look into cgo linking stuff more
// above preamble uses libdeflate as a system library (if it exists)
// could include the .a file and then do the following:
/*
#cgo pkg-config: libdeflate
#cgo LDFLAGS: -L${SRCDIR}/libdeflate-1.25/build/libdeflate.a
#include <libdeflate.h>
*/

type CompressionLevel int

const (
	NoCompression      CompressionLevel = 0
	DefaultCompression CompressionLevel = 6
	MaxCompression     CompressionLevel = 12
)

type Format int

const (
	Deflate Format = iota
	Zlib
	Gzip
)

type libdeflateResult int

const (
	success libdeflateResult = 0
	badData libdeflateResult = 1
	// code 2 (short output) is not possible with the way the library is used here
	insufficientSpace libdeflateResult = 3
)

func (r libdeflateResult) asError() error {
	switch r {
	case success:
		return nil
	case badData:
		return ErrBadData
	case insufficientSpace:
		return ErrInsufficientSpace
	default:
		// should be unreachable
		panic("unexpected libdeflate result")
	}
}

type Decompressor struct {
	dc       *C.struct_libdeflate_decompressor
	freeOnce *sync.Once
	isClosed bool
}

func NewDecompressor() (*Decompressor, error) {
	dc := C.libdeflate_alloc_decompressor()
	if dc == nil {
		return nil, ErrAlloc
	}
	decomp := &Decompressor{
		dc:       dc,
		freeOnce: &sync.Once{},
	}

	if cleanupEnabled {
		// automatic cleanup because i am paranoid about leaking memory out of the gcs reach
		// it would never matter for my use case but i don't like the idea
		runtime.AddCleanup(decomp, func(once *sync.Once) {
			once.Do(func() {
				if dc != nil {
					C.libdeflate_free_decompressor(dc)
				}
			})
		}, decomp.freeOnce)
	}
	return decomp, nil
}

func (d *Decompressor) Close() error {
	if d.isClosed || d.dc == nil {
		return nil
	}
	d.isClosed = true
	d.freeOnce.Do(func() { C.libdeflate_free_decompressor(d.dc) })
	d.dc = nil
	return nil
}

func (d *Decompressor) Decompress(dst, src []byte, f Format) (bytesIn, bytesOut int, err error) {
	if d.isClosed {
		return 0, 0, ErrClosed
	}
	if len(src) == 0 {
		return 0, 0, ErrNoData
	}
	if len(dst) == 0 {
		return 0, 0, ErrNoOutputBuffer
	}

	var actualIn C.size_t
	var actualOut C.size_t
	var result uint32

	switch f {
	case Zlib:
		result = C.libdeflate_zlib_decompress_ex(
			d.dc,
			unsafe.Pointer(&src[0]),
			C.size_t(len(src)),
			unsafe.Pointer(&dst[0]),
			C.size_t(len(dst)),
			&actualIn,
			&actualOut,
		)
	case Gzip:
		result = C.libdeflate_gzip_decompress_ex(
			d.dc,
			unsafe.Pointer(&src[0]),
			C.size_t(len(src)),
			unsafe.Pointer(&dst[0]),
			C.size_t(len(dst)),
			&actualIn,
			&actualOut,
		)
	case Deflate:
		result = C.libdeflate_deflate_decompress_ex(
			d.dc,
			unsafe.Pointer(&src[0]),
			C.size_t(len(src)),
			unsafe.Pointer(&dst[0]),
			C.size_t(len(dst)),
			&actualIn,
			&actualOut,
		)
	default:
		panic(ErrInvalidFormat)
	}

	err = libdeflateResult(result).asError()
	if err != nil {
		return 0, 0, err
	}

	return int(actualIn), int(actualOut), nil
}

type Compressor struct {
	c        *C.struct_libdeflate_compressor
	freeOnce *sync.Once
	level    CompressionLevel
	isClosed bool
}

func NewCompressorLevel(l CompressionLevel) (*Compressor, error) {
	if l < NoCompression || l > MaxCompression {
		return nil, ErrInvalidLevel
	}
	c := C.libdeflate_alloc_compressor(C.int(l))
	if c == nil {
		return nil, ErrAlloc
	}
	comp := &Compressor{
		c:        c,
		level:    l,
		freeOnce: &sync.Once{},
	}

	if cleanupEnabled {
		runtime.AddCleanup(comp, func(once *sync.Once) {
			once.Do(func() { C.libdeflate_free_compressor(c) })
		}, comp.freeOnce)
	}
	return comp, nil
}

func NewCompressor() (*Compressor, error) {
	return NewCompressorLevel(DefaultCompression)
}

func (c *Compressor) CompressionLevel() CompressionLevel {
	return c.level
}

func (c *Compressor) Compress(dst, src []byte, f Format) (bytesOut int, err error) {
	if c.isClosed {
		panic(ErrClosed)
	}
	if len(src) == 0 {
		return 0, ErrNoData
	}
	if len(dst) == 0 {
		return 0, ErrNoOutputBuffer
	}
	var res C.size_t
	switch f {
	case Zlib:
		res = C.libdeflate_zlib_compress(
			c.c,
			unsafe.Pointer(&src[0]),
			C.size_t(len(src)),
			unsafe.Pointer(&dst[0]),
			C.size_t(len(dst)),
		)
	case Gzip:
		res = C.libdeflate_gzip_compress(
			c.c,
			unsafe.Pointer(&src[0]),
			C.size_t(len(src)),
			unsafe.Pointer(&dst[0]),
			C.size_t(len(dst)),
		)
	case Deflate:
		res = C.libdeflate_deflate_compress(
			c.c,
			unsafe.Pointer(&src[0]),
			C.size_t(len(src)),
			unsafe.Pointer(&dst[0]),
			C.size_t(len(dst)),
		)
	default:
		panic(ErrInvalidFormat)
	}

	if int(res) == 0 {
		return 0, ErrCompressFailed
	} else {
		return int(res), nil
	}
}

func (c *Compressor) Bound(n int, f Format) int {
	// if the compressor is closed (or the internal pointer is nil for any other reason),
	// this will return a general bound (see libdeflate docstrings)
	var res C.size_t
	switch f {
	case Zlib:
		res = C.libdeflate_zlib_compress_bound(
			c.c,
			C.size_t(n),
		)
	case Gzip:
		res = C.libdeflate_gzip_compress_bound(
			c.c,
			C.size_t(n),
		)
	case Deflate:
		res = C.libdeflate_deflate_compress_bound(
			c.c,
			C.size_t(n),
		)
	default:
		panic(ErrInvalidFormat)
	}
	return int(res)
}

func (c *Compressor) Close() error {
	if c.isClosed || c.c == nil {
		return nil
	}
	c.isClosed = true
	c.freeOnce.Do(func() {
		C.libdeflate_free_compressor(c.c)
	})
	c.c = nil
	return nil
}
