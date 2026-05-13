package palette

import "image/color"

const (
	scale133 = 341
	scale121 = 310
	scale110 = 282
	scale90  = 230
	scale81  = 207
	scale73  = 187
)

// the following functions are used to "brighten" or "darken" a color by some arbitrary
// amounts, which is used in the highlights/shadows to simulate depth

func brighten3(a uint8) uint8 {
	r := min((uint32(a)*scale133+128)>>8, 255)
	return uint8(r)
}

func brighten2(a uint8) uint8 {
	r := min((uint32(a)*scale121+128)>>8, 255)
	return uint8(r)
}

func brighten1(a uint8) uint8 {
	r := min((uint32(a)*scale110+128)>>8, 255)
	return uint8(r)
}

func darken1(a uint8) uint8 {
	return uint8((uint32(a)*scale90 + 128) >> 8)
}

func darken2(a uint8) uint8 {
	return uint8((uint32(a)*scale81 + 128) >> 8)
}

func darken3(a uint8) uint8 {
	return uint8((uint32(a)*scale73 + 128) >> 8)
}

func Modulate(col color.RGBA, mod int) color.RGBA {
	if mod < -3 || mod > 3 {
		panic("mod out of range, expected value in {-3, ..., 3}")
	}
	switch mod {
	case 3:
		return color.RGBA{
			R: brighten3(col.R),
			G: brighten3(col.G),
			B: brighten3(col.B),
			A: 255,
		}
	case 2:
		return color.RGBA{
			R: brighten2(col.R),
			G: brighten2(col.G),
			B: brighten2(col.B),
			A: 255,
		}
	case 1:
		return color.RGBA{
			R: brighten1(col.R),
			G: brighten1(col.G),
			B: brighten1(col.B),
			A: 255,
		}
	case -1:
		return color.RGBA{
			R: darken1(col.R),
			G: darken1(col.G),
			B: darken1(col.B),
			A: 255,
		}
	case -2:
		return color.RGBA{
			R: darken2(col.R),
			G: darken2(col.G),
			B: darken2(col.B),
			A: 255,
		}
	case -3:
		return color.RGBA{
			R: darken3(col.R),
			G: darken3(col.G),
			B: darken3(col.B),
			A: 255,
		}
	default:
		return col
	}
}


// alpha value for darkening water based on depth
func alphaWaterDark(depth uint16) uint8 {
	switch {
	case depth < 2:
		return 255
	case depth < 4:
		return 204
	case depth < 7:
		return 153
	case depth < 13:
		return 102
	case depth < 24:
		return 51
	default:
		return 0
	}
}

// alpha water for water "transparency"
func alphaWaterTransparency(depth uint16) uint8 {
	switch depth {
	case 0:
		return 140
	case 1:
		return 109
	case 2:
		return 73
	case 3:
		return 36
	case 4:
		return 10
	default:
		return 0
	}
}
