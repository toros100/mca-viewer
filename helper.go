package main

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

func getScale(level int) (float64, int) {
	if level < -5 {
		level = -5
	}
	if level > 7 {
		level = 7
	}
	return math.Pow(2.0, float64(level)), level
}

func getBoxImg(c color.NRGBA, borderWidth int) *ebiten.Image {
	img := image.NewNRGBA(image.Rect(0, 0, tileSize, tileSize))

	for i := 0; i < tileSize; i++ {
		for j := 0; j < borderWidth; j++ {
			img.SetNRGBA(i, j, c)
			img.SetNRGBA(i, tileSize-1-j, c)
			img.SetNRGBA(j, i, c)
			img.SetNRGBA(tileSize-1-j, i, c)
		}
	}
	return ebiten.NewImageFromImage(img)
}
