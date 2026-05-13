package main

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"log"
	"log/slog"
	"math"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"syscall"

	"github.com/toros100/mca-viewer/monocraft"
	"github.com/toros100/mca-viewer/render"
	"github.com/toros100/mca-viewer/util"

	"github.com/toros100/mca-viewer/dirutil"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/ncruces/zenity"
)

// do not change, this is determined by the mca format (1 region = 32x32 chunks = 512x512 blocks)
const tileSize = 512

var (
	numRenderWorkers = runtime.NumCPU()
	regionBox        = getBoxImg(color.NRGBA{R: 255, G: 255, B: 255, A: 105}, 1)
	centerBox        = getBoxImg(color.NRGBA{200, 0, 200, 155}, 2)

	face = func() *text.GoTextFace {
		source, err := text.NewGoTextFaceSource(bytes.NewReader(monocraft.TTF))
		if err != nil {
			panic(err)
		}
		return &text.GoTextFace{
			Source: source,
			Size:   18,
		}
	}()

	reticle = func() *ebiten.Image {
		img := image.NewRGBA(image.Rect(0, 0, 20, 20))

		col := color.RGBA{
			R: 255,
			A: 255,
		}
		for i := 0; i < 20; i++ {
			img.Set(9, i, col)
			img.Set(10, i, col)
			img.Set(i, 9, col)
			img.Set(i, 10, col)
		}
		return ebiten.NewImageFromImage(img)
	}()
)

// GIGASTRUCT
type Game struct {
	ctx            context.Context
	renderer       *render.TileRenderer
	cancel         context.CancelFunc
	initOnce       func()
	tiles          map[image.Point]*ebiten.Image
	homeDir        string
	pendingRegions []render.Region
	view           render.View
	windowSize     image.Point
	worldCenter    image.Point
	offset         image.Point
	mouseRel       image.Point
	mouseChunk     image.Point
	worldMousePos  image.Point
	dragStart      image.Point
	mouseRegion    image.Point
	scale          float64
	scaleLevel     int
	dragDeltaErrX  float64
	dragDeltaErrY  float64
	prevRenderOpt  render.Options
	renderOpt      render.Options
	dragging       bool
	showInfoBox    bool
	showGrid       bool
	viewDirty      bool
}

func (g *Game) UpdateCenterTile() {
	screenW, screenH := ebiten.WindowSize()
	centerX := float64(screenW) / 2
	centerY := float64(screenH) / 2

	worldCenterX := (centerX - float64(g.offset.X)) / g.scale
	worldCenterY := (centerY - float64(g.offset.Y)) / g.scale

	newC := image.Pt(util.FloorDiv(int(math.Round(worldCenterX)), tileSize), util.FloorDiv(int(math.Round(worldCenterY)), tileSize))

	g.worldCenter = newC
}

func (g *Game) UpdateScale(level int) {
	f, l := getScale(level)
	if l == g.scaleLevel {
		return
	}
	g.scaleLevel = l
	g.scale = f
}

func (g *Game) UpdateView(force bool) {
	// g.view.Visible is the rectangle of tiles positions that will be rendered,
	// tiles outside of g.view.Keep will be culled (too far away).
	// logically, g.view.Visible should be included in g.view.Keep

	c := g.worldCenter

	w, h := ebiten.WindowSize()
	xRange := int(math.Ceil((float64(w) / 1.5) / (float64(tileSize) * g.scale)))
	yRange := int(math.Ceil((float64(h) / 1.5) / (float64(tileSize) * g.scale)))

	visible := image.Rect(c.X-xRange, c.Y-yRange, c.X+xRange, c.Y+yRange)

	// could make the keep area larger, doesnt use that much memory even with a lot of tiles
	keep := image.Rect(c.X-2*xRange, c.Y-2*yRange, c.X+2*xRange, c.Y+2*yRange)

	v := render.View{Visible: visible, Keep: keep}

	if v.Equal(g.view) && g.renderOpt == g.prevRenderOpt && !force {
		return
	}

	g.view = v
	g.prevRenderOpt = g.renderOpt
	g.renderer.UpdateView(v, g.renderOpt)
	g.viewDirty = true
}

func (g *Game) processDir(path string) error {
	g.ClearTiles()

	files, err := filepath.Glob(filepath.Join(path, "*.mca"))
	if err != nil {
		return fmt.Errorf("failed to read regions directory: %w", err)
	}
	var x, z int
	rs := make([]render.Region, 0)
	for _, f := range files {
		_, err := fmt.Sscanf(filepath.Base(f), "r.%d.%d.mca", &x, &z)
		if err != nil {
			slog.Debug("invalid .mca file name", "name", filepath.Base(f))
			continue
		}

		rs = append(rs, render.Region{
			X:        x,
			Z:        z,
			FilePath: f,
		})

	}
	if len(rs) == 0 {
		return errors.New("no regions found")
	}
	g.pendingRegions = rs
	return nil
}

func (g *Game) zenityErrorHelper(msg string) {
	go func() {
		zErr := zenity.Error(msg, zenity.Title("Something went wrong"), zenity.Context(g.ctx))
		if zErr != nil {
			slog.Debug("error displaying zenity error", "err", zErr)
		}
	}()
}

func (g *Game) Update() error {
	if err := g.ctx.Err(); err != nil {
		return err
	}

	if g.initOnce != nil {
		g.initOnce()
		g.initOnce = nil
	}

	if g.pendingRegions != nil {
		if g.renderer.Ready() {
			err := g.renderer.Start(g.pendingRegions)
			g.UpdateView(true)
			if err != nil {
				slog.Error("renderer.Start unexpected err", "err", err)
			} else {
				g.pendingRegions = nil
			}
		} else {
			g.renderer.Reset()
		}
	}

	if ws := image.Pt(ebiten.WindowSize()); ws != g.windowSize {
		g.windowSize = ws
		g.UpdateCenterTile()
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyF4) {
		dirutil.PickDir(g.homeDir, g.ctx)
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.cancel()
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyF5) {
		g.showInfoBox = !g.showInfoBox
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyF6) {
		g.showGrid = !g.showGrid
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyF1) {
		g.renderOpt.SliceMode = !g.renderOpt.SliceMode
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyF2) {
		g.renderOpt.DepthDarken = !g.renderOpt.DepthDarken
	}

	if dirutil.JustPickedDir() {
		dir, err := dirutil.Dir()
		if err != nil {
			g.zenityErrorHelper(err.Error())
		} else {
			err = g.processDir(dir)
			if err != nil {
				g.zenityErrorHelper(err.Error())
			}
		}
	}

	if dirutil.IsPickingDir() {
		return nil
	}

	_, dy := ebiten.Wheel()
	if dy != 0 {

		if !ebiten.IsKeyPressed(ebiten.KeyControl) {

			screenW, screenH := ebiten.WindowSize()
			centerX := float64(screenW) / 2
			centerY := float64(screenH) / 2

			worldCenterX := (centerX - float64(g.offset.X)) / g.scale
			worldCenterY := (centerY - float64(g.offset.Y)) / g.scale

			d := cmp.Compare(dy, 0)
			g.UpdateScale(g.scaleLevel + d) // +1 or -1 depending on sign of dy

			// updating offset s.t. the center of the screen is fixed when scrolling
			g.offset.X = int(math.Round(centerX - worldCenterX*g.scale))
			g.offset.Y = int(math.Round(centerY - worldCenterY*g.scale))
			g.UpdateCenterTile()

		}

		if g.renderOpt.SliceMode && ebiten.IsKeyPressed(ebiten.KeyControl) {
			if dy < 0 && g.renderOpt.SliceHeight > 0 {
				g.renderOpt.SliceHeight -= 1
			} else if dy > 0 && g.renderOpt.SliceHeight < 250 {
				// TODO: proper handling of max height (depending on dimension)
				g.renderOpt.SliceHeight += 1
			}
		}

	}

	mouseX, mouseY := ebiten.CursorPosition()
	worldMouseX := int(math.Floor((float64(mouseX) - float64(g.offset.X)) / g.scale))
	worldMouseY := int(math.Floor((float64(mouseY) - float64(g.offset.Y)) / g.scale))
	if p := image.Pt(worldMouseX, worldMouseY); p != g.worldMousePos {
		g.worldMousePos = p
	}
	regionMouseX := util.FloorDiv(int(worldMouseX), tileSize)
	regionMouseY := util.FloorDiv(int(worldMouseY), tileSize)
	if p := image.Pt(regionMouseX, regionMouseY); p != g.mouseRegion {
		g.mouseRegion = p
	}
	relativeMouseX := util.FloorMod(worldMouseX, tileSize)
	relativeMouseY := util.FloorMod(worldMouseY, tileSize)

	if p := image.Pt(relativeMouseX/16, relativeMouseY/16); p != g.mouseChunk {
		g.mouseChunk = p
	}
	if p := image.Pt(relativeMouseX%16, relativeMouseY%16); p != g.mouseRel {
		g.mouseRel = p
	}

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		g.dragging = true
		g.dragStart = image.Pt(ebiten.CursorPosition())
	}

	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) && g.dragging {
		current := image.Pt(ebiten.CursorPosition())
		delta := current.Sub(g.dragStart)

		// only setting integer values for the offset so the pixels stay nice and crispy
		// accumulating the remaining float64 error to prevent weird flickering
		var xWhole, yWhole int
		xWhole, g.dragDeltaErrX = util.IntModf(float64(delta.X) + g.dragDeltaErrX)
		yWhole, g.dragDeltaErrY = util.IntModf(float64(delta.Y) + g.dragDeltaErrY)

		g.offset = g.offset.Add(image.Pt(xWhole, yWhole))
		g.dragStart = current
		g.UpdateCenterTile()
	}

	if inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
		g.dragging = false
	}

	g.UpdateView(false)
	g.ProcessRenderResults()

	return nil
}

func (g *Game) ClearTiles() {
	for p, i := range g.tiles {
		delete(g.tiles, p)
		g.renderer.PoolImg(i)
	}
	g.viewDirty = false
}

func (g *Game) ProcessRenderResults() {
	if g.viewDirty {
		for p, i := range g.tiles {
			if !render.RectContainsPt(g.view.Keep, p) {
				delete(g.tiles, p)
				g.renderer.PoolImg(i)
			}
		}
		g.viewDirty = false
	}

	for {
		select {
		case <-g.ctx.Done():
			return
		case res, ok := <-g.renderer.Results():

			if !ok {
				// results ch closed
				return
			}

			p := image.Pt(res.RegionX, res.RegionZ)

			if res.Error != nil {
				continue
			}

			if res.Img == nil {
				slog.Error("unexpected nil image in render result")
				continue
			}

			g.setTile(p, res.Img)

		default:
			return
		}
	}
}

func (g *Game) setTile(p image.Point, t *ebiten.Image) {
	prev, ok := g.tiles[p]
	if ok {
		g.renderer.PoolImg(prev)
	}
	g.tiles[p] = t
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{30, 30, 30, 255})

	centerTilePos := g.worldCenter

	for pos, tile := range g.tiles {

		if pos == centerTilePos {
			continue
		}
		g.drawTile(screen, tile, pos, false)

	}
	wc, ok := g.tiles[centerTilePos]
	if ok {
		g.drawTile(screen, wc, centerTilePos, true)
	}

	if g.showGrid {
		screenW, screenH := ebiten.WindowSize()
		centerX := float64(screenW) / 2
		centerY := float64(screenH) / 2
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(centerX-10, centerY-10)
		screen.DrawImage(reticle, op)
	}

	if g.showInfoBox {
		// screen.DrawImage(g.img, op)
		screen.DrawImage(infoBoxBg, nil)
		opt2 := &text.DrawOptions{}
		opt2.ColorScale.ScaleWithColor(color.White)
		opt2.GeoM.Translate(10, 10)
		// text.Draw(screen, fmt.Sprintf("center: (%d, %d)", g.worldCenter.X, g.worldCenter.Y), g.face, opt2)
		// opt2.GeoM.Translate(0, 25)
		text.Draw(screen, fmt.Sprintf("scale: %g", g.scale), face, opt2)
		opt2.GeoM.Translate(0, 35)
		text.Draw(screen, fmt.Sprintf("world XZ: %d / %d", g.worldMousePos.X, g.worldMousePos.Y), face, opt2)
		opt2.GeoM.Translate(0, 30)
		text.Draw(screen, fmt.Sprintf("chunk %d %d in %d.%d.mca", g.mouseChunk.X, g.mouseChunk.Y, g.mouseRegion.X, g.mouseRegion.Y), face, opt2)
		opt2.GeoM.Translate(0, 30)
		if g.renderOpt.SliceMode {
			// NOTE: this Y level is not the in-game Y level
			// e.g. in the overworld its inGameY + 64
			// (lowest Y here is 0, in-game -64)
			// but in the nether, 0 actually is the lowest level
			// i do not have a straightforward way of detecting which dimension is being rendered rn
			text.Draw(screen, fmt.Sprintf("slice height: %d", g.renderOpt.SliceHeight), face, opt2)
		}
	}
}

var infoBoxBg = func() *ebiten.Image {
	width := 330
	height := 140
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	col := color.NRGBA{30, 30, 30, 180}
	for i := 0; i < width; i++ {
		for j := 0; j < height; j++ {
			img.SetNRGBA(i, j, col)
		}
	}
	return ebiten.NewImageFromImage(img)
}()

func (g *Game) drawTile(screen, tile *ebiten.Image, pos image.Point, isCenter bool) {
	camera := ebiten.GeoM{}
	camera.Scale(g.scale, g.scale)
	camera.Translate(float64(g.offset.X), float64(g.offset.Y))

	op1 := &ebiten.DrawImageOptions{}
	op1.GeoM.Translate(float64(pos.X)*float64(tileSize), float64(pos.Y)*float64(tileSize))
	op1.GeoM.Concat(camera)
	screen.DrawImage(tile, op1)

	if g.showGrid {
		opt := &text.DrawOptions{}
		opt.ColorScale.ScaleWithColor(color.White)
		opt.GeoM.Translate(float64(pos.X*tileSize)+236, float64(pos.Y*tileSize)+236)
		opt.GeoM.Concat(camera)
		if g.showGrid {
			box := regionBox
			if isCenter {
				box = centerBox
			}
			text.Draw(screen, fmt.Sprintf("(%d, %d)", pos.X, pos.Y), face, opt)
			opt.Blend = ebiten.BlendSourceOver
			screen.DrawImage(box, op1)
		}
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return outsideWidth, outsideHeight
}

func main() {
	// these flags are just for convenience in dev
	var dir string
	flag.StringVar(&dir, "dir", "", "directory of mca files to render")

	var homeDir string
	flag.StringVar(&homeDir, "home", ".", "initial directory for file picker")

	var prof bool
	flag.BoolVar(&prof, "prof", false, "save profiles (to cpu.prof and heap.prof)")

	var help bool
	flag.BoolVar(&help, "help", false, "print usage and exit")

	flag.Parse()

	if help {
		flag.Usage()
		return
	}

	if prof {
		f, err := os.Create("cpu.prof")
		if err != nil {
			log.Fatal(err)
		}

		if err := pprof.StartCPUProfile(f); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return
		}

		defer func() {
			pprof.StopCPUProfile()
			writeProfile("heap", "heap.prof")
			_ = f.Close()
		}()
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	slog.SetDefault(logger)

	ebiten.SetWindowSize(1200, 1200)
	ebiten.SetWindowTitle("Map Viewer")

	ctx, cancel := context.WithCancel(context.Background())
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sig
		cancel()
	}()

	game := &Game{
		ctx:         ctx,
		cancel:      cancel,
		scale:       1.0,
		offset:      image.Pt(0, 0),
		homeDir:     homeDir,
		tiles:       make(map[image.Point]*ebiten.Image),
		renderer:    render.NewRenderSim(ctx, numRenderWorkers, tileSize),
		renderOpt:   render.Options{}.Default(), // mysterious pattern
		showInfoBox: true,
	}

	if dir != "" {
		game.initOnce = func() {
			err := game.processDir(dir)
			if err != nil {
				slog.Error("error processing dir in init", "err", err)
			}
		}
	}

	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	if err := ebiten.RunGame(game); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}

func writeProfile(name string, file string) {
	p := pprof.Lookup(name)
	if p == nil {
		fmt.Fprintf(os.Stderr, "did not find profile %q\n", name)
		return
	}

	f, err := os.Create(file)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}

	err = p.WriteTo(f, 0)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to write profile %s: %v\n", name, err)
	}
}
