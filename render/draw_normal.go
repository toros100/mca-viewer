package render

import (
	"cmp"
	"errors"
	"image"
	"image/color"
	"math"

	"github.com/toros100/mca-viewer/chunk"
	"github.com/toros100/mca-viewer/loader"
	"github.com/toros100/mca-viewer/palette"
)

// sentinel value for an invalid entry in a heightmap
// (can not occur in normal game data)
const invalid uint16 = math.MaxUint16

var ErrNoValidChunk = errors.New("no valid chunk found")

type heightCache struct {
	prevLowerContours   [32][16]uint16
	prevLeftContour     [16]uint16
	nextLeftContour     [16]uint16
	prevSouthwestCorner [32]uint16
	nextSouthwestCorner [32]uint16
}

func (h *heightCache) invalidateAll() {
	for j := range h.prevLowerContours {
		for i := range h.prevLowerContours[j] {
			h.prevLowerContours[j][i] = invalid
		}
		h.nextSouthwestCorner[j] = invalid
		h.prevSouthwestCorner[j] = invalid
	}
	for j := range h.prevLeftContour {
		h.prevLeftContour[j] = invalid
		h.nextLeftContour[j] = invalid
	}
}

func (h *heightCache) invalidate(chunkX int) {
	for i := range h.prevLowerContours[chunkX] {
		h.prevLowerContours[chunkX][i] = invalid
	}
	h.nextSouthwestCorner[chunkX] = invalid
}

func DrawRegion(p *loader.Loader, tile *image.RGBA, cd *chunk.Chunk, hc *heightCache, depthDarken bool) error {
	hc.invalidateAll()

	anyOk := false

	for chunkZ := 0; chunkZ < 32; chunkZ++ {
		haveChunkOnRight := false
		for chunkX := 31; chunkX >= 0; chunkX-- {
			i := chunkZ*32 + chunkX

			d, err := p.GetChunkData(i)
			if err != nil {
				haveChunkOnRight = false
				hc.invalidate(chunkX)
				continue
			}

			err = cd.ParseChunkData(d)
			if err != nil {
				haveChunkOnRight = false
				hc.invalidate(chunkX)
				continue
			}

			for j := uint16(0); j < 256; j++ {
				height := cd.Heightmaps.WorldSurface[j]

				blockX := j % 16
				blockZ := j / 16

				if height == 0 {
					// does not happen with game data
					continue
				}

				block := cd.BlockAt(blockX, height-1, blockZ)

				var drawColor color.RGBA

				if block == palette.MinecraftWater {
					biome := cd.BiomeAt(blockX, height-1, blockZ)

					blockBelowHeight := cd.Heightmaps.OceanFloor[j]

					depth := height - blockBelowHeight + 1
					blockBelow := cd.BlockAt(blockX, blockBelowHeight-1, blockZ)
					drawColor = palette.CalcWaterColor(blockBelow, depth, biome)
				} else {

					if palette.IsBiomeTinted(block) {
						biome := cd.BiomeAt(blockX, height-1, blockZ)
						drawColor = palette.GetBiomeTinted(block, biome)
					} else {
						drawColor = palette.BlockIDToColor(block)
					}

					modulus := 0
					northNeighbourHeight := height
					if blockZ > 0 {
						northNeighbourHeight = cd.Heightmaps.WorldSurface[j-16]
					} else if chunkZ > 0 {
						h := hc.prevLowerContours[chunkX][blockX]
						if h != invalid {
							northNeighbourHeight = h
						}
					}

					modulus += cmp.Compare(height, northNeighbourHeight)

					eastNeighbourHeight := height
					if blockX < 15 {
						eastNeighbourHeight = cd.Heightmaps.WorldSurface[j+1]
					} else if haveChunkOnRight {
						eastNeighbourHeight = hc.prevLeftContour[blockZ]
					}

					modulus += cmp.Compare(height, eastNeighbourHeight)

					northeastNeighbourHeight := height
					switch {
					case blockZ > 0 && blockX < 15:
						northeastNeighbourHeight = cd.Heightmaps.WorldSurface[j-16+1]
					case blockZ == 0 && blockX == 15:
						if chunkZ > 0 && chunkX < 31 {
							h := hc.prevSouthwestCorner[chunkX+1]
							if h != invalid {
								northeastNeighbourHeight = h
							}
						}
					case blockZ == 0 && chunkZ > 0:
						h := hc.prevLowerContours[chunkX][blockX+1]
						if h != invalid {
							northeastNeighbourHeight = h
						}
					case blockX == 15 && haveChunkOnRight:
						northeastNeighbourHeight = hc.prevLeftContour[blockZ-1]
					}

					modulus += cmp.Compare(height, northeastNeighbourHeight)
					drawColor = palette.Modulate(drawColor, modulus)
				}
				if blockZ == 15 {
					hc.prevLowerContours[chunkX][blockX] = height
				}
				if blockX == 0 {
					hc.nextLeftContour[blockZ] = height
				}
				if blockX == 0 && blockZ == 15 {
					hc.nextSouthwestCorner[chunkX] = height
				}

				if height < 127 && depthDarken {
					// darkening anything below sea level (to make holes look like holes)
					drawColor = palette.SoftDepthDarkenColor(drawColor, 127-height)
				}

				tile.SetRGBA(int(blockX)+16*chunkX, int(blockZ)+16*chunkZ, drawColor)
			}
			haveChunkOnRight = true
			anyOk = true
			hc.prevLeftContour = hc.nextLeftContour
		}
	}
	hc.prevSouthwestCorner = hc.nextSouthwestCorner

	if !anyOk {
		return ErrNoValidChunk
	}

	return nil
}
