// Package mosaic draws a playlist's cover, the covers of its first albums as a
// 2x2 grid, and scales a cover down to the size a client asks for. It has no
// host dependency, so it runs natively under Ginkgo.
package mosaic

import (
	"bytes"
	"image"
	"image/draw"
	_ "image/gif" // a cached cover can be any type a source hands back
	"image/jpeg"
	_ "image/png"
	"math"
	"strconv"
)

const (
	// Tile is the side of one cell in pixels.
	Tile = 300
	// MaxCovers is how many covers the grid takes.
	MaxCovers   = 4
	jpegQuality = 85
)

// layouts places n covers on the four cells: two go on the diagonals, three
// repeat the first, so no layout leaves a cell empty.
var layouts = map[int][4]int{
	2: {0, 1, 1, 0},
	3: {0, 1, 2, 0},
	4: {0, 1, 2, 3},
}

// Square decodes a cover, crops it to its centre square and scales it to one
// tile. It reports false for data that is not an image the standard library
// decodes (WebP, for one).
func Square(data []byte) (image.Image, bool) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, false
	}
	b := img.Bounds()
	side := min(b.Dx(), b.Dy())
	if side == 0 {
		return nil, false
	}
	at := b.Min.Add(image.Pt((b.Dx()-side)/2, (b.Dy()-side)/2))
	square := image.Rectangle{Min: at, Max: at.Add(image.Pt(side, side))}
	return downscale(img, square, Tile, Tile), true
}

// Larger reports whether data is an image with a side above maxSide. It reads
// the header only.
func Larger(data []byte, maxSide int) bool {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	return err == nil && cfg.Width > 0 && cfg.Height > 0 &&
		max(cfg.Width, cfg.Height) > maxSide
}

// FitArgs is the ffmpeg command line, minus the binary, that does what Fit
// does to the file at path and writes the JPEG to stdout. The host's ffmpeg
// decodes outside the guest's memory, which a large cover does not fit in.
func FitArgs(path string, maxSide int) []string {
	side := strconv.Itoa(maxSide)
	return []string{
		"-nostdin",
		"-v",
		"error",
		// One image gains nothing from a thread per core, and up to eight of
		// these run at once.
		"-threads",
		"1",
		"-i",
		path,
		"-vf",
		"scale=" + side + ":" + side + ":force_original_aspect_ratio=decrease",
		"-frames:v",
		"1",
		"-c:v",
		"mjpeg",
		"-q:v",
		"3",
		"-f",
		"image2pipe",
		"-",
	}
}

// Fit scales a cover so its larger side is maxSide, keeping its proportions,
// as a JPEG. It reports false, and no data, for a cover already that small or
// smaller (never enlarged), and for data that is not an image it decodes:
// both are served as they are.
func Fit(data []byte, maxSide int) ([]byte, bool, error) {
	if maxSide <= 0 {
		return nil, false, nil
	}
	if !Larger(data, maxSide) {
		return nil, false, nil
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, false, nil //nolint:nilerr // undecodable is served as it is
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	dw, dh := maxSide, max(h*maxSide/w, 1)
	if h > w {
		dw, dh = max(w*maxSide/h, 1), maxSide
	}
	var out bytes.Buffer
	if err := jpeg.Encode(
		&out,
		downscale(img, b, dw, dh),
		&jpeg.Options{Quality: jpegQuality},
	); err != nil {
		return nil, false, err
	}
	return out.Bytes(), true, nil
}

// Grid draws covers (squares from Square) as a JPEG. It reports false when
// there are fewer than two, or more than MaxCovers: one cover is served as it
// is, not redrawn.
func Grid(covers []image.Image) ([]byte, bool, error) {
	layout, ok := layouts[len(covers)]
	if !ok {
		return nil, false, nil
	}
	grid := image.NewRGBA(image.Rect(0, 0, 2*Tile, 2*Tile))
	for cell, c := range layout {
		at := image.Pt(cell%2*Tile, cell/2*Tile)
		draw.Draw(
			grid,
			image.Rectangle{Min: at, Max: at.Add(image.Pt(Tile, Tile))},
			covers[c],
			image.Point{},
			draw.Src,
		)
	}
	var out bytes.Buffer
	if err := jpeg.Encode(
		&out,
		grid,
		&jpeg.Options{Quality: jpegQuality},
	); err != nil {
		return nil, false, err
	}
	return out.Bytes(), true, nil
}

// downscale averages each destination pixel over the pixels of the region
// from of src it covers: a box filter, which for a reduction is as good as a
// player shows a cover at. A region smaller than the destination is stretched
// by repetition.
//
// The source is converted to RGBA one band of rows at a time: a full-size
// copy of a large cover (4 bytes a pixel) does not fit beside the decoded
// image in the memory a guest instance has.
func downscale(src image.Image, from image.Rectangle, w, h int) *image.RGBA {
	sw, sh := from.Dx(), from.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	band := image.NewRGBA(image.Rect(0, 0, sw, sh/h+1))
	for dy := range h {
		y0, y1 := dy*sh/h, max((dy+1)*sh/h, dy*sh/h+1)
		draw.Draw(
			band, image.Rect(0, 0, sw, y1-y0),
			src, from.Min.Add(image.Pt(0, y0)), draw.Src,
		)
		for dx := range w {
			x0, x1 := dx*sw/w, max((dx+1)*sw/w, dx*sw/w+1)
			var sum [4]uint64
			var n uint64
			for y := range y1 - y0 {
				row := band.Pix[y*band.Stride:]
				for x := x0; x < x1; x++ {
					for k := range 4 {
						sum[k] += uint64(row[x*4+k])
					}
					n++
				}
			}
			o := dst.Pix[dy*dst.Stride+dx*4:]
			for k := range 4 {
				o[k] = byte(min(sum[k]/n, math.MaxUint8))
			}
		}
	}
	return dst
}
