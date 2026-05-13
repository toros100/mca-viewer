package render

import (
	"cmp"
	"context"
	"errors"
	"image"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/toros100/mca-viewer/chunk"
	"github.com/toros100/mca-viewer/loader"
	"github.com/toros100/mca-viewer/util"

	"github.com/hajimehoshi/ebiten/v2"
)

var ErrRendererBusy = errors.New("renderer is busy")

type View struct {
	Visible image.Rectangle
	Keep    image.Rectangle
}

type Options struct {
	SliceHeight uint16
	SliceMode   bool
	DepthDarken bool
}

func (o Options) Default() Options {
	return Options{
		SliceHeight: 127,
		SliceMode:   false,
		DepthDarken: true,
	}
}

type viewWithOptions struct {
	View
	Options
	overflow bool
}

func (v View) Equal(w View) bool {
	return v.Visible.Eq(w.Visible) && v.Keep.Eq(w.Keep)
}

type Region struct {
	FilePath string
	X        int
	Z        int
}

type worker struct {
	loader *loader.Loader
	img    *image.RGBA
	chunk  chunk.Chunk
	hc     heightCache
}

func newWorker(tileSize int) *worker {
	l, err := loader.New()
	if err != nil {
		panic(err)
	}
	return &worker{
		loader: l,
		img:    image.NewRGBA(image.Rect(0, 0, tileSize, tileSize)),
	}
}

func (r *TileRenderer) PoolImg(img *ebiten.Image) {
	if img == nil {
		panic("img nil")
	}
	r.imgPool.Put(img)
}

func (r *TileRenderer) getPooledImg() *ebiten.Image {
	a := r.imgPool.Get()
	if a == nil {
		return ebiten.NewImage(r.tileSize, r.tileSize)
	}

	i := a.(*ebiten.Image)
	if i.Bounds().Dx() != r.tileSize || i.Bounds().Dy() != r.tileSize {
		panic("oof")
	}
	return i
}

type RenderResult struct {
	Error       error
	Img         *ebiten.Image
	RegionX     int
	RegionZ     int
	SliceHeight int
}

type RenderTask struct {
	Region
	Options
}

type TileRenderer struct {
	ctx          context.Context
	cancel       context.CancelFunc
	viewUpdateCh chan viewWithOptions
	resChan      chan RenderResult
	taskCh       chan RenderTask
	imgPool      *sync.Pool
	tiles        map[image.Point]struct{}
	workers      []*worker
	tileSize     int
	busy         atomic.Bool
}

func NewRenderSim(ctx context.Context, numWorkers int, tileSize int) *TileRenderer {
	if numWorkers < 1 {
		panic("numWorkers must be greater than zero")
	}

	workers := make([]*worker, numWorkers)
	for i := range numWorkers {
		workers[i] = newWorker(tileSize)
	}

	r := &TileRenderer{
		resChan:      make(chan RenderResult),
		ctx:          context.WithoutCancel(ctx),
		viewUpdateCh: make(chan viewWithOptions, 100),
		workers:      workers,
		taskCh:       make(chan RenderTask, numWorkers),
		tileSize:     tileSize,
		tiles:        make(map[image.Point]struct{}),
		imgPool: &sync.Pool{
			New: func() any {
				return nil
			},
		},
	}

	return r
}

func (r *TileRenderer) UpdateView(v View, o Options) {
	// thus whole view update setup is a bit unhinged but i really did not want to
	// do anything blocking in the main loop

	// the view update ch should normally never fill up, but if it does, we set an overflow flag,
	// which causes the renderer to reset its state (r.tiles)

	// the purpose of r.tiles is to cache which tiles we already rendered to skip unnecessary rerenders
	// (we store a position whenever we processed a region file, and remove that position when it is
	// outside of v.Keep, which tells us that the display side of things removed that tile from its map)

	// if the view update ch was full, then the tiles maps between the renderer
	// and the main loop could be desynced, so we clear it to recover

	// (could have just used a lock-free hashmap shared between display and renderer)

	vwo := viewWithOptions{View: v, Options: o}
	select {
	case r.viewUpdateCh <- vwo:
	default:
		vwo.overflow = true

	drain:
		for {
			select {
			case <-r.viewUpdateCh:
			default:
				break drain
			}
		}

		select {
		case r.viewUpdateCh <- vwo:
		default:
			goto drain
		}
	}
}

func (r *TileRenderer) Results() <-chan RenderResult {
	return r.resChan
}

func (r *TileRenderer) Ready() bool {
	return !r.busy.Load()
}

func (r *TileRenderer) Reset() {
	c := r.cancel
	if c != nil {
		c()
		r.cancel = nil

	}
}

func (r *TileRenderer) Start(regions []Region) error {
	if !r.busy.CompareAndSwap(false, true) {
		return ErrRendererBusy
	}

	ctx, cancel := context.WithCancel(r.ctx)
	r.cancel = cancel
	// taskCh := make(chan RenderTask, len(r.workers))
	wg := &sync.WaitGroup{}
	wg.Go(func() {
		var prevV viewWithOptions
		var v viewWithOptions
	wait:
		select {
		case <-ctx.Done():
			return
		case v = <-r.viewUpdateCh:
		}

	update:
		if v.overflow || v.Options != prevV.Options {
			clear(r.tiles)
		} else {
			for p := range r.tiles {
				if !RectContainsPt(v.Keep, p) {
					delete(r.tiles, p)
				}
			}
		}
		prevV = v

		select {
		case <-ctx.Done():
			return
		case v = <-r.viewUpdateCh:
			goto update
		default:
			filtered := filterRegions(regions, v.View)
			for _, rg := range filtered {

				p := image.Pt(rg.X, rg.Z)
				if _, ok := r.tiles[p]; ok {
					continue
				}

				select {
				case <-ctx.Done():
					return
				case r.taskCh <- RenderTask{rg, v.Options}:
					r.tiles[p] = struct{}{}
				}

				select {
				case <-ctx.Done():
					return
				case v = <-r.viewUpdateCh:
					goto update
				default:
				}

			}
			goto wait
		}
	})

	for _, w := range r.workers {
		wg.Go(func() {
			var err error
			for {
				select {
				case <-ctx.Done():
					return
				case p, ok := <-r.taskCh:
					if !ok {
						return
					}

					res := RenderResult{
						RegionX: p.X,
						RegionZ: p.Z,
					}

					err = w.loader.LoadFile(p.FilePath)
					if err != nil {
						res.Error = err
						goto send
					}

					clear(w.img.Pix)
					if p.SliceMode {
						err = DrawRegionSlice(w.loader, w.img, &w.chunk, &w.hc, uint16(p.SliceHeight), p.DepthDarken)
					} else {
						err = DrawRegion(w.loader, w.img, &w.chunk, &w.hc, p.DepthDarken)
					}

					if err != nil {
						res.Error = err
						goto send
					}

					res.Img = r.getPooledImg()
					res.Img.WritePixels(w.img.Pix)

				send:
					select {
					case <-ctx.Done():
						return
					case r.resChan <- res:
					}
				}
			}
		})
	}

	go func() {
		wg.Wait()
		clear(r.tiles)
		for {
			select {
			case res := <-r.resChan:
				if res.Img != nil {
					r.PoolImg(res.Img)
				}
			case <-r.taskCh:
			case <-r.ctx.Done():
				return
			default:
				r.busy.Store(false)
				return
			}
		}
	}()

	return nil
}

func filterRegions(rs []Region, v View) []Region {
	// it would theoretically be faster to first filter the regions inside the visible rectangle
	// in O(n) (where n is the number of regions implied by the rectangle) and then sort the
	// remaining k << n regions in O(k log k)
	// but doing that without allocating is annoying too, and allocating would surely be worse overall
	// (i guess you could cleverly swap stuff around to get the relevant regions into a contiguous portion
	// of the slice and then sort that subslice?)

	// i don't think it matters at all, this is not a relevant portion of the total workload

	centerX := util.FloorDiv(v.Visible.Max.X+v.Visible.Min.X, 2)
	centerY := util.FloorDiv(v.Visible.Max.Y+v.Visible.Min.Y, 2)

	slices.SortFunc(rs, func(a, b Region) int {
		return cmp.Compare(boxDist(a, centerX, centerY), boxDist(b, centerX, centerY))
	})

	for i, r := range rs {
		if !RectContainsPt(v.Visible, image.Pt(r.X, r.Z)) {
			return rs[:i]
		}
	}
	return rs
}

func boxDist(a Region, targetX, targetY int) int {
	return max(absDiff(a.X, targetX), absDiff(a.Z, targetY))
}

func absDiff(a, b int) int {
	if a < b {
		return b - a
	}
	return a - b
}

func RectContainsPt(r image.Rectangle, p image.Point) bool {
	// assumes "r == r.Canon()"
	// i can not use Point.In(...) here, because i am kind of abusing image.Rect
	// i am treating it as a grid of integer pairs
	// for my purposes, image.Rect(0, 0, 0, 0) is not empty, it just contains the tile position (0,0)
	// this is not that nice, i should make my own type
	return r.Min.X <= p.X && p.X <= r.Max.X && r.Min.Y <= p.Y && p.Y <= r.Max.Y
}
