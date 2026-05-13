package chunk

import (
	"encoding/binary"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"slices"

	"github.com/toros100/easynbt/nbt"
	"github.com/toros100/mca-viewer/palette"
)

//go:generate easynbt -types=Chunk,Section,Block

type Chunk struct {
	Status        Status
	Sections      []Section `nbt:"sections"`
	sectionLookup []int     `nbtignore:""`
	Heightmaps    struct {
		WorldSurface Heightmap `nbt:"WORLD_SURFACE"`
		OceanFloor   Heightmap `nbt:"OCEAN_FLOOR"`
	}
}

type Status struct{}

type Section struct {
	BlockStates struct {
		Pointers *UnsafePackedBitsView     `nbtignore:""`
		Palette  []Block                   `nbt:"palette"`
		Data     nbt.Option[LongArrayData] `nbt:"data"`
	} `nbt:"block_states"`
	Biomes struct {
		Pointers *UnsafePackedBitsView     `nbtignore:""`
		Palette  []BiomeID                 `nbt:"palette"`
		Data     nbt.Option[LongArrayData] `nbt:"data"`
	} `nbt:"biomes"`
	Y int8
}

type LongArrayData struct {
	Data []byte
}

func (l *LongArrayData) TagType() byte {
	return nbt.TagLongArray
}

func (l *LongArrayData) UnmarshalPayload(data []byte) (int, error) {
	if len(data) < 4 {
		return 0, nbt.ErrUnexpectedEOF
	}

	arrLen := binary.BigEndian.Uint32(data)
	if arrLen > math.MaxInt32 {
		return 0, nbt.ErrInvalidLength
	}

	if len(data) < int(arrLen)*8+4 {
		return 0, nbt.ErrUnexpectedEOF
	}

	l.Data = data[4 : int(arrLen)*8+4]

	return 4 + int(arrLen)*8, nil
}

func (c *Chunk) Reset() {
	for i := range c.Sections {
		c.Sections[i].BlockStates.Data.Ok = false
	}
}

func (c *Chunk) sectionForY(y uint16) *Section {
	if idx := c.sectionLookup[y]; idx != -1 {
		return &c.Sections[idx]
	}
	return nil
}

func (c *Chunk) BlockAt(x, y, z uint16) uint16 {
	s := c.sectionForY(y / 16)
	if s == nil {
		slog.Warn("no section found")
		return palette.MinecraftAir
	}
	if len(s.BlockStates.Palette) == 1 {
		return uint16(s.BlockStates.Palette[0].Name)
	}

	idx := s.BlockStates.Pointers.Get((y%16)*256 + 16*z + x)
	return uint16(s.BlockStates.Palette[idx].Name)
}

// func (c *Chunk) BlockAt(x, y, z uint16) uint16 {
// 	// this is very tortured to make it inline
// 	return c.getBlockAt(y/16, (y%16)*256+16*z+x)
// }
//
// func (c *Chunk) getBlockAt(y, v uint16) uint16 {
// 	s := c.sectionForY(y)
// 	if s == nil {
// 		slog.Warn("no section found")
// 		return palette.MinecraftAir
// 	}
// 	if len(s.BlockStates.Palette) == 1 {
// 		return uint16(s.BlockStates.Palette[0].Name)
// 	}
//
// 	idx := s.BlockStates.Pointers.Get(v)
// 	return uint16(s.BlockStates.Palette[idx].Name)
// }

// HACK:
const minecraftPlains = 6165284917718073199

func (c *Chunk) BiomeAt(x, y, z uint16) uint16 {
	s := c.sectionForY(y / 16)

	if len(s.Biomes.Palette) == 0 {
		slog.Warn("biomes palette length 0")
		return palette.MinecraftPlains
	} else if len(s.Biomes.Palette) == 1 {
		return uint16(s.Biomes.Palette[0])
	}

	return uint16(s.Biomes.Palette[s.Biomes.Pointers.Get(((y%16)/4)*16+(z/4)*4+x/4)])
}

func (c *Chunk) preparePointers() error {
	if c.sectionLookup == nil {
		c.sectionLookup = make([]int, len(c.Sections))
	} else {
		c.sectionLookup = slices.Grow(c.sectionLookup, len(c.Sections))
	}

	for i := range c.sectionLookup {
		c.sectionLookup[i] = -1
	}

	minY := 0
	for i := range c.Sections {
		minY = min(minY, int(c.Sections[i].Y))
	}

	for i := range c.Sections {
		s := &c.Sections[i]
		// section indices (in chunk nbt) start at -4 for the overworld and -4 in nether
		// technically there is supposed to be a field in the chunk nbt for this value too
		idx := int(s.Y) - minY
		if idx < 0 || idx >= len(c.sectionLookup) {
			return errors.New("unexpected sections layout")
			// have not seen this happen ever
		}
		c.sectionLookup[idx] = i

		if s.BlockStates.Data.Ok {
			bitWidth := max(4, bitsRequired(len(s.BlockStates.Palette)))
			if s.BlockStates.Pointers == nil {
				s.BlockStates.Pointers = new(UnsafePackedBitsView)
			}
			s.BlockStates.Pointers.Load(s.BlockStates.Data.Value.Data, bitWidth)
		}

		if s.Biomes.Data.Ok {
			bitWidthBiomes := max(1, bitsRequired(len(s.Biomes.Palette)))
			if s.Biomes.Pointers == nil {
				s.Biomes.Pointers = new(UnsafePackedBitsView)
			}
			s.Biomes.Pointers.Load(s.Biomes.Data.Value.Data, bitWidthBiomes)
		}

	}
	return nil
}

func (c *Chunk) ParseChunkData(data []byte) error {
	if c == nil {
		panic("c is nil")
	}
	c.Reset()
	_, _, err := nbt.Unmarshal(c, data)
	if err != nil {
		return err
	}
	return c.preparePointers()
}

const minecraftFullBytes = "\x00\x0eminecraft:full"

func (s *Status) UnmarshalPayload(data []byte) (int, error) {
	if len(data) < len(minecraftFullBytes) {
		return 0, errors.New("status not minecraft:full")
	}

	if string(data[:len(minecraftFullBytes)]) != minecraftFullBytes {
		return 0, errors.New("status not minecraft:full")
	}
	return len(minecraftFullBytes), nil
}

type BiomeID uint16

func (r *BiomeID) TagType() byte {
	return nbt.TagString
}

func (r *BiomeID) UnmarshalPayload(data []byte) (int, error) {
	if len(data) < 2 {
		return 0, nbt.ErrUnexpectedEOF
	}
	l := int(binary.BigEndian.Uint16(data))

	off := 2

	if off+l > len(data) {
		return 0, nbt.ErrUnexpectedEOF
	}

	*r = BiomeID(palette.BytesToBiomeIDUnsafe(data[off : off+l]))
	off += l
	return off, nil
}

type Block struct {
	Name BlockIdentifier
}

type BlockIdentifier uint16

func (r *BlockIdentifier) TagType() byte {
	return nbt.TagString
}

func (r *BlockIdentifier) UnmarshalPayload(data []byte) (int, error) {
	if len(data) < 2 {
		return 0, nbt.ErrUnexpectedEOF
	}
	l := int(binary.BigEndian.Uint16(data))

	off := 2

	if off+l > len(data) {
		return 0, nbt.ErrUnexpectedEOF
	}

	*r = BlockIdentifier(palette.BytesToBlockIDUnsafe(data[off : off+l]))

	off += l
	return off, nil
}

func (s *Status) TagType() byte {
	return nbt.TagString
}

type Heightmap [256]uint16

func (h *Heightmap) TagType() byte {
	return nbt.TagLongArray
}

func (h *Heightmap) UnmarshalPayload(data []byte) (int, error) {
	// expecting int32 length followed by 37 int64 values
	expectedBytes := 4 + 37*8

	if len(data) < expectedBytes {
		return 0, fmt.Errorf("heightmap data too short: %w", nbt.ErrUnexpectedEOF)
	}

	if !slices.Equal(data[:4], []byte{0, 0, 0, 37}) {
		return 0, errors.New("unexpected heightmap length")
	}
	UnsafeUnpackHeightmap(data[4:expectedBytes], (*[256]uint16)(h))
	return expectedBytes, nil
}
