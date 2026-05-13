package chunk

import (
	"encoding/binary"
	"fmt"
	"math"
	"slices"

	"github.com/toros100/easynbt/nbt"
)

var (
	_ nbt.Unmarshaler = (*Block)(nil)
	_ nbt.Unmarshaler = (*Chunk)(nil)
	_ nbt.Unmarshaler = (*Section)(nil)
)

func (b *Block) UnmarshalPayload(data []byte) (int, error) {
	off := 0

	foundFields0 := [1]bool{}

	for {
		if off >= len(data) {
			return 0, nbt.ErrUnexpectedEOF
		}

		tag0 := data[off]
		off += 1

		if tag0 == nbt.TagEnd {
			break
		}

		if off+2 > len(data) {
			return 0, nbt.ErrUnexpectedEOF
		}

		strLen := int(binary.BigEndian.Uint16(data[off:]))
		off += 2

		if off+strLen > len(data) {
			return 0, nbt.ErrUnexpectedEOF
		}

		strData := data[off : off+strLen]
		off += strLen

		switch string(strData) {

		case "Name":
			if foundFields0[0] {
				return 0, fmt.Errorf("on field Name: %w", nbt.ErrDuplicateValue)
			}

			if tag0 != (*BlockIdentifier)(nil).TagType() {
				return 0, nbt.ErrUnexpectedTag
			}

			k, err := b.Name.UnmarshalPayload(data[off:])
			if err != nil {
				return 0, err
			}
			off += k
			foundFields0[0] = true

		default:
			k, err := nbt.SkipPayload(tag0, data[off:])
			if err != nil {
				return 0, err
			}
			off += k
		}
	}

	for i := range foundFields0 {
		if !foundFields0[i] {
			return 0, fmt.Errorf("on field %s: %w", [1]string{"Name"}[i], nbt.ErrMissingValue)
		}
	}

	return off, nil
}

func (b *Block) TagType() byte {
	return nbt.TagCompound
}

func (c *Chunk) UnmarshalPayload(data []byte) (int, error) {
	off := 0

	foundFields0 := [3]bool{}

	for {
		if off >= len(data) {
			return 0, nbt.ErrUnexpectedEOF
		}

		tag0 := data[off]
		off += 1

		if tag0 == nbt.TagEnd {
			break
		}

		if off+2 > len(data) {
			return 0, nbt.ErrUnexpectedEOF
		}

		strLen := int(binary.BigEndian.Uint16(data[off:]))
		off += 2

		if off+strLen > len(data) {
			return 0, nbt.ErrUnexpectedEOF
		}

		strData := data[off : off+strLen]
		off += strLen

		switch string(strData) {

		case "Status":
			if foundFields0[0] {
				return 0, fmt.Errorf("on field Status: %w", nbt.ErrDuplicateValue)
			}

			if tag0 != (*Status)(nil).TagType() {
				return 0, nbt.ErrUnexpectedTag
			}

			k, err := c.Status.UnmarshalPayload(data[off:])
			if err != nil {
				return 0, err
			}
			off += k
			foundFields0[0] = true

		case "sections":
			if foundFields0[1] {
				return 0, fmt.Errorf("on field Sections (nbt: sections): %w", nbt.ErrDuplicateValue)
			}

			if tag0 != nbt.TagList {
				return 0, nbt.ErrUnexpectedTag
			}

			if off+5 > len(data) {
				return 0, nbt.ErrUnexpectedEOF
			}

			elemTag1 := data[off]
			off += 1

			listLen1 := binary.BigEndian.Uint32(data[off:])
			off += 4

			if listLen1 > math.MaxInt32 {
				return 0, nbt.ErrInvalidLength
			}

			if elemTag1 != (*Section)(nil).TagType() && !(listLen1 == 0 && elemTag1 == nbt.TagEnd) {
				return 0, nbt.ErrUnexpectedTag
			}

			if c.Sections == nil {
				c.Sections = make([]Section, int(listLen1))
			} else {
				c.Sections = slices.Grow(c.Sections, max(0, int(listLen1)))[:int(listLen1)]
			}
			list1 := c.Sections

			for i1 := range list1 {
				_ = i1

				k, err := list1[i1].UnmarshalPayload(data[off:])
				if err != nil {
					return 0, err
				}
				off += k
			}
			foundFields0[1] = true

		case "Heightmaps":
			if foundFields0[2] {
				return 0, fmt.Errorf("on field Heightmaps: %w", nbt.ErrDuplicateValue)
			}

			if tag0 != nbt.TagCompound {
				return 0, nbt.ErrUnexpectedTag
			}

			foundFields1 := [2]bool{}

			for {
				if off >= len(data) {
					return 0, nbt.ErrUnexpectedEOF
				}

				tag1 := data[off]
				off += 1

				if tag1 == nbt.TagEnd {
					break
				}

				if off+2 > len(data) {
					return 0, nbt.ErrUnexpectedEOF
				}

				strLen := int(binary.BigEndian.Uint16(data[off:]))
				off += 2

				if off+strLen > len(data) {
					return 0, nbt.ErrUnexpectedEOF
				}

				strData := data[off : off+strLen]
				off += strLen

				switch string(strData) {

				case "WORLD_SURFACE":
					if foundFields1[0] {
						return 0, fmt.Errorf("on field WorldSurface (nbt: WORLD_SURFACE): %w", nbt.ErrDuplicateValue)
					}

					if tag1 != (*Heightmap)(nil).TagType() {
						return 0, nbt.ErrUnexpectedTag
					}

					k, err := c.Heightmaps.WorldSurface.UnmarshalPayload(data[off:])
					if err != nil {
						return 0, err
					}
					off += k
					foundFields1[0] = true

				case "OCEAN_FLOOR":
					if foundFields1[1] {
						return 0, fmt.Errorf("on field OceanFloor (nbt: OCEAN_FLOOR): %w", nbt.ErrDuplicateValue)
					}

					if tag1 != (*Heightmap)(nil).TagType() {
						return 0, nbt.ErrUnexpectedTag
					}

					k, err := c.Heightmaps.OceanFloor.UnmarshalPayload(data[off:])
					if err != nil {
						return 0, err
					}
					off += k
					foundFields1[1] = true

				default:
					k, err := nbt.SkipPayload(tag1, data[off:])
					if err != nil {
						return 0, err
					}
					off += k
				}
			}

			for i := range foundFields1 {
				if !foundFields1[i] {
					return 0, fmt.Errorf("on field %s: %w", [2]string{"WorldSurface (nbt: WORLD_SURFACE)", "OceanFloor (nbt: OCEAN_FLOOR)"}[i], nbt.ErrMissingValue)
				}
			}
			foundFields0[2] = true

		default:
			k, err := nbt.SkipPayload(tag0, data[off:])
			if err != nil {
				return 0, err
			}
			off += k
		}
	}

	for i := range foundFields0 {
		if !foundFields0[i] {
			return 0, fmt.Errorf("on field %s: %w", [3]string{"Status", "Sections (nbt: sections)", "Heightmaps"}[i], nbt.ErrMissingValue)
		}
	}

	return off, nil
}

func (c *Chunk) TagType() byte {
	return nbt.TagCompound
}

func (s *Section) UnmarshalPayload(data []byte) (int, error) {
	off := 0

	foundFields0 := [3]bool{}

	for {
		if off >= len(data) {
			return 0, nbt.ErrUnexpectedEOF
		}

		tag0 := data[off]
		off += 1

		if tag0 == nbt.TagEnd {
			break
		}

		if off+2 > len(data) {
			return 0, nbt.ErrUnexpectedEOF
		}

		strLen := int(binary.BigEndian.Uint16(data[off:]))
		off += 2

		if off+strLen > len(data) {
			return 0, nbt.ErrUnexpectedEOF
		}

		strData := data[off : off+strLen]
		off += strLen

		switch string(strData) {

		case "block_states":
			if foundFields0[0] {
				return 0, fmt.Errorf("on field BlockStates (nbt: block_states): %w", nbt.ErrDuplicateValue)
			}

			if tag0 != nbt.TagCompound {
				return 0, nbt.ErrUnexpectedTag
			}

			foundFields1 := [2]bool{}

			for {
				if off >= len(data) {
					return 0, nbt.ErrUnexpectedEOF
				}

				tag1 := data[off]
				off += 1

				if tag1 == nbt.TagEnd {
					break
				}

				if off+2 > len(data) {
					return 0, nbt.ErrUnexpectedEOF
				}

				strLen := int(binary.BigEndian.Uint16(data[off:]))
				off += 2

				if off+strLen > len(data) {
					return 0, nbt.ErrUnexpectedEOF
				}

				strData := data[off : off+strLen]
				off += strLen

				switch string(strData) {

				case "palette":
					if foundFields1[0] {
						return 0, fmt.Errorf("on field Palette (nbt: palette): %w", nbt.ErrDuplicateValue)
					}

					if tag1 != nbt.TagList {
						return 0, nbt.ErrUnexpectedTag
					}

					if off+5 > len(data) {
						return 0, nbt.ErrUnexpectedEOF
					}

					elemTag2 := data[off]
					off += 1

					listLen2 := binary.BigEndian.Uint32(data[off:])
					off += 4

					if listLen2 > math.MaxInt32 {
						return 0, nbt.ErrInvalidLength
					}

					if elemTag2 != (*Block)(nil).TagType() && !(listLen2 == 0 && elemTag2 == nbt.TagEnd) {
						return 0, nbt.ErrUnexpectedTag
					}

					if s.BlockStates.Palette == nil {
						s.BlockStates.Palette = make([]Block, int(listLen2))
					} else {
						s.BlockStates.Palette = slices.Grow(s.BlockStates.Palette, max(0, int(listLen2)))[:int(listLen2)]
					}
					list2 := s.BlockStates.Palette

					for i2 := range list2 {
						_ = i2

						k, err := list2[i2].UnmarshalPayload(data[off:])
						if err != nil {
							return 0, err
						}
						off += k
					}
					foundFields1[0] = true

				case "data":
					if foundFields1[1] {
						return 0, fmt.Errorf("on field Data (nbt: data): %w", nbt.ErrDuplicateValue)
					}

					if tag1 != (*LongArrayData)(nil).TagType() {
						return 0, nbt.ErrUnexpectedTag
					}

					k, err := s.BlockStates.Data.Value.UnmarshalPayload(data[off:])
					if err != nil {
						return 0, err
					}
					off += k

					s.BlockStates.Data.Ok = true
					foundFields1[1] = true

				default:
					k, err := nbt.SkipPayload(tag1, data[off:])
					if err != nil {
						return 0, err
					}
					off += k
				}
			}

			required1 := [2]bool{true, false}
			for i := range foundFields1 {
				if !foundFields1[i] && required1[i] {
					return 0, fmt.Errorf("on field %s: %w", [2]string{"Palette (nbt: palette)", "Data (nbt: data)"}[i], nbt.ErrMissingValue)
				}
			}
			foundFields0[0] = true

		case "biomes":
			if foundFields0[1] {
				return 0, fmt.Errorf("on field Biomes (nbt: biomes): %w", nbt.ErrDuplicateValue)
			}

			if tag0 != nbt.TagCompound {
				return 0, nbt.ErrUnexpectedTag
			}

			foundFields1 := [2]bool{}

			for {
				if off >= len(data) {
					return 0, nbt.ErrUnexpectedEOF
				}

				tag1 := data[off]
				off += 1

				if tag1 == nbt.TagEnd {
					break
				}

				if off+2 > len(data) {
					return 0, nbt.ErrUnexpectedEOF
				}

				strLen := int(binary.BigEndian.Uint16(data[off:]))
				off += 2

				if off+strLen > len(data) {
					return 0, nbt.ErrUnexpectedEOF
				}

				strData := data[off : off+strLen]
				off += strLen

				switch string(strData) {

				case "palette":
					if foundFields1[0] {
						return 0, fmt.Errorf("on field Palette (nbt: palette): %w", nbt.ErrDuplicateValue)
					}

					if tag1 != nbt.TagList {
						return 0, nbt.ErrUnexpectedTag
					}

					if off+5 > len(data) {
						return 0, nbt.ErrUnexpectedEOF
					}

					elemTag2 := data[off]
					off += 1

					listLen2 := binary.BigEndian.Uint32(data[off:])
					off += 4

					if listLen2 > math.MaxInt32 {
						return 0, nbt.ErrInvalidLength
					}

					if elemTag2 != (*BiomeID)(nil).TagType() && !(listLen2 == 0 && elemTag2 == nbt.TagEnd) {
						return 0, nbt.ErrUnexpectedTag
					}

					if s.Biomes.Palette == nil {
						s.Biomes.Palette = make([]BiomeID, int(listLen2))
					} else {
						s.Biomes.Palette = slices.Grow(s.Biomes.Palette, max(0, int(listLen2)))[:int(listLen2)]
					}
					list2 := s.Biomes.Palette

					for i2 := range list2 {
						_ = i2

						k, err := list2[i2].UnmarshalPayload(data[off:])
						if err != nil {
							return 0, err
						}
						off += k
					}
					foundFields1[0] = true

				case "data":
					if foundFields1[1] {
						return 0, fmt.Errorf("on field Data (nbt: data): %w", nbt.ErrDuplicateValue)
					}

					if tag1 != (*LongArrayData)(nil).TagType() {
						return 0, nbt.ErrUnexpectedTag
					}

					k, err := s.Biomes.Data.Value.UnmarshalPayload(data[off:])
					if err != nil {
						return 0, err
					}
					off += k

					s.Biomes.Data.Ok = true
					foundFields1[1] = true

				default:
					k, err := nbt.SkipPayload(tag1, data[off:])
					if err != nil {
						return 0, err
					}
					off += k
				}
			}

			required1 := [2]bool{true, false}
			for i := range foundFields1 {
				if !foundFields1[i] && required1[i] {
					return 0, fmt.Errorf("on field %s: %w", [2]string{"Palette (nbt: palette)", "Data (nbt: data)"}[i], nbt.ErrMissingValue)
				}
			}
			foundFields0[1] = true

		case "Y":
			if foundFields0[2] {
				return 0, fmt.Errorf("on field Y: %w", nbt.ErrDuplicateValue)
			}

			if tag0 != nbt.TagByte {
				return 0, nbt.ErrUnexpectedTag
			}

			if off+1 > len(data) {
				return 0, nbt.ErrUnexpectedEOF
			}
			nbt.BytePayloadFromBytes(&s.Y, data[off:])
			off += 1

			foundFields0[2] = true

		default:
			k, err := nbt.SkipPayload(tag0, data[off:])
			if err != nil {
				return 0, err
			}
			off += k
		}
	}

	for i := range foundFields0 {
		if !foundFields0[i] {
			return 0, fmt.Errorf("on field %s: %w", [3]string{"BlockStates (nbt: block_states)", "Biomes (nbt: biomes)", "Y"}[i], nbt.ErrMissingValue)
		}
	}

	return off, nil
}

func (s *Section) TagType() byte {
	return nbt.TagCompound
}
