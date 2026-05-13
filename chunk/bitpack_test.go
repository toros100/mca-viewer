package chunk

import (
	"encoding/binary"
	"testing"
)

// NOTE: maybe i should put the packing-related stuff into the actual package
// but i don't really need it for the viewer right now

func maxUintB(bitWidth int) uint64 {
	if bitWidth < 1 || bitWidth > 64 {
		panic("bitwidth must be in {1, ..., 64}")
	}
	return (1 << (bitWidth)) - 1
}

// packBits packs the numbers in xs into uint64 values like in mca data.
// The xs must fit the given bitWidth.
func packBits(xs []uint64, bitWidth int) []uint64 {
	m := maxUintB(bitWidth)
	for _, x := range xs {
		if x > m {
			panic("invalid input (some number does not fit within the specified bit width)")
		}
	}
	fit := 64 / bitWidth

	l := len(xs) / fit
	if len(xs)%fit != 0 {
		l++
	}
	res := make([]uint64, l)

	for i := range res {
		var u uint64
		for j := range fit {
			if i*fit+j < len(xs) {
				// need to have this guard because the last packed uint64 is not necessarily "filled" all the way
				// with numbers from xs. e.g. packing 7 numbers of bit width 10, 6 of them fit into the first uint64
				// (6*10 = 60 bits, 4 wasted), the seventh number gets packed into the 10 least significant bits
				// of the second uint64, the rest of which stays empty/zero.
				u |= (xs[i*fit+j] << (j * bitWidth))
			}
		}
		res[i] = u
	}
	return res
}

func packBitsToBEBytes(xs []uint64, bitWidth int) []byte {
	us := packBits(xs, bitWidth)
	bs := make([]byte, 0, 8*len(us))

	for _, u := range us {
		bs = binary.BigEndian.AppendUint64(bs, u)
	}
	return bs
}

// testRoundTripHelper packs the numbers in xs into uint64 values (with the given bitWidth) and encodes
// the uint64s as big endian bytes. Then, the values are unpacked with UnsafePackedBitsView and expected
// to match the initial input values.
// Must have 2 <= bitWidth <= 12 and the numbers in xs must actually fit into that bit width, otherwise
// a panic will occur.
func testRoundTripHelper(t *testing.T, xs []uint64, bitwidth int) {
	t.Helper()
	bs := packBitsToBEBytes(xs, bitwidth)
	v := NewUnsafePackedBitsView(bs, bitwidth)

	for i, x := range xs {
		a := uint16(x)
		b := v.Get(uint16(i))

		if a != b {
			t.Fatalf("[%d] expected %v but found %v", i, a, b)
		}
	}
}

// TestRoundTripSeq packs and unpacks the values []uint64{0, 1, ...} up to the maximum value of
// each bit width in {2, ...,12}.
func TestRoundTripSeq(t *testing.T) {
	us := make([]uint64, 1<<12)
	for i := range us {
		us[i] = uint64(i)
	}
	for i := 2; i <= 12; i++ {
		m := maxUintB(i)
		sub := us[:m+1]
		testRoundTripHelper(t, sub, i)
	}
}

func TestUnpackHeightmap(t *testing.T) {
	// sanity check that UnsafeUnpackHeightmap behaves like UnsafePackedBitsView

	us := make([]uint64, 256)
	for i := range us {
		us[i] = uint64(i)
	}

	data := packBitsToBEBytes(us, 9)
	hm := [256]uint16{}

	UnsafeUnpackHeightmap(data, &hm)

	v := NewUnsafePackedBitsView(data, 9)

	for i := range hm {
		a := hm[i]
		b := v.Get(uint16(i))
		if a != b {
			t.Fatalf("[%d] %v != %v", i, a, b)
		}
	}
}
