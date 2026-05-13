package chunk

import (
	"math/bits"
	"unsafe"
)

const last9Mask = (uint64(1) << 9) - 1

// returns the number of bits required to index into a slice/array of length l >= 0
// (undefined behavior for l < 0)
func bitsRequired(l int) int {
	if l == 0 {
		return 0
	}
	return bits.Len(uint(l - 1))
}

type UnsafePackedBitsView struct {
	uints    []uint64
	bitwidth uint16
}

func NewUnsafePackedBitsView(data []byte, bitwidth int) *UnsafePackedBitsView {
	if bitwidth < 1 || bitwidth > 12 {
		panic("bitwidth must be between 1 and 12") // (for minecraft data)
	}
	return &UnsafePackedBitsView{
		uints:    UnsafeUint64Slice(data),
		bitwidth: uint16(bitwidth),
	}
}

func (v *UnsafePackedBitsView) Load(data []byte, bitwidth int) {
	if bitwidth < 1 || bitwidth > 12 {
		panic("bitwidth must be between 1 and 12") // (for minecraft data)
	}
	v.uints = UnsafeUint64Slice(data)
	v.bitwidth = uint16(bitwidth)
}

func (v *UnsafePackedBitsView) Get(idx uint16) uint16 {
	b := v.bitwidth
	// WARNING: see below
	return uint16((bits.ReverseBytes64(v.uints[idx/(64/b)]) >> uint(b*(idx%(64/b)))) & (1<<uint64(b) - 1))
}

func UnsafeUnpackHeightmap(newData []byte, arr *[256]uint16) {
	uints := UnsafeUint64Slice(newData)
	_ = uints[36]
	_ = arr[0]
	for i := range 37 {
		// WARNING: this assumes a little endian system
		// (numbers are stored as big endian in java edition nbt, we reinterprete these bytes as uint64 with unsafe and
		// because the system is little endian, we still have to reverse the bytes to get the intended value)
		val := bits.ReverseBytes64(uints[i])
		for j := 0; j < 7 && i*7+j < 256; j++ {
			arr[i*7+j] = uint16(val & last9Mask)
			val >>= 9
		}
	}
}

func UnsafeUint64Slice(data []byte) []uint64 {
	if len(data)%8 != 0 {
		panic("len(data) is not a multiple of 8")
	}
	b := unsafe.SliceData(data)
	return unsafe.Slice((*uint64)(unsafe.Pointer(b)), len(data)/8)
}
