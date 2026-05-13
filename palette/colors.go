package palette

import (
	"image/color"
	"unsafe"
)

func BytesToBlockIDUnsafe(data []byte) uint16 {
	if len(data) != 0 {
		return StringToBlockID(unsafe.String((*byte)(unsafe.Pointer(&data[0])), len(data)))
	}
	return Invalid
}

func BytesToBiomeIDUnsafe(data []byte) uint16 {
	if len(data) != 0 {
		return StringToBiomeID(unsafe.String((*byte)(unsafe.Pointer(&data[0])), len(data)))
	}
	return Invalid
}

func BytesToBlockID(data []byte) uint16 {
	s := string(data)
	return StringToBlockID(s)
}

func BlockIDToColor(id uint16) color.RGBA {
	if id > Invalid {
		id = Invalid
	}
	return Palette[id]
}

func alphaBlend(c, d, alpha uint8) uint8 {
	c1 := uint32(c) * uint32(alpha)
	d1 := uint32(d) * uint32(255-alpha)
	sum := c1 + d1 + 128
	return uint8((sum + (sum >> 8)) >> 8)
}

func alphaBlendRGBA(c, d color.RGBA, alpha uint8) color.RGBA {
	// i guess it is a bit weird to not use the alpha value of the colours themselves
	// this is because we do not really deal with colours with transparency, we just
	// use this to blend two solid colors

	// TODO: look into 32 bit integers as colors with weird tricks for peak perf
	return color.RGBA{
		R: alphaBlend(c.R, d.R, alpha),
		G: alphaBlend(c.G, d.G, alpha),
		B: alphaBlend(c.B, d.B, alpha),
		A: 255,
	}
}

func SoftDepthDarkenColor(c color.RGBA, depth uint16) color.RGBA {
	var alpha uint8
	switch {
	case depth < 3:
		return c
	case depth < 8:
		alpha = 225
	case depth < 16:
		alpha = 180
	case depth < 24:
		alpha = 130
	case depth < 28:
		alpha = 60
	default:
		alpha = 30
	}

	return alphaBlendRGBA(c, color.RGBA{A: 255}, alpha)
}

func SliceDepthDarkenColor(c color.RGBA, depth uint16) color.RGBA {
	// TODO: more steps (aesthetic choice)?
	var alpha uint8
	switch {
	case depth == 0:
		return c
	case depth < 2:
		alpha = 235
	case depth < 8:
		alpha = 215
	case depth < 16:
		alpha = 180
	case depth < 24:
		alpha = 130
	case depth < 28:
		alpha = 60
	case depth < 40:
		alpha = 30
	case depth < 55:
		alpha = 15
	case depth < 70:
		alpha = 5
	}

	return alphaBlendRGBA(c, color.RGBA{A: 255}, alpha)
}

func CalcWaterColor(blockBelow uint16, depth uint16, biome uint16) color.RGBA {
	waterCol := GetWaterColor(biome)
	blockCol := BlockIDToColor(blockBelow)

	waterDark := alphaBlendRGBA(waterCol, color.RGBA{A: 255}, 153)
	alphaDark := alphaWaterDark(depth)
	actualWater := alphaBlendRGBA(waterCol, waterDark, alphaDark)

	alpha := alphaWaterTransparency(depth)

	return alphaBlendRGBA(blockCol, actualWater, alpha)
}
