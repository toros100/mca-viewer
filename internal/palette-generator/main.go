package main

import (
	"bytes"
	"cmp"
	"flag"
	"fmt"
	"go/format"
	"go/token"
	"image/color"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/iancoleman/strcase"
	"github.com/pelletier/go-toml/v2"
)

type TomlPalette struct {
	Blocks map[string]hexColor
}

type hexColor color.RGBA

func (h *hexColor) UnmarshalText(text []byte) error {
	if len(text) != 7 || text[0] != '#' {
		return fmt.Errorf("invalid hex color %q (expected format #RRGGBB)", string(text))
	}

	s := string(text[1:])

	wrapErr := func(err error) error {
		return fmt.Errorf("failed to decode hex color %q: %w", string(text), err)
	}

	r, err := parseHexUint8(s[:2])
	if err != nil {
		return wrapErr(err)
	}
	g, err := parseHexUint8(s[2:4])
	if err != nil {
		return wrapErr(err)
	}
	b, err := parseHexUint8(s[4:])
	if err != nil {
		return wrapErr(err)
	}

	*h = hexColor{R: r, G: g, B: b, A: 255}
	return nil
}

func parseHexUint8(hx string) (uint8, error) {
	n, err := strconv.ParseUint(hx, 16, 8)
	return uint8(n), err
}

func main() {
	var in string
	flag.StringVar(&in, "in", "", "input file")
	var out string
	flag.StringVar(&out, "out", "", "output file")
	var pkg string
	flag.StringVar(&pkg, "pkg", "", "package")
	var dry bool
	flag.BoolVar(&dry, "dry", false, "dry run (do not create output file)")
	var stdout bool
	flag.BoolVar(&stdout, "stdout", false, "additionally print generated content to stdout")
	var def string
	flag.StringVar(&def, "default", "", "default color (hex color #RRGGBB)")

	flag.Parse()

	if in == "" {
		flag.Usage()
		return
	}

	if !dry && out == "" {
		flag.Usage()
		return
	}

	if pkg == "" {
		var ok bool
		pkg, ok = os.LookupEnv("GOPACKAGE")
		if !ok {
			fmt.Fprintln(os.Stderr, "package must be specified via pkg flag or GOPACKAGE environment variable")
			return
		}
	}

	defaultColor := hexColor{R: 100, G: 100, B: 100, A: 255}

	if def != "" {
		c := new(hexColor)
		err := c.UnmarshalText([]byte(def))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return
		}
		defaultColor = *c
	}

	data, err := os.ReadFile(in)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}

	p := new(TomlPalette)

	err = toml.Unmarshal(data, p)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}

	pal := newPalette()

	for k, c := range p.Blocks {
		err := pal.add(k, color.RGBA(c))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return
		}
	}

	outBuf := bytes.NewBuffer(nil)

	fmt.Fprintf(outBuf, "package %s\n", pkg)
	fmt.Fprintf(outBuf, "import %q\n", "image/color")
	fmt.Fprintf(outBuf, "const (\n")

	// TODO: sorting to make it produce the same output for same input (map iterator order is not guaranteed)
	// this is not optimal either, i would prefer if it was the same order as in the .toml
	blocks := slices.Collect(maps.Values(pal.p))
	slices.SortFunc(blocks, func(b, c block) int {
		return cmp.Compare(b.identifier, c.identifier)
	})

	for i, b := range blocks {
		fmt.Fprintf(outBuf, "%s = %d\n", b.identifier, i)
	}
	inv := "Invalid"
	if !pal.available(inv) {
		fmt.Fprintln(os.Stderr, "no")
		return
	}
	fmt.Fprintf(outBuf, "%s = %d\n", inv, len(blocks))
	fmt.Fprintf(outBuf, ")\n")

	fmt.Fprintf(outBuf, `func StringToBlockID(s string) uint16 {
		switch s {
	`)

	for _, b := range blocks {
		fmt.Fprintf(outBuf, `case %q:
		return %s
		`, b.raw, b.identifier)
	}

	fmt.Fprintf(outBuf, `
		default:
			return %s
		}
	}

	`, inv)

	fmt.Fprintf(outBuf, "var Palette = [%d]color.RGBA{\n", len(blocks)+1)

	for _, b := range blocks {
		// i know about the %#v verb, but i prefer this format
		fmt.Fprintf(outBuf, "{R: %#02x, G: %#02x, B: %#02x, A: %#02x}, // %s\n", b.col.R, b.col.G, b.col.B, b.col.A, b.raw)
	}
	fmt.Fprintf(outBuf, "{R: %#02x, G: %#02x, B: %#02x, A: %#02x}, // %s\n", defaultColor.R, defaultColor.G, defaultColor.B, defaultColor.A, "default color")

	fmt.Fprintf(outBuf, "}\n")

	fmtd, err := format.Source(outBuf.Bytes())
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to format generated code: %v\n", err)
		return
	}

	if stdout {
		fmt.Println(string(fmtd))
	}

	if !dry {
		outFile, err := os.Create(out)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return
		}
		defer outFile.Close()

		_, err = outFile.Write(fmtd)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to write output file: %v\n", err)
		}
	}
}

type Palette struct {
	replacer *strings.Replacer
	p        map[string]block
}

type block struct {
	raw        string
	identifier string
	col        color.RGBA
}

func newPalette() *Palette {
	return &Palette{
		replacer: strings.NewReplacer(":", "_"),
		p:        make(map[string]block),
	}
}

func (p *Palette) add(name string, col color.RGBA) error {
	// minecraft:grass_block -> minecraft_grass_block -> MinecraftGrassBlock
	id := strcase.ToCamel(p.replacer.Replace(name))

	if !token.IsIdentifier(id) {
		return fmt.Errorf("failed to transform %q into a valid identifier", name)
	}

	_, collision := p.p[id]

	if collision {
		return fmt.Errorf("duplicate identifier %q (originally %q)", id, name)
	}

	p.p[id] = block{
		identifier: id,
		raw:        name,
		col:        col,
	}
	return nil
}

func (p *Palette) available(identifier string) bool {
	_, collision := p.p[identifier]
	return !collision
}
