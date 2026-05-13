package palette

import (
	"image/color"
)

// this is not how biome tints work in minecraft at all
// its just my quick and dirty version of getting some kind of visual difference for some blocks based on biome

// this needs a complete rework, probably with some parameters like temperature and humidity
// which would also help with implementing biome interpolation in the renderer

const (
	// obviously not even close to all biomes
	MinecraftPlains = iota
	MinecraftSavanna
	MinecraftSavannaPlateau
	MinecraftWindsweptSavanna
	MinecraftBadlands
	MinecraftDesert
	MinecraftJungle
	MinecraftMushroomFields
	MinecraftSparseJungle
	MinecraftBirchForest
	MinecraftBambooJungle
	MinecraftTaiga
	MinecraftSnowyTaiga
	MinecraftOldGrowthPineTaiga
	MinecraftOldGrowthSpruceTaiga
	MinecraftOldGrowthBirchForest
	MinecraftSwamp
	MinecraftMangroveSwamp
	MinecraftDarkForest
	MinecraftWarmOcean
	MinecraftLukewarmOcean
	MinecraftDeepLukewarmOcean
	MinecraftColdOcean
	MinecraftDeepColdOcean
	MinecraftSnowyBeach
	MinecraftFrozenOcean
	MinecraftDeepFrozenOcean
	MinecraftFrozenRiver
	MinecraftInvalidBiome
)

func StringToBiomeID(s string) uint16 {
	switch s {
	case "minecraft:plains":
		return MinecraftPlains
	case "minecraft:savanna":
		return MinecraftSavanna
	case "minecraft:savanna_plateau":
		return MinecraftSavannaPlateau
	case "minecraft:windswept_savanna":
		return MinecraftWindsweptSavanna
	case "minecraft:badlands":
		return MinecraftBadlands
	case "minecraft:desert":
		return MinecraftDesert
	case "minecraft:jungle":
		return MinecraftJungle
	case "minecraft:mushroom_fields":
		return MinecraftMushroomFields
	case "minecraft:sparse_jungle":
		return MinecraftSparseJungle
	case "minecraft:bamboo_jungle":
		return MinecraftBambooJungle
	case "minecraft:taiga":
		return MinecraftTaiga
	case "minecraft:old_growth_pine_taiga":
		return MinecraftOldGrowthPineTaiga
	case "minecraft:old_growth_spruce_taiga":
		return MinecraftOldGrowthSpruceTaiga
	case "minecraft:birch_forest":
		return MinecraftBirchForest
	case "minecraft:old_growth_birch_forest":
		return MinecraftOldGrowthBirchForest
	case "minecraft:swamp":
		return MinecraftSwamp
	case "minecraft:mangrove_swamp":
		return MinecraftMangroveSwamp
	case "minecraft:dark_forest":
		return MinecraftDarkForest
	case "minecraft:warm_ocean":
		return MinecraftWarmOcean
	case "minecraft:lukewarm_ocean":
		return MinecraftLukewarmOcean
	case "minecraft:deep_lukewarm_ocean":
		return MinecraftDeepLukewarmOcean
	case "minecraft:cold_ocean":
		return MinecraftColdOcean
	case "minecraft:deep_cold_ocean":
		return MinecraftDeepColdOcean
	case "minecraft:snowy_beach":
		return MinecraftSnowyBeach
	case "minecraft:snowy_taiga":
		return MinecraftSnowyTaiga
	case "minecraft:frozen_ocean":
		return MinecraftFrozenOcean
	case "minecraft:deep_frozen_ocean":
		return MinecraftDeepFrozenOcean
	case "minecraft:frozen_river":
		return MinecraftFrozenRiver
	default:
		return MinecraftInvalidBiome
	}
}

var (
	savannaBlendCol  = color.RGBA{R: 0x75, G: 0x7c, B: 0x0c, A: 0xFF}
	badlandsBlendCol = color.RGBA{R: 0x7c, G: 0x67, B: 0x0c, A: 0xFF}
	desertBlendCol   = color.RGBA{R: 0xbf, G: 0xac, B: 0x54, A: 0xFF}
	jungleBlendCol   = color.RGBA{R: 0x54, G: 0xbf, B: 0x54, A: 0xFF}
	taigaBlendCol    = color.RGBA{R: 0x1a, G: 0x8a, B: 0x82, A: 0xFF}
	swampBlendCol    = color.RGBA{R: 0x24, G: 0x33, B: 0x1b, A: 0xFF}
)

func GetBiomeTinted(block, biome uint16) color.RGBA {
	col := BlockIDToColor(block)
	switch biome {
	case MinecraftSavanna, MinecraftSavannaPlateau, MinecraftWindsweptSavanna:
		return alphaBlendRGBA(col, savannaBlendCol, 130)
	case MinecraftBadlands:
		return alphaBlendRGBA(col, badlandsBlendCol, 100)
	case MinecraftDesert:
		return alphaBlendRGBA(col, desertBlendCol, 100)
	case MinecraftJungle, MinecraftMushroomFields, MinecraftSparseJungle, MinecraftBambooJungle:
		return alphaBlendRGBA(col, jungleBlendCol, 200)
	case MinecraftTaiga, MinecraftOldGrowthPineTaiga, MinecraftOldGrowthSpruceTaiga:
		return alphaBlendRGBA(col, taigaBlendCol, 140)
	case MinecraftBirchForest, MinecraftOldGrowthBirchForest:
		return alphaBlendRGBA(col, taigaBlendCol, 220)
	case MinecraftSwamp, MinecraftMangroveSwamp:
		return alphaBlendRGBA(col, swampBlendCol, 160)
	case MinecraftDarkForest:
		return alphaBlendRGBA(col, swampBlendCol, 230)
	default:
		return col
	}
}

func IsBiomeTinted(u uint16) bool {
	switch u {
	case MinecraftGrassBlock, MinecraftShortGrass, MinecraftTallGrass, MinecraftFern, MinecraftLargeFern, MinecraftBush, MinecraftSugarCane, MinecraftOakLeaves, MinecraftJungleLeaves, MinecraftDarkOakLeaves, MinecraftMangroveLeaves, MinecraftAcaciaLeaves, MinecraftVine:
		return true
	default:
		return false
	}
}

var (
	waterWarmOcean     = color.RGBA{R: 0x0c, G: 0x64, B: 0x7c, A: 255}
	waterLukewarmOcean = color.RGBA{R: 0x0c, G: 0x57, B: 0x7c, A: 255}
	waterFrozenOcean   = color.RGBA{R: 0x0c, G: 0x37, B: 0x7c, A: 255}
	waterColdOcean     = color.RGBA{R: 0x0c, G: 0x40, B: 0x7c, A: 255}
	waterMangroveSwamp = color.RGBA{R: 0x3a, G: 0x7a, B: 0x6a, A: 255}
	waterSwamp         = color.RGBA{R: 0x3B, G: 0x65, B: 0x41, A: 255}
	water              = BlockIDToColor(MinecraftWater)
)

func GetWaterColor(biome uint16) color.RGBA {
	switch biome {
	case MinecraftWarmOcean:
		return waterWarmOcean
	case MinecraftDeepLukewarmOcean, MinecraftLukewarmOcean:
		return waterLukewarmOcean
	case MinecraftColdOcean, MinecraftDeepColdOcean, MinecraftSnowyBeach, MinecraftSnowyTaiga:
		return waterColdOcean
	case MinecraftFrozenOcean, MinecraftDeepFrozenOcean, MinecraftFrozenRiver:
		return waterFrozenOcean
	case MinecraftSwamp:
		return waterSwamp
	case MinecraftMangroveSwamp:
		return waterMangroveSwamp
	default:
		return water
	}
}
