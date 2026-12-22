package main

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"unsafe"
)

// Rasterize the ten system glyphs once at each DPI. Oversampling gives smooth
// edges without colored ClearType fringes on a translucent surface.
type digits struct {
	masks [10]*image.Alpha
	scale float64
}

func newDigits(scale float64) *digits {
	const samples = 4
	d := &digits{scale: scale}
	size := int(math.Round(28 * scale * samples))
	side := size * 2
	buf := newSurface(side, side)
	if buf == nil {
		return nil
	}
	defer buf.close()
	font, _, _ := createFont.Call(uintptr(-size), 0, 0, 0, 600, 0, 0, 0, 1, 0, 0, 4, 0, uintptr(unsafe.Pointer(wide("Segoe UI"))))
	if font == 0 {
		return nil
	}
	old, _, _ := selectObject.Call(buf.dc, font)
	defer deleteObject.Call(font)
	defer selectObject.Call(buf.dc, old)
	textColor.Call(buf.dc, 0xffffff)
	backColor.Call(buf.dc, 0)
	for n := 0; n < 10; n++ {
		clear(buf.pixels)
		digit := uint16('0' + n)
		textOut.Call(buf.dc, 0, 0, uintptr(unsafe.Pointer(&digit)), 1)
		flushGDI.Call()
		l, r, t, b := side, 0, side, 0
		for i := 0; i < len(buf.pixels); i += 4 {
			if buf.pixels[i] == 0 {
				continue
			}
			x, y := i/4%side, i/4/side
			l, r, t, b = min(l, x), max(r, x+1), min(t, y), max(b, y+1)
		}
		if r <= l || b <= t {
			return nil
		}
		w, h := (r-l+samples-1)/samples, (b-t+samples-1)/samples
		a := image.NewAlpha(image.Rect(0, 0, w, h))
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				sum := 0
				for j := 0; j < samples; j++ {
					for i := 0; i < samples; i++ {
						sum += int(buf.pixels[4*((t+y*samples+j)*side+l+x*samples+i)])
					}
				}
				a.Pix[y*w+x] = byte((sum + samples*samples/2) / (samples * samples))
			}
		}
		d.masks[n] = a
	}
	return d
}

func (d *digits) draw(p painter, text string, ink, colon color.RGBA) {
	x := float64(p.Bounds().Dx())/p.scale/2 - float64(len(text)/3+1)*16 - float64(len(text)/3)*4
	y := float64(p.Bounds().Dy()) / p.scale / 2
	for _, ch := range text {
		if ch == ':' {
			p.dot(x+4, y-4.2, 1.55, colon)
			p.dot(x+4, y+4.2, 1.55, colon)
			x += 8
			continue
		}
		a := d.masks[ch-'0']
		w, h := a.Bounds().Dx(), a.Bounds().Dy()
		left := int(math.Round((x+8)*p.scale - float64(w)/2))
		top := int(math.Round(y*p.scale - float64(h)/2))
		draw.DrawMask(p.RGBA, image.Rect(left, top, left+w, top+h), image.NewUniform(ink), image.Point{}, a, image.Point{}, draw.Over)
		x += 16
	}
}
