package main

import (
	"image"
	"image/color"
	"math"
)

type frame struct {
	text                 string
	mode                 phase
	paused, hover, light bool
	hot                  int
	secondsLeft          int
	total                int
	scale                float64
}

func (f frame) width() float64 {
	if len(f.text) > 5 {
		return 180
	}
	return 140
}

const height = 52

func (f frame) dimensions() point {
	return point{int32(math.Round(f.width() * f.scale)), int32(math.Round(height * f.scale))}
}

func rgb(hex int) color.RGBA { return color.RGBA{byte(hex >> 16), byte(hex >> 8), byte(hex), 255} }

type painter struct {
	*image.RGBA
	scale float64
}

// Shapes supply the signed distance to their edge in logical pixels.
// A one-device-pixel coverage ramp anti-aliases the edge at any scale.
func (p painter) shape(cx, cy, rx, ry float64, c color.RGBA, distance func(float64, float64) float64) {
	s := p.scale
	area := image.Rect(int((cx-rx)*s)-1, int((cy-ry)*s)-1, int((cx+rx)*s)+2, int((cy+ry)*s)+2).Intersect(p.Bounds())
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			dx, dy := (float64(x)+.5)/s-cx, (float64(y)+.5)/s-cy
			coverage := .5 - distance(dx, dy)*s
			if coverage <= 0 {
				continue
			}
			a := uint32(min(1.0, coverage)*float64(c.A) + .5)
			idx := y*p.Stride + 4*x
			q := p.Pix[idx : idx+4]
			q[0] = byte((uint32(c.R)*a + uint32(q[0])*(255-a) + 127) / 255)
			q[1] = byte((uint32(c.G)*a + uint32(q[1])*(255-a) + 127) / 255)
			q[2] = byte((uint32(c.B)*a + uint32(q[2])*(255-a) + 127) / 255)
			q[3] = byte(a + (uint32(q[3])*(255-a)+127)/255)
		}
	}
}

func (p painter) box(x, y, w, h, r float64, c color.RGBA) {
	p.shape(x, y, w/2, h/2, c, func(dx, dy float64) float64 {
		u, v := math.Abs(dx)-w/2+r, math.Abs(dy)-h/2+r
		return math.Sqrt(max(u, 0)*max(u, 0)+max(v, 0)*max(v, 0)) + min(max(u, v), 0) - r
	})
}
func (p painter) dot(x, y, r float64, c color.RGBA) {
	p.shape(x, y, r, r, c, func(dx, dy float64) float64 { return math.Sqrt(dx*dx+dy*dy) - r })
}
func (p painter) arc(x, y, r, stroke, start, sweep float64, c color.RGBA) {
	p.shape(x, y, r+stroke, r+stroke, c, func(dx, dy float64) float64 {
		a := math.Mod(math.Atan2(dx, -dy)-start+2*math.Pi, 2*math.Pi)
		if a <= sweep {
			return math.Abs(math.Hypot(dx, dy)-r) - stroke/2
		}
		end := start + sweep
		return min(math.Hypot(dx-r*math.Sin(start), dy+r*math.Cos(start)), math.Hypot(dx-r*math.Sin(end), dy+r*math.Cos(end))) - stroke/2
	})
}
func (p painter) play(x, y float64, c color.RGBA) {
	p.shape(x, y, 7, 7, c, func(dx, dy float64) float64 {
		return max(-dx-3.6, (dx+1.65*math.Abs(dy)-5.4)/1.93) - .35
	})
}

func (f frame) render(d *digits) *image.RGBA {
	size := f.dimensions()
	p := painter{image.NewRGBA(image.Rect(0, 0, int(size.X), int(size.Y))), f.scale}
	edge, bg, ink, secondary, track := rgb(0x42454c), rgb(0x1c1e24), rgb(0xf7f8fa), rgb(0xb2b7c2), rgb(0x41434b)
	tomato, mint := rgb(0xff806b), rgb(0x68dfbc)
	if f.light {
		edge, bg, ink, secondary, track = rgb(0xd4d5d9), rgb(0xfdfdfc), rgb(0x1d2026), rgb(0x676b73), rgb(0xe5e6ea)
		tomato, mint = rgb(0xdc482e), rgb(0x088668)
	}
	w := f.width()
	p.box(w/2, 26, w, 52, 19, edge)
	p.box(w/2, 26, w-2, 50, 18, bg)
	accent := tomato
	if f.mode == shortBreak || f.mode == longBreak {
		accent = mint
	}
	colon := ink
	if f.mode != clock {
		colon = accent
		p.arc(19, 26, 7.5, 2.1, 0, 2*math.Pi, track)
		p.arc(19, 26, 7.5, 2.1, 0, 2*math.Pi*float64(f.secondsLeft)/float64(f.total), accent)
	} else if f.hover {
		if f.hot == menuHit {
			p.dot(19, 26, 12, track)
		}
		for i := -1; i <= 1; i++ {
			p.dot(19+float64(i)*4.6, 26, 1.25, secondary)
		}
	}
	d.draw(p, f.text, ink, colon)
	if f.hover || f.mode != clock {
		x := w - 19
		if f.hot == actionHit {
			p.dot(x, 26, 12, track)
			secondary = accent
		}
		if f.mode == clock || f.paused {
			p.play(x, 26, accent)
		} else {
			p.box(x-2.75, 26, 2.5, 11, 1.25, secondary)
			p.box(x+2.75, 26, 2.5, 11, 1.25, secondary)
		}
	}
	return p.RGBA
}

func appIcon(size int) *image.RGBA {
	p := painter{image.NewRGBA(image.Rect(0, 0, size, size)), float64(size) / 64}
	p.box(32, 32, 64, 64, 16, rgb(0x1c1e24))
	p.arc(32, 32, 21, 5, .55, math.Pi*2-1.1, rgb(0xff806b))
	p.dot(32, 11, 2.7, rgb(0x68dfbc))
	p.box(32, 26, 4.6, 16.6, 2.3, rgb(0xffffff))
	p.box(36.5, 32, 13.6, 4.6, 2.3, rgb(0xffffff))
	return p.RGBA
}
