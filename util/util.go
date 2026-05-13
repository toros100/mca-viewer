package util

import (
	"math"
)

func FloorDiv(a, b int) int {
	q := a / b
	r := a % b
	if (r != 0) && ((r < 0) != (b < 0)) {
		q--
	}
	return q
}

func FloorMod(a, b int) int {
	return a - FloorDiv(a, b)*b
}

func IntModf(f float64) (int, float64) {
	if math.IsInf(f, 0) || math.IsNaN(f) {
		panic("f is an infinity or NaN")
	}
	a, b := math.Modf(f)
	return int(a), b
}
