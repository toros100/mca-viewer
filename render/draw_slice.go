package render

import (
	"cmp"
	"image"
	"sync"

	"github.com/toros100/mca-viewer/chunk"
	"github.com/toros100/mca-viewer/loader"
	"github.com/toros100/mca-viewer/palette"
)

var arrayPool = sync.Pool{
	New: func() any {
		return &[256]uint16{}
	},
}

func DrawRegionSlice(p *loader.Loader, tile *image.RGBA, cd *chunk.Chunk, hc *heightCache, sliceHeight uint16, depthDarken bool) error {
	synthOceanFloor := arrayPool.Get().(*[256]uint16)
	synthWorldSurface := arrayPool.Get().(*[256]uint16)

	hc.invalidateAll()

	defer func() {
		arrayPool.Put(synthOceanFloor)
		arrayPool.Put(synthWorldSurface)
	}()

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

			// TODO: needs cleanup

		outer:
			// we do no have useful heightmaps for this drawing style, have to make our own
			for j := uint16(0); j < 256; j++ {
				blockX := j % 16
				blockZ := j / 16
				blockName := cd.BlockAt(blockX, sliceHeight, blockZ)
				synthWorldSurface[j] = sliceHeight
				synthOceanFloor[j] = sliceHeight
				if blockName == palette.MinecraftAir {
					for k := uint16(0); k < 100 && sliceHeight >= k; k++ {
						blockBelow := cd.BlockAt(blockX, sliceHeight-k, blockZ)
						synthWorldSurface[j] = sliceHeight - k
						if blockBelow != palette.MinecraftAir {
							break
						}
					}
				}
				if blockName == palette.MinecraftAir || blockName == palette.MinecraftWater {
					for k := uint16(0); k < 100 && sliceHeight >= k; k++ {
						blockBelow := cd.BlockAt(blockX, sliceHeight-k, blockZ)
						synthOceanFloor[j] = sliceHeight - k
						if blockBelow != palette.MinecraftWater && blockBelow != palette.MinecraftAir {
							continue outer
						}
					}
				}
			}

			for k := uint16(0); k < 256; k++ {
				height := synthWorldSurface[k]
				blockX := k % 16
				blockZ := k / 16
				blockName := cd.BlockAt(blockX, synthWorldSurface[k], blockZ)

				northNeighbourHeight := height
				eastNeighbourHeight := height
				northEastNeighbourHeight := height
				if blockX < 15 {
					eastNeighbourHeight = synthWorldSurface[k+1]
				} else if haveChunkOnRight {
					eastNeighbourHeight = hc.prevLeftContour[blockZ]
				}
				if blockZ > 0 {
					northNeighbourHeight = synthWorldSurface[k-16]
				} else if chunkZ > 0 {
					northNeighbourHeight = hc.prevLowerContours[chunkX][blockX]
				}
				switch {
				case blockZ > 0 && blockX < 15:
					northEastNeighbourHeight = synthWorldSurface[k-16+1]
				case blockZ == 0 && blockX == 15:
					if chunkZ > 0 && chunkX < 31 {
						h := hc.prevSouthwestCorner[chunkX+1]
						if h != invalid {
							northEastNeighbourHeight = h
						}
					}
				case blockZ == 0 && chunkZ > 0:
					h := hc.prevLowerContours[chunkX][blockX+1]
					if h != invalid {
						northNeighbourHeight = h
					}
					northEastNeighbourHeight = hc.prevLowerContours[chunkX][blockX+1]
				case blockX == 15 && haveChunkOnRight:
					northEastNeighbourHeight = hc.prevLeftContour[blockZ-1]
				}

				drawColor := palette.BlockIDToColor(blockName)

				if blockName == palette.MinecraftWater {
					depth := height - synthOceanFloor[k] + 1 // TODO: off by one?
					blockBelowWater := cd.BlockAt(blockX, synthOceanFloor[k], blockZ)
					b := cd.BiomeAt(blockX, height, blockZ)
					drawColor = palette.CalcWaterColor(blockBelowWater, depth, b)
				} else {
					mod := 0
					mod += cmp.Compare(height, northNeighbourHeight)
					mod += cmp.Compare(height, eastNeighbourHeight)
					mod += cmp.Compare(height, northEastNeighbourHeight)
					drawColor = palette.Modulate(drawColor, mod)
				}

				// darkening function could be improved (visually)
				if depthDarken {
					drawColor = palette.SliceDepthDarkenColor(drawColor, sliceHeight-synthWorldSurface[k])
				}

				tile.Set(int(blockX)+16*chunkX, int(blockZ)+16*chunkZ, drawColor)
				if blockZ == 15 {
					hc.prevLowerContours[chunkX][blockX] = synthWorldSurface[k]
				}
				if blockX == 0 {
					hc.nextLeftContour[blockZ] = synthWorldSurface[k]
				}
				if blockX == 0 && blockZ == 15 {
					hc.nextSouthwestCorner[chunkX] = synthWorldSurface[k]
				}
			}
			haveChunkOnRight = true
			hc.prevLeftContour = hc.nextLeftContour
		}
		hc.prevSouthwestCorner = hc.nextSouthwestCorner
	}

	return nil
}
