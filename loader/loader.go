// Package loader provides a type for loading chunk data from Minecraft Java Edition region (.mca) files.
package loader

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/toros100/mca-viewer/libdeflate"
)

// TODO: maybe a build tag to use stdlib decompression would be nice? but then again, gotta go fast

type Loader struct {
	fileBuf []byte
	dec     *libdeflate.Decompressor
	data    []byte
	decBuf  []byte
}

func New() (*Loader, error) {
	dec, err := libdeflate.NewDecompressor()
	if err != nil {
		return nil, err
	}

	l := &Loader{
		decBuf: make([]byte, 4e5),
		dec:    dec,
	}

	return l, nil
}

func (l *Loader) LoadFile(mcaFile string) error {
	if l.fileBuf == nil {
		l.fileBuf = make([]byte, 1.6e7)
		// largest mca file i have seen with my own eyes was 15.3MB
		// im sure they can get larger, but this will almost always be enough and avoid repeated allocation?
	}
	l.data = nil

	f, err := os.Open(mcaFile)
	if err != nil {
		return err
	}

	s, err := f.Stat()
	if err != nil {
		return err
	}

	n := int(s.Size())

	if n > cap(l.fileBuf) {
		l.fileBuf = make([]byte, n)
	}

	l.fileBuf = l.fileBuf[:n]

	_, err = io.ReadFull(f, l.fileBuf)
	if err != nil {
		return err
	}
	return l.Load(l.fileBuf)
}

// Load takes "ownership" of the slice, do not mutate it after calling this.
func (l *Loader) Load(data []byte) error {
	if len(data) < 8192 {
		l.data = nil
		return fmt.Errorf("invalid data length (minimum size 8192 bytes for the header)")
	}

	l.data = data

	return nil
}

// GetChunkData retrieves decompresses the i-th chunks data, where 0 <= i < 1024.
// GetChunkData may only be called after Load or LoadFile was called with nil error.
// The returned byte slice is a view into an internal buffer and may only be used
// until the next call of GetChunkData, Load or LoadFile.
func (l *Loader) GetChunkData(i int) ([]byte, error) {
	if i < 0 || i >= 1024 {
		panic("chunk index out of bounds [1024]")
	}

	if l.data == nil {
		panic("no data loaded")
	}

	d := binary.BigEndian.Uint32(l.data[i*4 : i*4+4])

	offset := int(d >> 8)
	length := int(d & 0x000000ff)

	if offset < 2 || length == 0 {
		return nil, fmt.Errorf("chunk not found")
	}

	if (offset+length)*4096 > len(l.data) {
		return nil, fmt.Errorf("invalid chunk offset/length (out of bounds)")
	}

	chunkPortion := l.data[offset*4096 : (offset+length)*4096]
	size := int32(binary.BigEndian.Uint32(chunkPortion[0:4]))
	compressionType := int(chunkPortion[4])

	if compressionType != 2 {
		return nil, fmt.Errorf("unexpected compression type")
	}

	if size < 0 {
		return nil, fmt.Errorf("invalid byte size (negative)")
	}

	chunk := chunkPortion[5 : 5+size]

	l.decBuf = l.decBuf[:cap(l.decBuf)]
	for {
		_, out, err := l.dec.Decompress(l.decBuf, chunk, libdeflate.Zlib)
		if err == nil {
			return l.decBuf[:out], nil
		}
		if errors.Is(err, libdeflate.ErrInsufficientSpace) {
			l.decBuf = make([]byte, 2*len(l.decBuf))
		} else {
			return nil, fmt.Errorf("error decompressing data: %w", err)
		}
	}
}

func (l *Loader) chunkTimestamp(i int) uint32 {
	if i < 0 || i >= 1024 {
		panic("chunk index out of bounds")
	}

	return binary.BigEndian.Uint32(l.data[i*4+4096 : i*4+4+4096])
}

func (l *Loader) chunkInfo(i int) (int, int) {
	if i < 0 || i >= 1024 {
		panic("chunk index out of bounds")
	}
	d := binary.BigEndian.Uint32(l.data[i*4 : i*4+4])

	offset := int(d >> 8)
	length := int(d & 0x000000ff)

	return offset * 4096, length * 4096
}
