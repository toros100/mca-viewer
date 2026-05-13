package libdeflate

import (
	stdAdler32 "hash/adler32"
	stdCrc32 "hash/crc32"
	"math/rand"
	"testing"
)

const (
	seed         = 123
	numTrials    = 1000
	byteSliceLen = 100000
)

func TestEmpty(t *testing.T) {
	helper(t, nil, 0, 0)
}

func TestRandom(t *testing.T) {
	r := rand.New(rand.NewSource(seed))
	buf := make([]byte, byteSliceLen)
	_, _ = r.Read(buf)

	for range numTrials {

		l := r.Intn(byteSliceLen)
		h := r.Intn(byteSliceLen)

		if h < l {
			l, h = h, l
		}
		helper(t, buf[l:h], l, h)
	}
}

func helper(t *testing.T, b []byte, l, h int) {
	t.Helper()
	stdAdlerSum := stdAdler32.Checksum(b)
	libAdlerSum := Adler32Checksum(b)
	if stdAdlerSum != libAdlerSum {
		t.Fatalf("adler32 disagreement: stdlib %d, libdeflate: %d (on subslice [%d:%d])", stdAdlerSum, libAdlerSum, l, h)
	}

	stdCrcSum := stdCrc32.Checksum(b, stdCrc32.IEEETable)
	libCrcSum := Crc32Checksum(b)

	if stdCrcSum != libCrcSum {
		t.Fatalf("crc32 disagreement: stdlib %d, libdeflate %d (on subslice [%d:%d])", stdCrcSum, libCrcSum, l, h)
	}
}
