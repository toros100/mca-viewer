package palette

import "image/color"

const (
	MinecraftAcaciaLeaves                  = 0
	MinecraftAcaciaPlanks                  = 1
	MinecraftAcaciaSlab                    = 2
	MinecraftAcaciaStairs                  = 3
	MinecraftAcaciaTrapdoor                = 4
	MinecraftAir                           = 5
	MinecraftAmethystBlock                 = 6
	MinecraftAmethystCluster               = 7
	MinecraftAncientDebris                 = 8
	MinecraftAndesite                      = 9
	MinecraftAndesiteSlab                  = 10
	MinecraftAzaleaLeaves                  = 11
	MinecraftAzureBluet                    = 12
	MinecraftBamboo                        = 13
	MinecraftBambooSlab                    = 14
	MinecraftBambooTrapdoor                = 15
	MinecraftBasalt                        = 16
	MinecraftBedrock                       = 17
	MinecraftBirchFence                    = 18
	MinecraftBirchLeaves                   = 19
	MinecraftBirchLog                      = 20
	MinecraftBirchPlanks                   = 21
	MinecraftBirchSlab                     = 22
	MinecraftBirchStairs                   = 23
	MinecraftBirchTrapdoor                 = 24
	MinecraftBlackWool                     = 25
	MinecraftBlueCarpet                    = 26
	MinecraftBlueIce                       = 27
	MinecraftBlueWool                      = 28
	MinecraftBrainCoralBlock               = 29
	MinecraftBrickSlab                     = 30
	MinecraftBrickStairs                   = 31
	MinecraftBricks                        = 32
	MinecraftBrownCarpet                   = 33
	MinecraftBrownMushroom                 = 34
	MinecraftBrownMushroomBlock            = 35
	MinecraftBrownTerracotta               = 36
	MinecraftBrownWool                     = 37
	MinecraftBubbleColumn                  = 38
	MinecraftBubbleCoralBlock              = 39
	MinecraftBuddingAmethyst               = 40
	MinecraftBush                          = 41
	MinecraftCactus                        = 42
	MinecraftCalcite                       = 43
	MinecraftCherryLeaves                  = 44
	MinecraftChiseledCopper                = 45
	MinecraftChorusFlower                  = 46
	MinecraftChorusPlant                   = 47
	MinecraftClay                          = 48
	MinecraftCoalOre                       = 49
	MinecraftCoarseDirt                    = 50
	MinecraftCobbledDeepslate              = 51
	MinecraftCobbledDeepslateSlab          = 52
	MinecraftCobbledDeepslateStairs        = 53
	MinecraftCobbledDeepslateWall          = 54
	MinecraftCobblestone                   = 55
	MinecraftCobblestoneSlab               = 56
	MinecraftCobblestoneStairs             = 57
	MinecraftCobblestoneWall               = 58
	MinecraftCopperBlock                   = 59
	MinecraftCopperBulb                    = 60
	MinecraftCopperOre                     = 61
	MinecraftCornflower                    = 62
	MinecraftCrackedStoneBricks            = 63
	MinecraftCrimsonNylium                 = 64
	MinecraftCrimsonRoots                  = 65
	MinecraftCrimsonTrapdoor               = 66
	MinecraftCutCopper                     = 67
	MinecraftCutCopperSlab                 = 68
	MinecraftCutCopperStairs               = 69
	MinecraftCutSandstone                  = 70
	MinecraftCyanCarpet                    = 71
	MinecraftCyanWool                      = 72
	MinecraftDandelion                     = 73
	MinecraftDarkOakFence                  = 74
	MinecraftDarkOakLeaves                 = 75
	MinecraftDarkOakLog                    = 76
	MinecraftDarkOakPlanks                 = 77
	MinecraftDarkOakSlab                   = 78
	MinecraftDarkOakStairs                 = 79
	MinecraftDarkOakTrapdoor               = 80
	MinecraftDarkPrismarineSlab            = 81
	MinecraftDeadBrainCoral                = 82
	MinecraftDeadBubbleCoral               = 83
	MinecraftDeadBush                      = 84
	MinecraftDeadFireCoral                 = 85
	MinecraftDeadHornCoral                 = 86
	MinecraftDeadTubeCoral                 = 87
	MinecraftDeepslate                     = 88
	MinecraftDeepslateBricks               = 89
	MinecraftDeepslateIronOre              = 90
	MinecraftDetectorRail                  = 91
	MinecraftDiorite                       = 92
	MinecraftDioriteSlab                   = 93
	MinecraftDioriteStairs                 = 94
	MinecraftDirt                          = 95
	MinecraftDirtPath                      = 96
	MinecraftDragonHead                    = 97
	MinecraftDragonHeadWall                = 98
	MinecraftDripstoneBlock                = 99
	MinecraftEndPortalFrame                = 100
	MinecraftEndRod                        = 101
	MinecraftEndStone                      = 102
	MinecraftEndStoneBrickSlab             = 103
	MinecraftEndStoneBrickStairs           = 104
	MinecraftEndStoneBrickWall             = 105
	MinecraftEndStoneBricks                = 106
	MinecraftExposedCopper                 = 107
	MinecraftFarmland                      = 108
	MinecraftFern                          = 109
	MinecraftFire                          = 110
	MinecraftFireCoralBlock                = 111
	MinecraftFloweringAzaleaLeaves         = 112
	MinecraftGlass                         = 113
	MinecraftGlassPane                     = 114
	MinecraftGlowstone                     = 115
	MinecraftGranite                       = 116
	MinecraftGraniteSlab                   = 117
	MinecraftGraniteStairs                 = 118
	MinecraftGrassBlock                    = 119
	MinecraftGravel                        = 120
	MinecraftGrayCarpet                    = 121
	MinecraftGrayWool                      = 122
	MinecraftGreenCarpet                   = 123
	MinecraftGreenStainedGlass             = 124
	MinecraftGreenWool                     = 125
	MinecraftHayBlock                      = 126
	MinecraftHornCoralBlock                = 127
	MinecraftIce                           = 128
	MinecraftIronBars                      = 129
	MinecraftIronOre                       = 130
	MinecraftJackOLantern                  = 131
	MinecraftJungleFence                   = 132
	MinecraftJungleLeaves                  = 133
	MinecraftJungleLog                     = 134
	MinecraftJunglePlanks                  = 135
	MinecraftJungleSlab                    = 136
	MinecraftJungleStairs                  = 137
	MinecraftKelp                          = 138
	MinecraftLadder                        = 139
	MinecraftLargeAmethystBud              = 140
	MinecraftLargeFern                     = 141
	MinecraftLava                          = 142
	MinecraftLeafLitter                    = 143
	MinecraftLightBlueCarpet               = 144
	MinecraftLightBlueWool                 = 145
	MinecraftLightGrayCarpet               = 146
	MinecraftLightGrayTerracotta           = 147
	MinecraftLightGrayWool                 = 148
	MinecraftLilac                         = 149
	MinecraftLilyOfTheValley               = 150
	MinecraftLilyPad                       = 151
	MinecraftMangroveLeaves                = 152
	MinecraftMediumAmethystBud             = 153
	MinecraftMelon                         = 154
	MinecraftMossBlock                     = 155
	MinecraftMossCarpet                    = 156
	MinecraftMossyCobblestone              = 157
	MinecraftMossyCobblestoneSlab          = 158
	MinecraftMossyStoneBrickSlab           = 159
	MinecraftMossyStoneBricks              = 160
	MinecraftMud                           = 161
	MinecraftMudBrickSlab                  = 162
	MinecraftMycelium                      = 163
	MinecraftNetherBrickSlab               = 164
	MinecraftNetherBrickStairs             = 165
	MinecraftNetherBricks                  = 166
	MinecraftNetherWart                    = 167
	MinecraftNetherWartBlock               = 168
	MinecraftNetherrack                    = 169
	MinecraftOakFence                      = 170
	MinecraftOakLeaves                     = 171
	MinecraftOakLog                        = 172
	MinecraftOakPlanks                     = 173
	MinecraftOakSlab                       = 174
	MinecraftOakStairs                     = 175
	MinecraftOakTrapdoor                   = 176
	MinecraftObsidian                      = 177
	MinecraftOrangeCarpet                  = 178
	MinecraftOrangeConcrete                = 179
	MinecraftOrangeTerracotta              = 180
	MinecraftOrangeTulip                   = 181
	MinecraftOrangeWool                    = 182
	MinecraftOxeyeDaisy                    = 183
	MinecraftOxidizedCopper                = 184
	MinecraftOxidizedCopperBulb            = 185
	MinecraftOxidizedCutCopper             = 186
	MinecraftOxidizedCutCopperSlab         = 187
	MinecraftOxidizedCutCopperStairs       = 188
	MinecraftPackedIce                     = 189
	MinecraftPackedMud                     = 190
	MinecraftPaleMossBlock                 = 191
	MinecraftPaleOakLeaves                 = 192
	MinecraftPaleOakSlab                   = 193
	MinecraftPeony                         = 194
	MinecraftPinkPetals                    = 195
	MinecraftPinkWool                      = 196
	MinecraftPodzol                        = 197
	MinecraftPointedDripstone              = 198
	MinecraftPolishedAndesite              = 199
	MinecraftPolishedAndesiteSlab          = 200
	MinecraftPolishedAndesiteStairs        = 201
	MinecraftPolishedBasalt                = 202
	MinecraftPolishedBlackstoneBrickSlab   = 203
	MinecraftPolishedBlackstoneBrickStairs = 204
	MinecraftPolishedBlackstoneBricks      = 205
	MinecraftPolishedBlackstoneSlab        = 206
	MinecraftPolishedBlackstoneStairs      = 207
	MinecraftPolishedDeepslate             = 208
	MinecraftPolishedDeepslateSlab         = 209
	MinecraftPolishedDiorite               = 210
	MinecraftPolishedDioriteSlab           = 211
	MinecraftPolishedDioriteStairs         = 212
	MinecraftPolishedGranite               = 213
	MinecraftPolishedGraniteStairs         = 214
	MinecraftPolishedSandstone             = 215
	MinecraftPoppy                         = 216
	MinecraftPowderSnow                    = 217
	MinecraftPoweredRail                   = 218
	MinecraftPrismarine                    = 219
	MinecraftPrismarineBricks              = 220
	MinecraftPumpkin                       = 221
	MinecraftPurpleCarpet                  = 222
	MinecraftPurpleWool                    = 223
	MinecraftPurpurBlock                   = 224
	MinecraftPurpurPillar                  = 225
	MinecraftPurpurSlab                    = 226
	MinecraftPurpurStairs                  = 227
	MinecraftQuartzBlock                   = 228
	MinecraftQuartzPillar                  = 229
	MinecraftQuartzSlab                    = 230
	MinecraftRail                          = 231
	MinecraftRedMushroom                   = 232
	MinecraftRedMushroomBlock              = 233
	MinecraftRedNetherBricks               = 234
	MinecraftRedSand                       = 235
	MinecraftRedSandstoneSlab              = 236
	MinecraftRedStainedGlass               = 237
	MinecraftRedTerracotta                 = 238
	MinecraftRedTulip                      = 239
	MinecraftRedWool                       = 240
	MinecraftRedstoneBlock                 = 241
	MinecraftRoseBush                      = 242
	MinecraftSand                          = 243
	MinecraftSandstone                     = 244
	MinecraftSandstoneSlab                 = 245
	MinecraftSandstoneStairs               = 246
	MinecraftSculk                         = 247
	MinecraftSculkCatalyst                 = 248
	MinecraftSculkSensor                   = 249
	MinecraftSculkVein                     = 250
	MinecraftSeaLantern                    = 251
	MinecraftSeagrass                      = 252
	MinecraftShortDryGrass                 = 253
	MinecraftShortGrass                    = 254
	MinecraftSmallAmethystBud              = 255
	MinecraftSmoothBasalt                  = 256
	MinecraftSmoothSandstone               = 257
	MinecraftSmoothSandstoneSlab           = 258
	MinecraftSmoothStone                   = 259
	MinecraftSmoothStoneSlab               = 260
	MinecraftSnow                          = 261
	MinecraftSnowBlock                     = 262
	MinecraftSoulSand                      = 263
	MinecraftSpruceFence                   = 264
	MinecraftSpruceLeaves                  = 265
	MinecraftSpruceLog                     = 266
	MinecraftSprucePlanks                  = 267
	MinecraftSpruceSlab                    = 268
	MinecraftSpruceStairs                  = 269
	MinecraftSpruceTrapdoor                = 270
	MinecraftStone                         = 271
	MinecraftStoneBrickSlab                = 272
	MinecraftStoneBrickStairs              = 273
	MinecraftStoneBrickWall                = 274
	MinecraftStoneBricks                   = 275
	MinecraftStoneSlab                     = 276
	MinecraftStoneStairs                   = 277
	MinecraftSugarCane                     = 278
	MinecraftSunflower                     = 279
	MinecraftTallDryGrass                  = 280
	MinecraftTallGrass                     = 281
	MinecraftTallSeagrass                  = 282
	MinecraftTerracotta                    = 283
	MinecraftTorch                         = 284
	MinecraftTubeCoralBlock                = 285
	MinecraftTuff                          = 286
	MinecraftTuffBrickSlab                 = 287
	MinecraftTuffBrickStairs               = 288
	MinecraftTuffBricks                    = 289
	MinecraftVine                          = 290
	MinecraftWallTorch                     = 291
	MinecraftWarpedRoots                   = 292
	MinecraftWarpedWartBlock               = 293
	MinecraftWater                         = 294
	MinecraftWaxedChiseledCopper           = 295
	MinecraftWaxedCopperBlock              = 296
	MinecraftWaxedCopperBulb               = 297
	MinecraftWaxedCutCopper                = 298
	MinecraftWaxedCutCopperSlab            = 299
	MinecraftWaxedCutCopperStairs          = 300
	MinecraftWaxedExposedCopper            = 301
	MinecraftWaxedOxidizedCopper           = 302
	MinecraftWaxedOxidizedCopperBulb       = 303
	MinecraftWaxedOxidizedCutCopper        = 304
	MinecraftWaxedOxidizedCutCopperSlab    = 305
	MinecraftWaxedOxidizedCutCopperStairs  = 306
	MinecraftWaxedWeatheredCopper          = 307
	MinecraftWeatheredCopper               = 308
	MinecraftWheat                         = 309
	MinecraftWhiteCarpet                   = 310
	MinecraftWhiteStainedGlass             = 311
	MinecraftWhiteTerracotta               = 312
	MinecraftWhiteWool                     = 313
	MinecraftWildflowers                   = 314
	MinecraftYellowCarpet                  = 315
	MinecraftYellowTerracotta              = 316
	MinecraftYellowWool                    = 317
	Invalid                                = 318
)

func StringToBlockID(s string) uint16 {
	switch s {
	case "minecraft:acacia_leaves":
		return MinecraftAcaciaLeaves
	case "minecraft:acacia_planks":
		return MinecraftAcaciaPlanks
	case "minecraft:acacia_slab":
		return MinecraftAcaciaSlab
	case "minecraft:acacia_stairs":
		return MinecraftAcaciaStairs
	case "minecraft:acacia_trapdoor":
		return MinecraftAcaciaTrapdoor
	case "minecraft:air":
		return MinecraftAir
	case "minecraft:amethyst_block":
		return MinecraftAmethystBlock
	case "minecraft:amethyst_cluster":
		return MinecraftAmethystCluster
	case "minecraft:ancient_debris":
		return MinecraftAncientDebris
	case "minecraft:andesite":
		return MinecraftAndesite
	case "minecraft:andesite_slab":
		return MinecraftAndesiteSlab
	case "minecraft:azalea_leaves":
		return MinecraftAzaleaLeaves
	case "minecraft:azure_bluet":
		return MinecraftAzureBluet
	case "minecraft:bamboo":
		return MinecraftBamboo
	case "minecraft:bamboo_slab":
		return MinecraftBambooSlab
	case "minecraft:bamboo_trapdoor":
		return MinecraftBambooTrapdoor
	case "minecraft:basalt":
		return MinecraftBasalt
	case "minecraft:bedrock":
		return MinecraftBedrock
	case "minecraft:birch_fence":
		return MinecraftBirchFence
	case "minecraft:birch_leaves":
		return MinecraftBirchLeaves
	case "minecraft:birch_log":
		return MinecraftBirchLog
	case "minecraft:birch_planks":
		return MinecraftBirchPlanks
	case "minecraft:birch_slab":
		return MinecraftBirchSlab
	case "minecraft:birch_stairs":
		return MinecraftBirchStairs
	case "minecraft:birch_trapdoor":
		return MinecraftBirchTrapdoor
	case "minecraft:black_wool":
		return MinecraftBlackWool
	case "minecraft:blue_carpet":
		return MinecraftBlueCarpet
	case "minecraft:blue_ice":
		return MinecraftBlueIce
	case "minecraft:blue_wool":
		return MinecraftBlueWool
	case "minecraft:brain_coral_block":
		return MinecraftBrainCoralBlock
	case "minecraft:brick_slab":
		return MinecraftBrickSlab
	case "minecraft:brick_stairs":
		return MinecraftBrickStairs
	case "minecraft:bricks":
		return MinecraftBricks
	case "minecraft:brown_carpet":
		return MinecraftBrownCarpet
	case "minecraft:brown_mushroom":
		return MinecraftBrownMushroom
	case "minecraft:brown_mushroom_block":
		return MinecraftBrownMushroomBlock
	case "minecraft:brown_terracotta":
		return MinecraftBrownTerracotta
	case "minecraft:brown_wool":
		return MinecraftBrownWool
	case "minecraft:bubble_column":
		return MinecraftBubbleColumn
	case "minecraft:bubble_coral_block":
		return MinecraftBubbleCoralBlock
	case "minecraft:budding_amethyst":
		return MinecraftBuddingAmethyst
	case "minecraft:bush":
		return MinecraftBush
	case "minecraft:cactus":
		return MinecraftCactus
	case "minecraft:calcite":
		return MinecraftCalcite
	case "minecraft:cherry_leaves":
		return MinecraftCherryLeaves
	case "minecraft:chiseled_copper":
		return MinecraftChiseledCopper
	case "minecraft:chorus_flower":
		return MinecraftChorusFlower
	case "minecraft:chorus_plant":
		return MinecraftChorusPlant
	case "minecraft:clay":
		return MinecraftClay
	case "minecraft:coal_ore":
		return MinecraftCoalOre
	case "minecraft:coarse_dirt":
		return MinecraftCoarseDirt
	case "minecraft:cobbled_deepslate":
		return MinecraftCobbledDeepslate
	case "minecraft:cobbled_deepslate_slab":
		return MinecraftCobbledDeepslateSlab
	case "minecraft:cobbled_deepslate_stairs":
		return MinecraftCobbledDeepslateStairs
	case "minecraft:cobbled_deepslate_wall":
		return MinecraftCobbledDeepslateWall
	case "minecraft:cobblestone":
		return MinecraftCobblestone
	case "minecraft:cobblestone_slab":
		return MinecraftCobblestoneSlab
	case "minecraft:cobblestone_stairs":
		return MinecraftCobblestoneStairs
	case "minecraft:cobblestone_wall":
		return MinecraftCobblestoneWall
	case "minecraft:copper_block":
		return MinecraftCopperBlock
	case "minecraft:copper_bulb":
		return MinecraftCopperBulb
	case "minecraft:copper_ore":
		return MinecraftCopperOre
	case "minecraft:cornflower":
		return MinecraftCornflower
	case "minecraft:cracked_stone_bricks":
		return MinecraftCrackedStoneBricks
	case "minecraft:crimson_nylium":
		return MinecraftCrimsonNylium
	case "minecraft:crimson_roots":
		return MinecraftCrimsonRoots
	case "minecraft:crimson_trapdoor":
		return MinecraftCrimsonTrapdoor
	case "minecraft:cut_copper":
		return MinecraftCutCopper
	case "minecraft:cut_copper_slab":
		return MinecraftCutCopperSlab
	case "minecraft:cut_copper_stairs":
		return MinecraftCutCopperStairs
	case "minecraft:cut_sandstone":
		return MinecraftCutSandstone
	case "minecraft:cyan_carpet":
		return MinecraftCyanCarpet
	case "minecraft:cyan_wool":
		return MinecraftCyanWool
	case "minecraft:dandelion":
		return MinecraftDandelion
	case "minecraft:dark_oak_fence":
		return MinecraftDarkOakFence
	case "minecraft:dark_oak_leaves":
		return MinecraftDarkOakLeaves
	case "minecraft:dark_oak_log":
		return MinecraftDarkOakLog
	case "minecraft:dark_oak_planks":
		return MinecraftDarkOakPlanks
	case "minecraft:dark_oak_slab":
		return MinecraftDarkOakSlab
	case "minecraft:dark_oak_stairs":
		return MinecraftDarkOakStairs
	case "minecraft:dark_oak_trapdoor":
		return MinecraftDarkOakTrapdoor
	case "minecraft:dark_prismarine_slab":
		return MinecraftDarkPrismarineSlab
	case "minecraft:dead_brain_coral":
		return MinecraftDeadBrainCoral
	case "minecraft:dead_bubble_coral":
		return MinecraftDeadBubbleCoral
	case "minecraft:dead_bush":
		return MinecraftDeadBush
	case "minecraft:dead_fire_coral":
		return MinecraftDeadFireCoral
	case "minecraft:dead_horn_coral":
		return MinecraftDeadHornCoral
	case "minecraft:dead_tube_coral":
		return MinecraftDeadTubeCoral
	case "minecraft:deepslate":
		return MinecraftDeepslate
	case "minecraft:deepslate_bricks":
		return MinecraftDeepslateBricks
	case "minecraft:deepslate_iron_ore":
		return MinecraftDeepslateIronOre
	case "minecraft:detector_rail":
		return MinecraftDetectorRail
	case "minecraft:diorite":
		return MinecraftDiorite
	case "minecraft:diorite_slab":
		return MinecraftDioriteSlab
	case "minecraft:diorite_stairs":
		return MinecraftDioriteStairs
	case "minecraft:dirt":
		return MinecraftDirt
	case "minecraft:dirt_path":
		return MinecraftDirtPath
	case "minecraft:dragon_head":
		return MinecraftDragonHead
	case "minecraft:dragon_head_wall":
		return MinecraftDragonHeadWall
	case "minecraft:dripstone_block":
		return MinecraftDripstoneBlock
	case "minecraft:end_portal_frame":
		return MinecraftEndPortalFrame
	case "minecraft:end_rod":
		return MinecraftEndRod
	case "minecraft:end_stone":
		return MinecraftEndStone
	case "minecraft:end_stone_brick_slab":
		return MinecraftEndStoneBrickSlab
	case "minecraft:end_stone_brick_stairs":
		return MinecraftEndStoneBrickStairs
	case "minecraft:end_stone_brick_wall":
		return MinecraftEndStoneBrickWall
	case "minecraft:end_stone_bricks":
		return MinecraftEndStoneBricks
	case "minecraft:exposed_copper":
		return MinecraftExposedCopper
	case "minecraft:farmland":
		return MinecraftFarmland
	case "minecraft:fern":
		return MinecraftFern
	case "minecraft:fire":
		return MinecraftFire
	case "minecraft:fire_coral_block":
		return MinecraftFireCoralBlock
	case "minecraft:flowering_azalea_leaves":
		return MinecraftFloweringAzaleaLeaves
	case "minecraft:glass":
		return MinecraftGlass
	case "minecraft:glass_pane":
		return MinecraftGlassPane
	case "minecraft:glowstone":
		return MinecraftGlowstone
	case "minecraft:granite":
		return MinecraftGranite
	case "minecraft:granite_slab":
		return MinecraftGraniteSlab
	case "minecraft:granite_stairs":
		return MinecraftGraniteStairs
	case "minecraft:grass_block":
		return MinecraftGrassBlock
	case "minecraft:gravel":
		return MinecraftGravel
	case "minecraft:gray_carpet":
		return MinecraftGrayCarpet
	case "minecraft:gray_wool":
		return MinecraftGrayWool
	case "minecraft:green_carpet":
		return MinecraftGreenCarpet
	case "minecraft:green_stained_glass":
		return MinecraftGreenStainedGlass
	case "minecraft:green_wool":
		return MinecraftGreenWool
	case "minecraft:hay_block":
		return MinecraftHayBlock
	case "minecraft:horn_coral_block":
		return MinecraftHornCoralBlock
	case "minecraft:ice":
		return MinecraftIce
	case "minecraft:iron_bars":
		return MinecraftIronBars
	case "minecraft:iron_ore":
		return MinecraftIronOre
	case "minecraft:jack_o_lantern":
		return MinecraftJackOLantern
	case "minecraft:jungle_fence":
		return MinecraftJungleFence
	case "minecraft:jungle_leaves":
		return MinecraftJungleLeaves
	case "minecraft:jungle_log":
		return MinecraftJungleLog
	case "minecraft:jungle_planks":
		return MinecraftJunglePlanks
	case "minecraft:jungle_slab":
		return MinecraftJungleSlab
	case "minecraft:jungle_stairs":
		return MinecraftJungleStairs
	case "minecraft:kelp":
		return MinecraftKelp
	case "minecraft:ladder":
		return MinecraftLadder
	case "minecraft:large_amethyst_bud":
		return MinecraftLargeAmethystBud
	case "minecraft:large_fern":
		return MinecraftLargeFern
	case "minecraft:lava":
		return MinecraftLava
	case "minecraft:leaf_litter":
		return MinecraftLeafLitter
	case "minecraft:light_blue_carpet":
		return MinecraftLightBlueCarpet
	case "minecraft:light_blue_wool":
		return MinecraftLightBlueWool
	case "minecraft:light_gray_carpet":
		return MinecraftLightGrayCarpet
	case "minecraft:light_gray_terracotta":
		return MinecraftLightGrayTerracotta
	case "minecraft:light_gray_wool":
		return MinecraftLightGrayWool
	case "minecraft:lilac":
		return MinecraftLilac
	case "minecraft:lily_of_the_valley":
		return MinecraftLilyOfTheValley
	case "minecraft:lily_pad":
		return MinecraftLilyPad
	case "minecraft:mangrove_leaves":
		return MinecraftMangroveLeaves
	case "minecraft:medium_amethyst_bud":
		return MinecraftMediumAmethystBud
	case "minecraft:melon":
		return MinecraftMelon
	case "minecraft:moss_block":
		return MinecraftMossBlock
	case "minecraft:moss_carpet":
		return MinecraftMossCarpet
	case "minecraft:mossy_cobblestone":
		return MinecraftMossyCobblestone
	case "minecraft:mossy_cobblestone_slab":
		return MinecraftMossyCobblestoneSlab
	case "minecraft:mossy_stone_brick_slab":
		return MinecraftMossyStoneBrickSlab
	case "minecraft:mossy_stone_bricks":
		return MinecraftMossyStoneBricks
	case "minecraft:mud":
		return MinecraftMud
	case "minecraft:mud_brick_slab":
		return MinecraftMudBrickSlab
	case "minecraft:mycelium":
		return MinecraftMycelium
	case "minecraft:nether_brick_slab":
		return MinecraftNetherBrickSlab
	case "minecraft:nether_brick_stairs":
		return MinecraftNetherBrickStairs
	case "minecraft:nether_bricks":
		return MinecraftNetherBricks
	case "minecraft:nether_wart":
		return MinecraftNetherWart
	case "minecraft:nether_wart_block":
		return MinecraftNetherWartBlock
	case "minecraft:netherrack":
		return MinecraftNetherrack
	case "minecraft:oak_fence":
		return MinecraftOakFence
	case "minecraft:oak_leaves":
		return MinecraftOakLeaves
	case "minecraft:oak_log":
		return MinecraftOakLog
	case "minecraft:oak_planks":
		return MinecraftOakPlanks
	case "minecraft:oak_slab":
		return MinecraftOakSlab
	case "minecraft:oak_stairs":
		return MinecraftOakStairs
	case "minecraft:oak_trapdoor":
		return MinecraftOakTrapdoor
	case "minecraft:obsidian":
		return MinecraftObsidian
	case "minecraft:orange_carpet":
		return MinecraftOrangeCarpet
	case "minecraft:orange_concrete":
		return MinecraftOrangeConcrete
	case "minecraft:orange_terracotta":
		return MinecraftOrangeTerracotta
	case "minecraft:orange_tulip":
		return MinecraftOrangeTulip
	case "minecraft:orange_wool":
		return MinecraftOrangeWool
	case "minecraft:oxeye_daisy":
		return MinecraftOxeyeDaisy
	case "minecraft:oxidized_copper":
		return MinecraftOxidizedCopper
	case "minecraft:oxidized_copper_bulb":
		return MinecraftOxidizedCopperBulb
	case "minecraft:oxidized_cut_copper":
		return MinecraftOxidizedCutCopper
	case "minecraft:oxidized_cut_copper_slab":
		return MinecraftOxidizedCutCopperSlab
	case "minecraft:oxidized_cut_copper_stairs":
		return MinecraftOxidizedCutCopperStairs
	case "minecraft:packed_ice":
		return MinecraftPackedIce
	case "minecraft:packed_mud":
		return MinecraftPackedMud
	case "minecraft:pale_moss_block":
		return MinecraftPaleMossBlock
	case "minecraft:pale_oak_leaves":
		return MinecraftPaleOakLeaves
	case "minecraft:pale_oak_slab":
		return MinecraftPaleOakSlab
	case "minecraft:peony":
		return MinecraftPeony
	case "minecraft:pink_petals":
		return MinecraftPinkPetals
	case "minecraft:pink_wool":
		return MinecraftPinkWool
	case "minecraft:podzol":
		return MinecraftPodzol
	case "minecraft:pointed_dripstone":
		return MinecraftPointedDripstone
	case "minecraft:polished_andesite":
		return MinecraftPolishedAndesite
	case "minecraft:polished_andesite_slab":
		return MinecraftPolishedAndesiteSlab
	case "minecraft:polished_andesite_stairs":
		return MinecraftPolishedAndesiteStairs
	case "minecraft:polished_basalt":
		return MinecraftPolishedBasalt
	case "minecraft:polished_blackstone_brick_slab":
		return MinecraftPolishedBlackstoneBrickSlab
	case "minecraft:polished_blackstone_brick_stairs":
		return MinecraftPolishedBlackstoneBrickStairs
	case "minecraft:polished_blackstone_bricks":
		return MinecraftPolishedBlackstoneBricks
	case "minecraft:polished_blackstone_slab":
		return MinecraftPolishedBlackstoneSlab
	case "minecraft:polished_blackstone_stairs":
		return MinecraftPolishedBlackstoneStairs
	case "minecraft:polished_deepslate":
		return MinecraftPolishedDeepslate
	case "minecraft:polished_deepslate_slab":
		return MinecraftPolishedDeepslateSlab
	case "minecraft:polished_diorite":
		return MinecraftPolishedDiorite
	case "minecraft:polished_diorite_slab":
		return MinecraftPolishedDioriteSlab
	case "minecraft:polished_diorite_stairs":
		return MinecraftPolishedDioriteStairs
	case "minecraft:polished_granite":
		return MinecraftPolishedGranite
	case "minecraft:polished_granite_stairs":
		return MinecraftPolishedGraniteStairs
	case "minecraft:polished_sandstone":
		return MinecraftPolishedSandstone
	case "minecraft:poppy":
		return MinecraftPoppy
	case "minecraft:powder_snow":
		return MinecraftPowderSnow
	case "minecraft:powered_rail":
		return MinecraftPoweredRail
	case "minecraft:prismarine":
		return MinecraftPrismarine
	case "minecraft:prismarine_bricks":
		return MinecraftPrismarineBricks
	case "minecraft:pumpkin":
		return MinecraftPumpkin
	case "minecraft:purple_carpet":
		return MinecraftPurpleCarpet
	case "minecraft:purple_wool":
		return MinecraftPurpleWool
	case "minecraft:purpur_block":
		return MinecraftPurpurBlock
	case "minecraft:purpur_pillar":
		return MinecraftPurpurPillar
	case "minecraft:purpur_slab":
		return MinecraftPurpurSlab
	case "minecraft:purpur_stairs":
		return MinecraftPurpurStairs
	case "minecraft:quartz_block":
		return MinecraftQuartzBlock
	case "minecraft:quartz_pillar":
		return MinecraftQuartzPillar
	case "minecraft:quartz_slab":
		return MinecraftQuartzSlab
	case "minecraft:rail":
		return MinecraftRail
	case "minecraft:red_mushroom":
		return MinecraftRedMushroom
	case "minecraft:red_mushroom_block":
		return MinecraftRedMushroomBlock
	case "minecraft:red_nether_bricks":
		return MinecraftRedNetherBricks
	case "minecraft:red_sand":
		return MinecraftRedSand
	case "minecraft:red_sandstone_slab":
		return MinecraftRedSandstoneSlab
	case "minecraft:red_stained_glass":
		return MinecraftRedStainedGlass
	case "minecraft:red_terracotta":
		return MinecraftRedTerracotta
	case "minecraft:red_tulip":
		return MinecraftRedTulip
	case "minecraft:red_wool":
		return MinecraftRedWool
	case "minecraft:redstone_block":
		return MinecraftRedstoneBlock
	case "minecraft:rose_bush":
		return MinecraftRoseBush
	case "minecraft:sand":
		return MinecraftSand
	case "minecraft:sandstone":
		return MinecraftSandstone
	case "minecraft:sandstone_slab":
		return MinecraftSandstoneSlab
	case "minecraft:sandstone_stairs":
		return MinecraftSandstoneStairs
	case "minecraft:sculk":
		return MinecraftSculk
	case "minecraft:sculk_catalyst":
		return MinecraftSculkCatalyst
	case "minecraft:sculk_sensor":
		return MinecraftSculkSensor
	case "minecraft:sculk_vein":
		return MinecraftSculkVein
	case "minecraft:sea_lantern":
		return MinecraftSeaLantern
	case "minecraft:seagrass":
		return MinecraftSeagrass
	case "minecraft:short_dry_grass":
		return MinecraftShortDryGrass
	case "minecraft:short_grass":
		return MinecraftShortGrass
	case "minecraft:small_amethyst_bud":
		return MinecraftSmallAmethystBud
	case "minecraft:smooth_basalt":
		return MinecraftSmoothBasalt
	case "minecraft:smooth_sandstone":
		return MinecraftSmoothSandstone
	case "minecraft:smooth_sandstone_slab":
		return MinecraftSmoothSandstoneSlab
	case "minecraft:smooth_stone":
		return MinecraftSmoothStone
	case "minecraft:smooth_stone_slab":
		return MinecraftSmoothStoneSlab
	case "minecraft:snow":
		return MinecraftSnow
	case "minecraft:snow_block":
		return MinecraftSnowBlock
	case "minecraft:soul_sand":
		return MinecraftSoulSand
	case "minecraft:spruce_fence":
		return MinecraftSpruceFence
	case "minecraft:spruce_leaves":
		return MinecraftSpruceLeaves
	case "minecraft:spruce_log":
		return MinecraftSpruceLog
	case "minecraft:spruce_planks":
		return MinecraftSprucePlanks
	case "minecraft:spruce_slab":
		return MinecraftSpruceSlab
	case "minecraft:spruce_stairs":
		return MinecraftSpruceStairs
	case "minecraft:spruce_trapdoor":
		return MinecraftSpruceTrapdoor
	case "minecraft:stone":
		return MinecraftStone
	case "minecraft:stone_brick_slab":
		return MinecraftStoneBrickSlab
	case "minecraft:stone_brick_stairs":
		return MinecraftStoneBrickStairs
	case "minecraft:stone_brick_wall":
		return MinecraftStoneBrickWall
	case "minecraft:stone_bricks":
		return MinecraftStoneBricks
	case "minecraft:stone_slab":
		return MinecraftStoneSlab
	case "minecraft:stone_stairs":
		return MinecraftStoneStairs
	case "minecraft:sugar_cane":
		return MinecraftSugarCane
	case "minecraft:sunflower":
		return MinecraftSunflower
	case "minecraft:tall_dry_grass":
		return MinecraftTallDryGrass
	case "minecraft:tall_grass":
		return MinecraftTallGrass
	case "minecraft:tall_seagrass":
		return MinecraftTallSeagrass
	case "minecraft:terracotta":
		return MinecraftTerracotta
	case "minecraft:torch":
		return MinecraftTorch
	case "minecraft:tube_coral_block":
		return MinecraftTubeCoralBlock
	case "minecraft:tuff":
		return MinecraftTuff
	case "minecraft:tuff_brick_slab":
		return MinecraftTuffBrickSlab
	case "minecraft:tuff_brick_stairs":
		return MinecraftTuffBrickStairs
	case "minecraft:tuff_bricks":
		return MinecraftTuffBricks
	case "minecraft:vine":
		return MinecraftVine
	case "minecraft:wall_torch":
		return MinecraftWallTorch
	case "minecraft:warped_roots":
		return MinecraftWarpedRoots
	case "minecraft:warped_wart_block":
		return MinecraftWarpedWartBlock
	case "minecraft:water":
		return MinecraftWater
	case "minecraft:waxed_chiseled_copper":
		return MinecraftWaxedChiseledCopper
	case "minecraft:waxed_copper_block":
		return MinecraftWaxedCopperBlock
	case "minecraft:waxed_copper_bulb":
		return MinecraftWaxedCopperBulb
	case "minecraft:waxed_cut_copper":
		return MinecraftWaxedCutCopper
	case "minecraft:waxed_cut_copper_slab":
		return MinecraftWaxedCutCopperSlab
	case "minecraft:waxed_cut_copper_stairs":
		return MinecraftWaxedCutCopperStairs
	case "minecraft:waxed_exposed_copper":
		return MinecraftWaxedExposedCopper
	case "minecraft:waxed_oxidized_copper":
		return MinecraftWaxedOxidizedCopper
	case "minecraft:waxed_oxidized_copper_bulb":
		return MinecraftWaxedOxidizedCopperBulb
	case "minecraft:waxed_oxidized_cut_copper":
		return MinecraftWaxedOxidizedCutCopper
	case "minecraft:waxed_oxidized_cut_copper_slab":
		return MinecraftWaxedOxidizedCutCopperSlab
	case "minecraft:waxed_oxidized_cut_copper_stairs":
		return MinecraftWaxedOxidizedCutCopperStairs
	case "minecraft:waxed_weathered_copper":
		return MinecraftWaxedWeatheredCopper
	case "minecraft:weathered_copper":
		return MinecraftWeatheredCopper
	case "minecraft:wheat":
		return MinecraftWheat
	case "minecraft:white_carpet":
		return MinecraftWhiteCarpet
	case "minecraft:white_stained_glass":
		return MinecraftWhiteStainedGlass
	case "minecraft:white_terracotta":
		return MinecraftWhiteTerracotta
	case "minecraft:white_wool":
		return MinecraftWhiteWool
	case "minecraft:wildflowers":
		return MinecraftWildflowers
	case "minecraft:yellow_carpet":
		return MinecraftYellowCarpet
	case "minecraft:yellow_terracotta":
		return MinecraftYellowTerracotta
	case "minecraft:yellow_wool":
		return MinecraftYellowWool

	default:
		return Invalid
	}
}

var Palette = [319]color.RGBA{
	{R: 0x00, G: 0x4c, B: 0x00, A: 0xff}, // minecraft:acacia_leaves
	{R: 0xad, G: 0x70, B: 0x4c, A: 0xff}, // minecraft:acacia_planks
	{R: 0xad, G: 0x70, B: 0x4c, A: 0xff}, // minecraft:acacia_slab
	{R: 0xad, G: 0x70, B: 0x4c, A: 0xff}, // minecraft:acacia_stairs
	{R: 0xad, G: 0x70, B: 0x4c, A: 0xff}, // minecraft:acacia_trapdoor
	{R: 0xff, G: 0x00, B: 0xff, A: 0xff}, // minecraft:air
	{R: 0x6a, G: 0x4a, B: 0x96, A: 0xff}, // minecraft:amethyst_block
	{R: 0x8d, G: 0x63, B: 0xc7, A: 0xff}, // minecraft:amethyst_cluster
	{R: 0xff, G: 0x00, B: 0xff, A: 0xff}, // minecraft:ancient_debris
	{R: 0x9c, G: 0x9c, B: 0x9a, A: 0xff}, // minecraft:andesite
	{R: 0x9c, G: 0x9c, B: 0x9a, A: 0xff}, // minecraft:andesite_slab
	{R: 0x00, G: 0x4c, B: 0x00, A: 0xff}, // minecraft:azalea_leaves
	{R: 0xff, G: 0xff, B: 0xc8, A: 0xff}, // minecraft:azure_bluet
	{R: 0x19, G: 0x7f, B: 0x19, A: 0xff}, // minecraft:bamboo
	{R: 0xb5, G: 0xb4, B: 0x79, A: 0xff}, // minecraft:bamboo_slab
	{R: 0xb5, G: 0xb4, B: 0x79, A: 0xff}, // minecraft:bamboo_trapdoor
	{R: 0x45, G: 0x48, B: 0x4d, A: 0xff}, // minecraft:basalt
	{R: 0x56, G: 0x56, B: 0x56, A: 0xff}, // minecraft:bedrock
	{R: 0xdb, G: 0xd0, B: 0xaf, A: 0xff}, // minecraft:birch_fence
	{R: 0x1e, G: 0x46, B: 0x21, A: 0xff}, // minecraft:birch_leaves
	{R: 0xbd, G: 0xbc, B: 0xbb, A: 0xff}, // minecraft:birch_log
	{R: 0xbd, G: 0xbc, B: 0xbb, A: 0xff}, // minecraft:birch_planks
	{R: 0xdb, G: 0xd0, B: 0xaf, A: 0xff}, // minecraft:birch_slab
	{R: 0xdb, G: 0xd0, B: 0xaf, A: 0xff}, // minecraft:birch_stairs
	{R: 0xbd, G: 0xbc, B: 0xbb, A: 0xff}, // minecraft:birch_trapdoor
	{R: 0x1a, G: 0x1a, B: 0x1a, A: 0xff}, // minecraft:black_wool
	{R: 0x1a, G: 0x22, B: 0x78, A: 0xff}, // minecraft:blue_carpet
	{R: 0x59, G: 0x7f, B: 0xe5, A: 0xff}, // minecraft:blue_ice
	{R: 0x1a, G: 0x22, B: 0x78, A: 0xff}, // minecraft:blue_wool
	{R: 0xfd, G: 0xbb, B: 0x32, A: 0xff}, // minecraft:brain_coral_block
	{R: 0x8c, G: 0x4f, B: 0x2a, A: 0xff}, // minecraft:brick_slab
	{R: 0x8c, G: 0x4f, B: 0x2a, A: 0xff}, // minecraft:brick_stairs
	{R: 0x8c, G: 0x4f, B: 0x2a, A: 0xff}, // minecraft:bricks
	{R: 0x66, G: 0x42, B: 0x1e, A: 0xff}, // minecraft:brown_carpet
	{R: 0x69, G: 0x5b, B: 0x5b, A: 0xff}, // minecraft:brown_mushroom
	{R: 0x69, G: 0x5b, B: 0x5b, A: 0xff}, // minecraft:brown_mushroom_block
	{R: 0x3b, G: 0x30, B: 0x1f, A: 0xff}, // minecraft:brown_terracotta
	{R: 0x66, G: 0x42, B: 0x1e, A: 0xff}, // minecraft:brown_wool
	{R: 0x0c, G: 0x4b, B: 0x7c, A: 0xff}, // minecraft:bubble_column
	{R: 0x74, G: 0x42, B: 0x9f, A: 0xff}, // minecraft:bubble_coral_block
	{R: 0x62, G: 0x44, B: 0x96, A: 0xff}, // minecraft:budding_amethyst
	{R: 0x44, G: 0x7f, B: 0x26, A: 0xff}, // minecraft:bush
	{R: 0x54, G: 0x70, B: 0x54, A: 0xff}, // minecraft:cactus
	{R: 0xb7, G: 0xb8, B: 0xb2, A: 0xff}, // minecraft:calcite
	{R: 0xf7, G: 0xcf, B: 0xe1, A: 0xff}, // minecraft:cherry_leaves
	{R: 0xc6, G: 0x75, B: 0x4a, A: 0xff}, // minecraft:chiseled_copper
	{R: 0xf8, G: 0xd3, B: 0xff, A: 0xff}, // minecraft:chorus_flower
	{R: 0x5a, G: 0x38, B: 0x66, A: 0xff}, // minecraft:chorus_plant
	{R: 0xbb, G: 0xc2, B: 0xc2, A: 0xff}, // minecraft:clay
	{R: 0x0e, G: 0x0e, B: 0x0e, A: 0xff}, // minecraft:coal_ore
	{R: 0x56, G: 0x44, B: 0x30, A: 0xff}, // minecraft:coarse_dirt
	{R: 0x36, G: 0x37, B: 0x3f, A: 0xff}, // minecraft:cobbled_deepslate
	{R: 0x36, G: 0x37, B: 0x3f, A: 0xff}, // minecraft:cobbled_deepslate_slab
	{R: 0x36, G: 0x37, B: 0x3f, A: 0xff}, // minecraft:cobbled_deepslate_stairs
	{R: 0x36, G: 0x37, B: 0x3f, A: 0xff}, // minecraft:cobbled_deepslate_wall
	{R: 0x5e, G: 0x5e, B: 0x5e, A: 0xff}, // minecraft:cobblestone
	{R: 0x5e, G: 0x5e, B: 0x5e, A: 0xff}, // minecraft:cobblestone_slab
	{R: 0x5e, G: 0x5e, B: 0x5e, A: 0xff}, // minecraft:cobblestone_stairs
	{R: 0x5e, G: 0x5e, B: 0x5e, A: 0xff}, // minecraft:cobblestone_wall
	{R: 0xc6, G: 0x75, B: 0x4a, A: 0xff}, // minecraft:copper_block
	{R: 0xc6, G: 0x75, B: 0x4a, A: 0xff}, // minecraft:copper_bulb
	{R: 0xb8, G: 0x73, B: 0x33, A: 0xff}, // minecraft:copper_ore
	{R: 0x64, G: 0x95, B: 0xed, A: 0xff}, // minecraft:cornflower
	{R: 0x8e, G: 0x8e, B: 0x8e, A: 0xff}, // minecraft:cracked_stone_bricks
	{R: 0x80, G: 0x06, B: 0x06, A: 0xff}, // minecraft:crimson_nylium
	{R: 0x80, G: 0x06, B: 0x06, A: 0xff}, // minecraft:crimson_roots
	{R: 0x61, G: 0x17, B: 0x3d, A: 0xff}, // minecraft:crimson_trapdoor
	{R: 0xc6, G: 0x75, B: 0x4a, A: 0xff}, // minecraft:cut_copper
	{R: 0xc6, G: 0x75, B: 0x4a, A: 0xff}, // minecraft:cut_copper_slab
	{R: 0xc6, G: 0x75, B: 0x4a, A: 0xff}, // minecraft:cut_copper_stairs
	{R: 0xc1, G: 0xb2, B: 0x7f, A: 0xff}, // minecraft:cut_sandstone
	{R: 0x00, G: 0xa7, B: 0xd1, A: 0xff}, // minecraft:cyan_carpet
	{R: 0x00, G: 0xa7, B: 0xd1, A: 0xff}, // minecraft:cyan_wool
	{R: 0xff, G: 0xff, B: 0x00, A: 0xff}, // minecraft:dandelion
	{R: 0x47, G: 0x36, B: 0x2e, A: 0xff}, // minecraft:dark_oak_fence
	{R: 0x00, G: 0x3a, B: 0x00, A: 0xff}, // minecraft:dark_oak_leaves
	{R: 0x47, G: 0x36, B: 0x2e, A: 0xff}, // minecraft:dark_oak_log
	{R: 0x47, G: 0x36, B: 0x2e, A: 0xff}, // minecraft:dark_oak_planks
	{R: 0x47, G: 0x36, B: 0x2e, A: 0xff}, // minecraft:dark_oak_slab
	{R: 0x47, G: 0x36, B: 0x2e, A: 0xff}, // minecraft:dark_oak_stairs
	{R: 0x47, G: 0x36, B: 0x2e, A: 0xff}, // minecraft:dark_oak_trapdoor
	{R: 0x31, G: 0x6e, B: 0x6e, A: 0xff}, // minecraft:dark_prismarine_slab
	{R: 0xff, G: 0x00, B: 0xff, A: 0xff}, // minecraft:dead_brain_coral
	{R: 0xff, G: 0x00, B: 0xff, A: 0xff}, // minecraft:dead_bubble_coral
	{R: 0xaa, G: 0x8c, B: 0x59, A: 0xff}, // minecraft:dead_bush
	{R: 0xff, G: 0x00, B: 0xff, A: 0xff}, // minecraft:dead_fire_coral
	{R: 0xff, G: 0x00, B: 0xff, A: 0xff}, // minecraft:dead_horn_coral
	{R: 0xff, G: 0x00, B: 0xff, A: 0xff}, // minecraft:dead_tube_coral
	{R: 0x36, G: 0x37, B: 0x3f, A: 0xff}, // minecraft:deepslate
	{R: 0x36, G: 0x37, B: 0x3f, A: 0xff}, // minecraft:deepslate_bricks
	{R: 0x61, G: 0x55, B: 0x45, A: 0xff}, // minecraft:deepslate_iron_ore
	{R: 0xa0, G: 0xa1, B: 0xa1, A: 0xff}, // minecraft:detector_rail
	{R: 0xdc, G: 0xda, B: 0xdd, A: 0xff}, // minecraft:diorite
	{R: 0xdc, G: 0xda, B: 0xdd, A: 0xff}, // minecraft:diorite_slab
	{R: 0xdc, G: 0xda, B: 0xdd, A: 0xff}, // minecraft:diorite_stairs
	{R: 0x60, G: 0x4c, B: 0x35, A: 0xff}, // minecraft:dirt
	{R: 0x60, G: 0x4c, B: 0x35, A: 0xff}, // minecraft:dirt_path
	{R: 0x19, G: 0x0f, B: 0x1f, A: 0xff}, // minecraft:dragon_head
	{R: 0x19, G: 0x0f, B: 0x1f, A: 0xff}, // minecraft:dragon_head_wall
	{R: 0x80, G: 0x6b, B: 0x5b, A: 0xff}, // minecraft:dripstone_block
	{R: 0x13, G: 0x4a, B: 0x1c, A: 0xff}, // minecraft:end_portal_frame
	{R: 0xff, G: 0xfe, B: 0xeb, A: 0xff}, // minecraft:end_rod
	{R: 0xdd, G: 0xe0, B: 0xa8, A: 0xff}, // minecraft:end_stone
	{R: 0xdd, G: 0xe0, B: 0xa8, A: 0xff}, // minecraft:end_stone_brick_slab
	{R: 0xdd, G: 0xe0, B: 0xa8, A: 0xff}, // minecraft:end_stone_brick_stairs
	{R: 0xdd, G: 0xe0, B: 0xa8, A: 0xff}, // minecraft:end_stone_brick_wall
	{R: 0xdd, G: 0xe0, B: 0xa8, A: 0xff}, // minecraft:end_stone_bricks
	{R: 0xb8, G: 0x73, B: 0x33, A: 0xff}, // minecraft:exposed_copper
	{R: 0x60, G: 0x4c, B: 0x35, A: 0xff}, // minecraft:farmland
	{R: 0x44, G: 0x7f, B: 0x26, A: 0xff}, // minecraft:fern
	{R: 0xff, G: 0xc0, B: 0x45, A: 0xff}, // minecraft:fire
	{R: 0xff, G: 0x40, B: 0x40, A: 0xff}, // minecraft:fire_coral_block
	{R: 0xbf, G: 0x62, B: 0xab, A: 0xff}, // minecraft:flowering_azalea_leaves
	{R: 0xcc, G: 0xe4, B: 0xff, A: 0xff}, // minecraft:glass
	{R: 0xcc, G: 0xe4, B: 0xff, A: 0xff}, // minecraft:glass_pane
	{R: 0xe3, G: 0xcd, B: 0x8f, A: 0xff}, // minecraft:glowstone
	{R: 0x4c, G: 0x4c, B: 0x4c, A: 0xff}, // minecraft:granite
	{R: 0x94, G: 0x5a, B: 0x37, A: 0xff}, // minecraft:granite_slab
	{R: 0x94, G: 0x5a, B: 0x37, A: 0xff}, // minecraft:granite_stairs
	{R: 0x44, G: 0x7f, B: 0x26, A: 0xff}, // minecraft:grass_block
	{R: 0x75, G: 0x75, B: 0x75, A: 0xff}, // minecraft:gravel
	{R: 0x8f, G: 0x8e, B: 0x8d, A: 0xff}, // minecraft:gray_carpet
	{R: 0x8f, G: 0x8e, B: 0x8d, A: 0xff}, // minecraft:gray_wool
	{R: 0x42, G: 0x61, B: 0x17, A: 0xff}, // minecraft:green_carpet
	{R: 0xa6, G: 0xbf, B: 0xa8, A: 0xff}, // minecraft:green_stained_glass
	{R: 0x42, G: 0x61, B: 0x17, A: 0xff}, // minecraft:green_wool
	{R: 0xad, G: 0x99, B: 0x36, A: 0xff}, // minecraft:hay_block
	{R: 0x47, G: 0x60, B: 0xe9, A: 0xff}, // minecraft:horn_coral_block
	{R: 0x7f, G: 0xb2, B: 0xe5, A: 0xff}, // minecraft:ice
	{R: 0x94, G: 0x94, B: 0x94, A: 0xff}, // minecraft:iron_bars
	{R: 0xad, G: 0xa0, B: 0x87, A: 0xff}, // minecraft:iron_ore
	{R: 0xb8, G: 0x65, B: 0x00, A: 0xff}, // minecraft:jack_o_lantern
	{R: 0xa8, G: 0x87, B: 0x74, A: 0xff}, // minecraft:jungle_fence
	{R: 0x1c, G: 0x74, B: 0x02, A: 0xff}, // minecraft:jungle_leaves
	{R: 0x5e, G: 0x4b, B: 0x39, A: 0xff}, // minecraft:jungle_log
	{R: 0xa8, G: 0x87, B: 0x74, A: 0xff}, // minecraft:jungle_planks
	{R: 0xa8, G: 0x87, B: 0x74, A: 0xff}, // minecraft:jungle_slab
	{R: 0xa8, G: 0x87, B: 0x74, A: 0xff}, // minecraft:jungle_stairs
	{R: 0x00, G: 0x33, B: 0x00, A: 0xff}, // minecraft:kelp
	{R: 0xbf, G: 0xa5, B: 0x6b, A: 0xff}, // minecraft:ladder
	{R: 0x7c, G: 0x56, B: 0xb0, A: 0xff}, // minecraft:large_amethyst_bud
	{R: 0x44, G: 0x7f, B: 0x26, A: 0xff}, // minecraft:large_fern
	{R: 0xff, G: 0x6e, B: 0x3a, A: 0xff}, // minecraft:lava
	{R: 0x00, G: 0x4c, B: 0x00, A: 0xff}, // minecraft:leaf_litter
	{R: 0x54, G: 0xbf, B: 0xf0, A: 0xff}, // minecraft:light_blue_carpet
	{R: 0x54, G: 0xbf, B: 0xf0, A: 0xff}, // minecraft:light_blue_wool
	{R: 0x9e, G: 0xa2, B: 0xa3, A: 0xff}, // minecraft:light_gray_carpet
	{R: 0x7f, G: 0x4f, B: 0x1e, A: 0xff}, // minecraft:light_gray_terracotta
	{R: 0x9e, G: 0xa2, B: 0xa3, A: 0xff}, // minecraft:light_gray_wool
	{R: 0xe1, G: 0xc4, B: 0xff, A: 0xff}, // minecraft:lilac
	{R: 0xe5, G: 0xff, B: 0xe5, A: 0xff}, // minecraft:lily_of_the_valley
	{R: 0x00, G: 0x3f, B: 0x00, A: 0xff}, // minecraft:lily_pad
	{R: 0x00, G: 0x3f, B: 0x00, A: 0xff}, // minecraft:mangrove_leaves
	{R: 0x7c, G: 0x56, B: 0xb0, A: 0xff}, // minecraft:medium_amethyst_bud
	{R: 0x89, G: 0xb0, B: 0x2e, A: 0xff}, // minecraft:melon
	{R: 0x48, G: 0x5c, B: 0x38, A: 0xff}, // minecraft:moss_block
	{R: 0x48, G: 0x5c, B: 0x38, A: 0xff}, // minecraft:moss_carpet
	{R: 0x3b, G: 0x4a, B: 0x21, A: 0xff}, // minecraft:mossy_cobblestone
	{R: 0x3b, G: 0x4a, B: 0x21, A: 0xff}, // minecraft:mossy_cobblestone_slab
	{R: 0x3b, G: 0x4a, B: 0x21, A: 0xff}, // minecraft:mossy_stone_brick_slab
	{R: 0x3b, G: 0x4a, B: 0x21, A: 0xff}, // minecraft:mossy_stone_bricks
	{R: 0x49, G: 0x38, B: 0x2b, A: 0xff}, // minecraft:mud
	{R: 0x73, G: 0x59, B: 0x45, A: 0xff}, // minecraft:mud_brick_slab
	{R: 0x4d, G: 0x3f, B: 0x4b, A: 0xff}, // minecraft:mycelium
	{R: 0x51, G: 0x15, B: 0x15, A: 0xff}, // minecraft:nether_brick_slab
	{R: 0x51, G: 0x15, B: 0x15, A: 0xff}, // minecraft:nether_brick_stairs
	{R: 0x51, G: 0x15, B: 0x15, A: 0xff}, // minecraft:nether_bricks
	{R: 0x80, G: 0x06, B: 0x06, A: 0xff}, // minecraft:nether_wart
	{R: 0x80, G: 0x06, B: 0x06, A: 0xff}, // minecraft:nether_wart_block
	{R: 0x63, G: 0x2f, B: 0x2f, A: 0xff}, // minecraft:netherrack
	{R: 0xbf, G: 0xa5, B: 0x6b, A: 0xff}, // minecraft:oak_fence
	{R: 0x00, G: 0x4c, B: 0x00, A: 0xff}, // minecraft:oak_leaves
	{R: 0x54, G: 0x47, B: 0x41, A: 0xff}, // minecraft:oak_log
	{R: 0xbf, G: 0xa5, B: 0x6b, A: 0xff}, // minecraft:oak_planks
	{R: 0xbf, G: 0xa5, B: 0x6b, A: 0xff}, // minecraft:oak_slab
	{R: 0xbf, G: 0xa5, B: 0x6b, A: 0xff}, // minecraft:oak_stairs
	{R: 0xbf, G: 0xa5, B: 0x6b, A: 0xff}, // minecraft:oak_trapdoor
	{R: 0x19, G: 0x0f, B: 0x1f, A: 0xff}, // minecraft:obsidian
	{R: 0xd6, G: 0x76, B: 0x36, A: 0xff}, // minecraft:orange_carpet
	{R: 0xc9, G: 0x56, B: 0x24, A: 0xff}, // minecraft:orange_concrete
	{R: 0x7f, G: 0x42, B: 0x16, A: 0xff}, // minecraft:orange_terracotta
	{R: 0xfd, G: 0x99, B: 0x54, A: 0xff}, // minecraft:orange_tulip
	{R: 0xd6, G: 0x76, B: 0x36, A: 0xff}, // minecraft:orange_wool
	{R: 0xff, G: 0xff, B: 0xc8, A: 0xff}, // minecraft:oxeye_daisy
	{R: 0x70, G: 0xb5, B: 0x96, A: 0xff}, // minecraft:oxidized_copper
	{R: 0x70, G: 0xb5, B: 0x96, A: 0xff}, // minecraft:oxidized_copper_bulb
	{R: 0x70, G: 0xb5, B: 0x96, A: 0xff}, // minecraft:oxidized_cut_copper
	{R: 0x70, G: 0xb5, B: 0x96, A: 0xff}, // minecraft:oxidized_cut_copper_slab
	{R: 0x70, G: 0xb5, B: 0x96, A: 0xff}, // minecraft:oxidized_cut_copper_stairs
	{R: 0x66, G: 0x8c, B: 0xe5, A: 0xff}, // minecraft:packed_ice
	{R: 0x73, G: 0x59, B: 0x45, A: 0xff}, // minecraft:packed_mud
	{R: 0x8c, G: 0x99, B: 0x9a, A: 0xff}, // minecraft:pale_moss_block
	{R: 0x8a, G: 0x95, B: 0x8f, A: 0xff}, // minecraft:pale_oak_leaves
	{R: 0xd4, G: 0xd4, B: 0xd4, A: 0xff}, // minecraft:pale_oak_slab
	{R: 0xff, G: 0xa6, B: 0xc8, A: 0xff}, // minecraft:peony
	{R: 0xf8, G: 0xc8, B: 0xdc, A: 0xff}, // minecraft:pink_petals
	{R: 0xe8, G: 0x99, B: 0xb1, A: 0xff}, // minecraft:pink_wool
	{R: 0x37, G: 0x22, B: 0x15, A: 0xff}, // minecraft:podzol
	{R: 0x80, G: 0x6b, B: 0x5b, A: 0xff}, // minecraft:pointed_dripstone
	{R: 0x9c, G: 0x9c, B: 0x9a, A: 0xff}, // minecraft:polished_andesite
	{R: 0x9c, G: 0x9c, B: 0x9a, A: 0xff}, // minecraft:polished_andesite_slab
	{R: 0xff, G: 0xff, B: 0xff, A: 0xff}, // minecraft:polished_andesite_stairs
	{R: 0x45, G: 0x48, B: 0x4d, A: 0xff}, // minecraft:polished_basalt
	{R: 0x2e, G: 0x2d, B: 0x2e, A: 0xff}, // minecraft:polished_blackstone_brick_slab
	{R: 0x2e, G: 0x2d, B: 0x2e, A: 0xff}, // minecraft:polished_blackstone_brick_stairs
	{R: 0x2e, G: 0x2d, B: 0x2e, A: 0xff}, // minecraft:polished_blackstone_bricks
	{R: 0x2e, G: 0x2d, B: 0x2e, A: 0xff}, // minecraft:polished_blackstone_slab
	{R: 0x2e, G: 0x2d, B: 0x2e, A: 0xff}, // minecraft:polished_blackstone_stairs
	{R: 0x36, G: 0x37, B: 0x3f, A: 0xff}, // minecraft:polished_deepslate
	{R: 0x36, G: 0x37, B: 0x3f, A: 0xff}, // minecraft:polished_deepslate_slab
	{R: 0xdc, G: 0xda, B: 0xdd, A: 0xff}, // minecraft:polished_diorite
	{R: 0xdc, G: 0xda, B: 0xdd, A: 0xff}, // minecraft:polished_diorite_slab
	{R: 0xdc, G: 0xda, B: 0xdd, A: 0xff}, // minecraft:polished_diorite_stairs
	{R: 0xa3, G: 0x70, B: 0x52, A: 0xff}, // minecraft:polished_granite
	{R: 0xa3, G: 0x70, B: 0x52, A: 0xff}, // minecraft:polished_granite_stairs
	{R: 0xb1, G: 0xa1, B: 0x72, A: 0xff}, // minecraft:polished_sandstone
	{R: 0xff, G: 0x00, B: 0x00, A: 0xff}, // minecraft:poppy
	{R: 0xe5, G: 0xe5, B: 0xe5, A: 0xff}, // minecraft:powder_snow
	{R: 0xa0, G: 0xa1, B: 0xa1, A: 0xff}, // minecraft:powered_rail
	{R: 0x41, G: 0x92, B: 0x92, A: 0xff}, // minecraft:prismarine
	{R: 0x41, G: 0x92, B: 0x92, A: 0xff}, // minecraft:prismarine_bricks
	{R: 0xb8, G: 0x65, B: 0x00, A: 0xff}, // minecraft:pumpkin
	{R: 0x78, G: 0x3a, B: 0xc9, A: 0xff}, // minecraft:purple_carpet
	{R: 0x78, G: 0x3a, B: 0xc9, A: 0xff}, // minecraft:purple_wool
	{R: 0xb1, G: 0x75, B: 0xbd, A: 0xff}, // minecraft:purpur_block
	{R: 0xb1, G: 0x75, B: 0xbd, A: 0xff}, // minecraft:purpur_pillar
	{R: 0xb1, G: 0x75, B: 0xbd, A: 0xff}, // minecraft:purpur_slab
	{R: 0xb1, G: 0x75, B: 0xbd, A: 0xff}, // minecraft:purpur_stairs
	{R: 0xd9, G: 0xd8, B: 0xd0, A: 0xff}, // minecraft:quartz_block
	{R: 0xd9, G: 0xd8, B: 0xd0, A: 0xff}, // minecraft:quartz_pillar
	{R: 0xd9, G: 0xd8, B: 0xd0, A: 0xff}, // minecraft:quartz_slab
	{R: 0xa0, G: 0xa1, B: 0xa1, A: 0xff}, // minecraft:rail
	{R: 0xa6, G: 0x00, B: 0x1c, A: 0xff}, // minecraft:red_mushroom
	{R: 0xa6, G: 0x00, B: 0x1c, A: 0xff}, // minecraft:red_mushroom_block
	{R: 0x6b, G: 0x10, B: 0x10, A: 0xff}, // minecraft:red_nether_bricks
	{R: 0x7f, G: 0x3f, B: 0x1e, A: 0xff}, // minecraft:red_sand
	{R: 0xad, G: 0x5f, B: 0x2b, A: 0xff}, // minecraft:red_sandstone_slab
	{R: 0x8a, G: 0x58, B: 0x58, A: 0xff}, // minecraft:red_stained_glass
	{R: 0x47, G: 0x2a, B: 0x21, A: 0xff}, // minecraft:red_terracotta
	{R: 0xe0, G: 0x4c, B: 0x5b, A: 0xff}, // minecraft:red_tulip
	{R: 0xa6, G: 0x24, B: 0x24, A: 0xff}, // minecraft:red_wool
	{R: 0xb8, G: 0x1d, B: 0x06, A: 0xff}, // minecraft:redstone_block
	{R: 0xc8, G: 0x21, B: 0x51, A: 0xff}, // minecraft:rose_bush
	{R: 0xc2, G: 0xb2, B: 0x7f, A: 0xff}, // minecraft:sand
	{R: 0xb1, G: 0xa1, B: 0x72, A: 0xff}, // minecraft:sandstone
	{R: 0xb1, G: 0xa1, B: 0x72, A: 0xff}, // minecraft:sandstone_slab
	{R: 0xb1, G: 0xa1, B: 0x72, A: 0xff}, // minecraft:sandstone_stairs
	{R: 0x00, G: 0x2b, B: 0x33, A: 0xff}, // minecraft:sculk
	{R: 0x04, G: 0x34, B: 0x3e, A: 0xff}, // minecraft:sculk_catalyst
	{R: 0x0b, G: 0x3b, B: 0x43, A: 0xff}, // minecraft:sculk_sensor
	{R: 0x00, G: 0x35, B: 0x3e, A: 0xff}, // minecraft:sculk_vein
	{R: 0x8d, G: 0xc7, B: 0xc3, A: 0xff}, // minecraft:sea_lantern
	{R: 0x66, G: 0x9e, B: 0x59, A: 0xff}, // minecraft:seagrass
	{R: 0xaa, G: 0x99, B: 0x66, A: 0xff}, // minecraft:short_dry_grass
	{R: 0x44, G: 0x7f, B: 0x26, A: 0xff}, // minecraft:short_grass
	{R: 0x73, G: 0x50, B: 0xa4, A: 0xff}, // minecraft:small_amethyst_bud
	{R: 0x45, G: 0x48, B: 0x4d, A: 0xff}, // minecraft:smooth_basalt
	{R: 0xb1, G: 0xa1, B: 0x72, A: 0xff}, // minecraft:smooth_sandstone
	{R: 0xc1, G: 0xb2, B: 0x7f, A: 0xff}, // minecraft:smooth_sandstone_slab
	{R: 0x8e, G: 0x8e, B: 0x8e, A: 0xff}, // minecraft:smooth_stone
	{R: 0x9c, G: 0x9c, B: 0x9c, A: 0xff}, // minecraft:smooth_stone_slab
	{R: 0xe5, G: 0xe5, B: 0xe5, A: 0xff}, // minecraft:snow
	{R: 0xe5, G: 0xe5, B: 0xe5, A: 0xff}, // minecraft:snow_block
	{R: 0x5e, G: 0x50, B: 0x44, A: 0xff}, // minecraft:soul_sand
	{R: 0x80, G: 0x6e, B: 0x47, A: 0xff}, // minecraft:spruce_fence
	{R: 0x19, G: 0x3f, B: 0x19, A: 0xff}, // minecraft:spruce_leaves
	{R: 0x40, G: 0x3a, B: 0x36, A: 0xff}, // minecraft:spruce_log
	{R: 0x80, G: 0x6e, B: 0x47, A: 0xff}, // minecraft:spruce_planks
	{R: 0x80, G: 0x6e, B: 0x47, A: 0xff}, // minecraft:spruce_slab
	{R: 0x80, G: 0x6e, B: 0x47, A: 0xff}, // minecraft:spruce_stairs
	{R: 0x80, G: 0x6e, B: 0x47, A: 0xff}, // minecraft:spruce_trapdoor
	{R: 0x8e, G: 0x8e, B: 0x8e, A: 0xff}, // minecraft:stone
	{R: 0x8e, G: 0x8e, B: 0x8e, A: 0xff}, // minecraft:stone_brick_slab
	{R: 0x7f, G: 0x7f, B: 0x7f, A: 0xff}, // minecraft:stone_brick_stairs
	{R: 0x8e, G: 0x8e, B: 0x8e, A: 0xff}, // minecraft:stone_brick_wall
	{R: 0x7f, G: 0x7f, B: 0x7f, A: 0xff}, // minecraft:stone_bricks
	{R: 0x8e, G: 0x8e, B: 0x8e, A: 0xff}, // minecraft:stone_slab
	{R: 0x8e, G: 0x8e, B: 0x8e, A: 0xff}, // minecraft:stone_stairs
	{R: 0x44, G: 0x7f, B: 0x26, A: 0xff}, // minecraft:sugar_cane
	{R: 0xff, G: 0xff, B: 0x00, A: 0xff}, // minecraft:sunflower
	{R: 0xaa, G: 0x99, B: 0x66, A: 0xff}, // minecraft:tall_dry_grass
	{R: 0x44, G: 0x7f, B: 0x26, A: 0xff}, // minecraft:tall_grass
	{R: 0x66, G: 0x9e, B: 0x59, A: 0xff}, // minecraft:tall_seagrass
	{R: 0x66, G: 0x35, B: 0x16, A: 0xff}, // minecraft:terracotta
	{R: 0xff, G: 0xc0, B: 0x45, A: 0xff}, // minecraft:torch
	{R: 0xf8, G: 0x83, B: 0x79, A: 0xff}, // minecraft:tube_coral_block
	{R: 0x61, G: 0x61, B: 0x61, A: 0xff}, // minecraft:tuff
	{R: 0x61, G: 0x61, B: 0x61, A: 0xff}, // minecraft:tuff_brick_slab
	{R: 0x61, G: 0x61, B: 0x61, A: 0xff}, // minecraft:tuff_brick_stairs
	{R: 0x61, G: 0x61, B: 0x61, A: 0xff}, // minecraft:tuff_bricks
	{R: 0x00, G: 0x4c, B: 0x00, A: 0xff}, // minecraft:vine
	{R: 0xff, G: 0xc0, B: 0x45, A: 0xff}, // minecraft:wall_torch
	{R: 0x00, G: 0x85, B: 0x85, A: 0xff}, // minecraft:warped_roots
	{R: 0x00, G: 0x85, B: 0x85, A: 0xff}, // minecraft:warped_wart_block
	{R: 0x0c, G: 0x4b, B: 0x7c, A: 0xff}, // minecraft:water
	{R: 0xc6, G: 0x75, B: 0x4a, A: 0xff}, // minecraft:waxed_chiseled_copper
	{R: 0xc6, G: 0x75, B: 0x4a, A: 0xff}, // minecraft:waxed_copper_block
	{R: 0xc6, G: 0x75, B: 0x4a, A: 0xff}, // minecraft:waxed_copper_bulb
	{R: 0xc6, G: 0x75, B: 0x4a, A: 0xff}, // minecraft:waxed_cut_copper
	{R: 0xc6, G: 0x75, B: 0x4a, A: 0xff}, // minecraft:waxed_cut_copper_slab
	{R: 0xc6, G: 0x75, B: 0x4a, A: 0xff}, // minecraft:waxed_cut_copper_stairs
	{R: 0xb8, G: 0x73, B: 0x33, A: 0xff}, // minecraft:waxed_exposed_copper
	{R: 0x70, G: 0xb5, B: 0x96, A: 0xff}, // minecraft:waxed_oxidized_copper
	{R: 0x70, G: 0xb5, B: 0x96, A: 0xff}, // minecraft:waxed_oxidized_copper_bulb
	{R: 0x70, G: 0xb5, B: 0x96, A: 0xff}, // minecraft:waxed_oxidized_cut_copper
	{R: 0x70, G: 0xb5, B: 0x96, A: 0xff}, // minecraft:waxed_oxidized_cut_copper_slab
	{R: 0x70, G: 0xb5, B: 0x96, A: 0xff}, // minecraft:waxed_oxidized_cut_copper_stairs
	{R: 0x5d, G: 0x96, B: 0x7d, A: 0xff}, // minecraft:waxed_weathered_copper
	{R: 0x5d, G: 0x96, B: 0x7d, A: 0xff}, // minecraft:weathered_copper
	{R: 0xf5, G: 0xde, B: 0xb3, A: 0xff}, // minecraft:wheat
	{R: 0xf5, G: 0xf5, B: 0xf5, A: 0xff}, // minecraft:white_carpet
	{R: 0xed, G: 0xed, B: 0xed, A: 0xff}, // minecraft:white_stained_glass
	{R: 0x7f, G: 0x54, B: 0x2b, A: 0xff}, // minecraft:white_terracotta
	{R: 0xf5, G: 0xf5, B: 0xf5, A: 0xff}, // minecraft:white_wool
	{R: 0xdb, G: 0xcc, B: 0xff, A: 0xff}, // minecraft:wildflowers
	{R: 0xff, G: 0xdd, B: 0x1f, A: 0xff}, // minecraft:yellow_carpet
	{R: 0x99, G: 0x72, B: 0x05, A: 0xff}, // minecraft:yellow_terracotta
	{R: 0xff, G: 0xdd, B: 0x1f, A: 0xff}, // minecraft:yellow_wool
	{R: 0x64, G: 0x64, B: 0x64, A: 0xff}, // default color
}
