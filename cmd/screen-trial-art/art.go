package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
)

// tile is the width of every texture and the height of one surface, in
// pixels. A surface texture repeats every tile pixels in both directions.
const tile = 64

// kind says how a screen lays a texture on its shape.
type kind int

const (
	// surface is one tile×tile tile that repeats: floors, walls, windows,
	// and the railing.
	surface kind = iota
	// furniture is a tile×2·tile image. The upper half is the top of a
	// piece of furniture and the lower half is its side. A screen stretches
	// each half over the whole face.
	furniture
	// door is a tile×2·tile door leaf, from the top of the door down to the
	// floor.
	door
	// sprite is a tile×tile picture on a transparent background: the dog
	// and the lamp of a light item.
	sprite
)

// texture is the drawing of one texture name.
type texture struct {
	kind kind
	// top draws the surface, the door, the sprite, or the top of a piece
	// of furniture at the local pixel (x, y).
	top func(x, y int) color.NRGBA
	// side draws the side of a piece of furniture at the local pixel
	// (x, y). Only furniture textures have it.
	side func(x, y int) color.NRGBA
}

// The colors of the art: warm, light tones, so that the light items and the
// blur have detail to act on.
var (
	oak       = rgb(196, 146, 96)
	beech     = rgb(222, 186, 140)
	walnut    = rgb(120, 78, 50)
	whiteWood = rgb(240, 232, 218)
	cream     = rgb(244, 236, 220)
	plaster   = rgb(232, 222, 204)
	terracota = rgb(200, 132, 96)
	sand      = rgb(226, 210, 182)
	concrete  = rgb(176, 168, 156)
	steel     = rgb(214, 210, 204)
	ink       = rgb(58, 52, 50)
	beige     = rgb(214, 190, 150)
	grey      = rgb(150, 142, 136)
	denim     = rgb(96, 122, 160)
	sky       = rgb(120, 170, 200)
	apricot   = rgb(232, 160, 102)
	glass     = color.NRGBA{R: 186, G: 216, B: 226, A: 150}
	clear     = color.NRGBA{}
)

// textures holds the drawing of each texture name of the scene.
var textures = map[string]texture{
	"floor_wood":     {kind: surface, top: planks(oak, 16, 1)},
	"floor_tile":     {kind: surface, top: tiles(terracota, 32, 2, 2)},
	"floor_vinyl":    {kind: surface, top: tiles(sand, 16, 1, 3)},
	"floor_bath":     {kind: surface, top: tiles(cream, 8, 1, 4)},
	"floor_concrete": {kind: surface, top: speckle(concrete, 5)},
	"wall_outer":     {kind: surface, top: speckle(plaster, 6)},
	"wall_inner":     {kind: surface, top: stripes(cream, 7)},
	"window_glass":   {kind: surface, top: window},
	"glass_railing":  {kind: surface, top: railing},
	"door_entrance":  {kind: door, top: doorLeaf(walnut, false, 8)},
	"door_inner":     {kind: door, top: doorLeaf(beech, false, 9)},
	"door_bath":      {kind: door, top: doorLeaf(whiteWood, true, 10)},
	"wood_light":     {kind: furniture, top: grain(beech, 11), side: panel(grain(beech, 12))},
	"wood_white":     {kind: furniture, top: grain(whiteWood, 13), side: panel(grain(whiteWood, 14))},
	"wood_dark":      {kind: furniture, top: grain(walnut, 15), side: panel(grain(walnut, 16))},
	"kitchen_counter": {kind: furniture, top: counterTop,
		side: panel(grain(whiteWood, 17))},
	"metal_white":   {kind: furniture, top: brushed(steel, 18), side: panel(brushed(steel, 19))},
	"metal_black":   {kind: furniture, top: brushed(ink, 20), side: panel(brushed(ink, 21))},
	"ceramic_white": {kind: furniture, top: basinTop, side: panel(smooth(cream, 22))},
	"plastic_white": {kind: furniture, top: smooth(cream, 23), side: panel(smooth(cream, 24))},
	"plastic_blue":  {kind: furniture, top: smooth(sky, 25), side: panel(smooth(sky, 26))},
	"fabric_beige":  {kind: furniture, top: weave(beige, 27), side: panel(weave(beige, 28))},
	"fabric_grey":   {kind: furniture, top: weave(grey, 29), side: panel(weave(grey, 30))},
	"fabric_blue":   {kind: furniture, top: weave(denim, 31), side: panel(weave(denim, 32))},
	"ceiling_light": {kind: sprite, top: lamp},
	"dog_apricot":   {kind: sprite, top: dog},
}

// draw returns the image of the texture name.
func draw(name string) (*image.NRGBA, error) {
	t, ok := textures[name]
	if !ok {
		return nil, fmt.Errorf("draw the texture %q: no drawing has this name", name)
	}
	h := tile
	if t.kind == furniture || t.kind == door {
		h = 2 * tile
	}
	img := image.NewNRGBA(image.Rect(0, 0, tile, h))
	for y := range h {
		for x := range tile {
			if t.kind == furniture && y >= tile {
				img.SetNRGBA(x, y, t.side(x, y-tile))
				continue
			}
			img.SetNRGBA(x, y, t.top(x, y))
		}
	}
	return img, nil
}

// rgb returns the opaque color (r, g, b).
func rgb(r, g, b uint8) color.NRGBA {
	return color.NRGBA{R: r, G: g, B: b, A: 255}
}

// shade multiplies the color c by f and keeps its alpha.
func shade(c color.NRGBA, f float64) color.NRGBA {
	ch := func(v uint8) uint8 {
		return uint8(math.Round(math.Min(255, float64(v)*f)))
	}
	return color.NRGBA{R: ch(c.R), G: ch(c.G), B: ch(c.B), A: c.A}
}

// noise returns a fixed pseudo-random number for the pixel (x, y) and the
// seed. The same arguments always give the same number.
func noise(x, y, seed int) uint32 {
	h := uint32(x)*374761393 + uint32(y)*668265263 + uint32(seed)*2246822519
	h = (h ^ (h >> 13)) * 1274126177
	return h ^ (h >> 16)
}

// wave returns a whole number between -amp and amp that repeats every tile
// pixels of x, so that the lines of the grain meet at the edges of a tile.
func wave(x, amp, seed int) int {
	phase := float64(seed%7) * 0.9
	return int(math.Round(float64(amp) * math.Sin(2*math.Pi*float64(x)/tile+phase)))
}

// grain draws wood with dark lines along x and fine dots. The lines are 8
// pixels apart, a divisor of tile, so that they meet at the edges of a tile.
func grain(base color.NRGBA, seed int) func(x, y int) color.NRGBA {
	return func(x, y int) color.NRGBA {
		v := (y + wave(x, 2, seed) + tile) % 8
		switch {
		case v == 0:
			return shade(base, 0.82)
		case v == 4 && noise(x/4, y, seed)%3 == 0:
			return shade(base, 0.9)
		case noise(x, y, seed)%11 == 0:
			return shade(base, 1.06)
		}
		return base
	}
}

// planks draws a floor of boards that run along x, each rows pixels wide,
// with the joints shifted from one board to the next.
func planks(base color.NRGBA, rows, seed int) func(x, y int) color.NRGBA {
	wood := grain(base, seed)
	return func(x, y int) color.NRGBA {
		board := y / rows
		joint := (board * 23) % tile
		if y%rows == 0 || x == joint {
			return shade(base, 0.7)
		}
		f := 0.94 + 0.04*float64(board%3)
		return shade(wood(x, y), f)
	}
}

// tiles draws square tiles of size pixels with grout lines of width gap.
// Each tile has a slightly different tone.
func tiles(base color.NRGBA, size, gap, seed int) func(x, y int) color.NRGBA {
	return func(x, y int) color.NRGBA {
		if x%size < gap || y%size < gap {
			return shade(base, 0.78)
		}
		f := 0.95 + 0.03*float64(noise(x/size, y/size, seed)%3)
		if x%size == gap || y%size == gap {
			f += 0.05
		}
		if noise(x, y, seed)%17 == 0 {
			f -= 0.04
		}
		return shade(base, f)
	}
}

// speckle draws a rough surface, such as plaster or concrete, with light and
// dark dots.
func speckle(base color.NRGBA, seed int) func(x, y int) color.NRGBA {
	return func(x, y int) color.NRGBA {
		switch noise(x, y, seed) % 13 {
		case 0:
			return shade(base, 0.88)
		case 1:
			return shade(base, 1.05)
		case 2:
			return shade(base, 0.94)
		}
		return base
	}
}

// stripes draws wallpaper with faint vertical stripes and a fine texture.
func stripes(base color.NRGBA, seed int) func(x, y int) color.NRGBA {
	return func(x, y int) color.NRGBA {
		f := 1.0
		if x%8 == 0 {
			f = 0.95
		}
		if noise(x, y, seed)%9 == 0 {
			f -= 0.03
		}
		if x%8 == 4 {
			f = 1.02
		}
		return shade(base, f)
	}
}

// brushed draws metal with fine lines along x and a soft light band.
func brushed(base color.NRGBA, seed int) func(x, y int) color.NRGBA {
	return func(x, y int) color.NRGBA {
		f := 1.0 + 0.05*math.Cos(2*math.Pi*float64(y)/tile)
		if noise(x/8, y, seed)%4 == 0 {
			f -= 0.04
		}
		return shade(base, math.Round(f*50)/50)
	}
}

// smooth draws plastic or ceramic with a gentle shade and a light spot.
func smooth(base color.NRGBA, seed int) func(x, y int) color.NRGBA {
	return func(x, y int) color.NRGBA {
		d := math.Hypot(float64(x-20), float64(y-20))
		f := 1.04 - 0.02*math.Floor(d/12)
		if noise(x, y, seed)%29 == 0 {
			f -= 0.03
		}
		return shade(base, f)
	}
}

// weave draws cloth: a fine pattern of threads over and under.
func weave(base color.NRGBA, seed int) func(x, y int) color.NRGBA {
	return func(x, y int) color.NRGBA {
		f := 1.0
		if (x/2+y/2)%2 == 0 {
			f = 0.93
		}
		if (x+y)%2 == 0 {
			f += 0.03
		}
		if noise(x/3, y/3, seed)%7 == 0 {
			f -= 0.05
		}
		return shade(base, f)
	}
}

// panel turns the drawing of a material into the side of a piece of
// furniture: a light edge at the top, a dark edge at the bottom, and a
// joint in the middle.
func panel(material func(x, y int) color.NRGBA) func(x, y int) color.NRGBA {
	return func(x, y int) color.NRGBA {
		c := material(x, y)
		switch {
		case y < 2:
			return shade(c, 1.1)
		case y >= tile-3:
			return shade(c, 0.7)
		case x == tile/2:
			return shade(c, 0.8)
		}
		return shade(c, 0.9)
	}
}

// counterTop draws the top of the kitchen: a stone top with a steel sink and
// two burners.
func counterTop(x, y int) color.NRGBA {
	stone := speckle(rgb(206, 196, 182), 33)
	switch {
	case x >= 6 && x < 30 && y >= 10 && y < 54:
		if x == 6 || x == 29 || y == 10 || y == 53 {
			return shade(steel, 0.8)
		}
		return brushed(steel, 34)(x, y)
	case ring(x, y, 46, 20, 6, 8), ring(x, y, 46, 44, 6, 8):
		return ink
	}
	return stone(x, y)
}

// basinTop draws the top of the washbasin: a white top with an oval bowl.
func basinTop(x, y int) color.NRGBA {
	dx, dy := (float64(x)+0.5-32)/22, (float64(y)+0.5-34)/16
	d := dx*dx + dy*dy
	switch {
	case d < 0.75:
		return shade(rgb(250, 248, 244), 0.92+0.08*d)
	case d < 1:
		return shade(cream, 0.85)
	case y < 10 && x >= 29 && x < 35:
		return steel
	}
	return smooth(cream, 35)(x, y)
}

// ring reports whether the pixel (x, y) lies between the radii r1 and r2
// around (cx, cy).
func ring(x, y, cx, cy int, r1, r2 float64) bool {
	d := math.Hypot(float64(x)+0.5-float64(cx), float64(y)+0.5-float64(cy))
	return d >= r1 && d < r2
}

// doorLeaf draws a door leaf of the material base with a frame, two raised
// panels, and a handle. A frosted door has a glass panel at the top.
func doorLeaf(base color.NRGBA, frosted bool, seed int) func(x, y int) color.NRGBA {
	wood := grain(base, seed)
	return func(x, y int) color.NRGBA {
		h := 2 * tile
		switch {
		case x < 3 || x >= tile-3 || y < 3:
			return shade(base, 0.7)
		case x >= 48 && x < 54 && y >= 66 && y < 70:
			return steel
		case x >= 49 && x < 53 && y >= 70 && y < 72:
			return shade(steel, 0.75)
		case frosted && x >= 12 && x < 52 && y >= 10 && y < 50:
			if (x+y)%5 == 0 {
				return rgb(214, 226, 230)
			}
			return rgb(228, 236, 238)
		case inPanel(x, y, 10, 54, 10, 54) || inPanel(x, y, 10, 54, 76, h-10):
			if x == 10 || y == 10 || y == 76 {
				return shade(base, 1.08)
			}
			return shade(wood(x, y), 0.94)
		case x == 9 || x == 54:
			return shade(base, 0.82)
		}
		return wood(x, y)
	}
}

// inPanel reports whether the pixel (x, y) lies in the rectangle from
// (x1, y1) up to (x2, y2).
func inPanel(x, y, x1, x2, y1, y2 int) bool {
	return x >= x1 && x < x2 && y >= y1 && y < y2
}

// window draws a window: a light frame with a bar, and glass with a light
// streak that lets the scene show through.
func window(x, y int) color.NRGBA {
	frame := rgb(204, 196, 186)
	switch {
	case x < 3 || x >= tile-3 || y < 3 || y >= tile-3:
		return frame
	case x == 3 || y == 3:
		return shade(frame, 0.8)
	case x == tile/2:
		return shade(frame, 0.92)
	case (x+y)%tile >= 40 && (x+y)%tile < 44:
		return color.NRGBA{R: 240, G: 248, B: 250, A: 190}
	}
	return glass
}

// railing draws the glass railing: a rail at the top and clear glass with
// faint streaks.
func railing(x, y int) color.NRGBA {
	switch {
	case y < 4:
		return shade(steel, 1-0.05*float64(y))
	case y == 4:
		return shade(steel, 0.7)
	case (x+2*y)%tile < 3:
		return color.NRGBA{R: 240, G: 248, B: 250, A: 170}
	}
	return color.NRGBA{R: glass.R, G: glass.G, B: glass.B, A: 90}
}

// lamp draws the lamp of a light item, seen from below: a round warm white
// cover in bands, with a rim, on a transparent background.
func lamp(x, y int) color.NRGBA {
	d := math.Hypot(float64(x)+0.5-tile/2, float64(y)+0.5-tile/2)
	switch {
	case d >= 30:
		return clear
	case d >= 27:
		return rgb(196, 184, 168)
	}
	band := math.Floor(d / 6)
	return shade(rgb(255, 248, 228), 1-0.025*band)
}

// dog draws the dog: an apricot toy poodle seen from the side, facing left,
// with curly fur, on a transparent background.
func dog(x, y int) color.NRGBA {
	if !dogBody(x, y) {
		return clear
	}
	outline := shade(apricot, 0.55)
	if !dogBody(x-1, y) || !dogBody(x+1, y) || !dogBody(x, y-1) || !dogBody(x, y+1) {
		return outline
	}
	switch {
	case inPanel(x, y, 13, 15, 21, 23):
		return ink
	case inPanel(x, y, 4, 6, 25, 27):
		return ink
	case ellipse(x, y, 22, 28, 4, 8):
		return shade(apricot, 0.8)
	}
	// Curls: small round spots, lighter at the top and darker at the bottom.
	f := 1.0
	if (x/3+y/3)%2 == 0 {
		f = 0.92
	}
	if noise(x/2, y/2, 36)%5 == 0 {
		f += 0.08
	}
	if y > 44 {
		f -= 0.06
	}
	return shade(apricot, f)
}

// dogBody reports whether the pixel (x, y) is part of the dog.
func dogBody(x, y int) bool {
	legs := [][2]int{{20, 25}, {27, 32}, {40, 45}, {47, 52}}
	for _, l := range legs {
		if x >= l[0] && x < l[1] && y >= 38 && y < 56 {
			return true
		}
	}
	return ellipse(x, y, 34, 36, 16, 10) || // body
		ellipse(x, y, 17, 24, 9, 9) || // head
		ellipse(x, y, 15, 15, 6, 6) || // topknot
		ellipse(x, y, 8, 27, 6, 4) || // muzzle
		ellipse(x, y, 52, 22, 5, 5) || // tail
		(x >= 48 && x < 51 && y >= 24 && y < 32) // root of the tail
}

// ellipse reports whether the center of the pixel (x, y) lies in the
// ellipse around (cx, cy) with the radii rx and ry.
func ellipse(x, y, cx, cy int, rx, ry float64) bool {
	dx := (float64(x) + 0.5 - float64(cx)) / rx
	dy := (float64(y) + 0.5 - float64(cy)) / ry
	return dx*dx+dy*dy < 1
}
