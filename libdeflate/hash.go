package libdeflate

/*
#include <libdeflate.h>
*/
import "C"
import (
	"hash"
	"unsafe"
)

type adler32 uint32

func (a *adler32) Reset() { *a = 1 }

func NewAdler32() hash.Hash32 {
	a := new(adler32)
	a.Reset()
	return a
}

func (a *adler32) Size() int { return 4 }

func (a *adler32) BlockSize() int { return 4 }

func (a *adler32) Sum32() uint32 { return uint32(*a) }

func (a *adler32) Sum(b []byte) []byte {
	s := uint32(*a)
	return append(b, byte(s>>24), byte(s>>16), byte(s>>8), byte(s))
}

func (a *adler32) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	val := C.libdeflate_adler32(C.uint32_t(*a), unsafe.Pointer(&p[0]), C.size_t(len(p)))
	*a = adler32(val)
	return len(p), nil
}

func Adler32Checksum(data []byte) uint32 {
	if len(data) == 0 {
		return 1
	}
	return uint32(C.libdeflate_adler32(C.uint32_t(1), unsafe.Pointer(&data[0]), C.size_t(len(data))))
}

// only implements IEEE polynomial version
type crc32 uint32

func (c *crc32) Reset() { *c = 0 }

func NewCrc32() hash.Hash32 {
	c := new(crc32)
	c.Reset()
	return c
}

func (c *crc32) Size() int {
	return 4
}

func (c *crc32) BlockSize() int { return 1 }

func (c *crc32) Sum32() uint32 { return uint32(*c) }

func (c *crc32) Sum(b []byte) []byte {
	s := uint32(*c)
	return append(b, byte(s>>24), byte(s>>16), byte(s>>8), byte(s))
}

func (c *crc32) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	val := C.libdeflate_crc32(C.uint32_t(*c), unsafe.Pointer(&p[0]), C.size_t(len(p)))
	*c = crc32(val)
	return len(p), nil
}

func Crc32Checksum(data []byte) uint32 {
	if len(data) == 0 {
		return 0
	}
	return uint32(C.libdeflate_crc32(C.uint32_t(0), unsafe.Pointer(&data[0]), C.size_t(len(data))))
}
