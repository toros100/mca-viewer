package palette

import (
	"math"
	"math/rand/v2"
	"testing"
)

const numVals = 1000000

var data = func() []uint8 {
	d := make([]uint8, numVals)
	var nullSeed [32]byte
	r := rand.NewChaCha8(nullSeed)
	_, _ = r.Read(d)
	return d
}()

// awful naive float-based blend implementation to make sure the integer one does what i think it does
func floatyAlphaBlend(c, d, alpha uint8) uint8 {
	cf := float64(c) / 255.0
	df := float64(d) / 255.0
	af := float64(alpha) / 255.0

	resf := cf*af + df*(1-af)

	return uint8(math.Round(resf * 255))
}

func TestEquivalent(t *testing.T) {
	for i := range 256 {
		for j := range 256 {
			for k := range 256 {
				c := uint8(i)
				d := uint8(j)
				a := uint8(k)

				intRes := alphaBlend(c, d, a)
				floatRes := floatyAlphaBlend(c, d, a)

				if intRes != floatRes {
					t.Fatalf("alpha blend disagreement on (%d, %d, %d): %d != %d", c, d, a, intRes, floatRes)
				}
			}
		}
	}
}

func BenchmarkIntegerAlphaBlend(b *testing.B) {
	for b.Loop() {
		for i := range len(data) - 2 {
			_ = alphaBlend(data[i], data[i+1], data[i+2])
		}
	}
}

func BenchmarkFloatyAlphaBlend(b *testing.B) {
	for b.Loop() {
		for i := range len(data) - 2 {
			_ = floatyAlphaBlend(data[i], data[i+1], data[i+2])
		}
	}
}
