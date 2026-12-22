package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"runtime"
	"testing"
	"unsafe"
)

func TestNativeSizes(t *testing.T) {
	if unsafe.Sizeof(notifyData{}) != 976 || unsafe.Sizeof(windowClass{}) != 80 || unsafe.Sizeof(message{}) != 48 {
		t.Fatal("unexpected Windows ABI")
	}
}

func TestRender(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	for _, scale := range []float64{.8, 1, 1.25, 1.5, 2, 3} {
		d := newDigits(scale)
		if d == nil {
			t.Fatal("loading system digits")
		}
		for _, s := range []string{"00:00", "12:34:56", "78:59"} {
			f := frame{scale: scale, text: s}
			img := f.render(d)
			if img.RGBAAt(0, 0).A != 0 || img.RGBAAt(img.Bounds().Dx()/2, img.Bounds().Dy()/2).A != 255 {
				t.Fatal("incorrect alpha")
			}
		}
	}
}

func writePNG(t *testing.T, name string, img image.Image) {
	file, err := os.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err = png.Encode(file, img); err != nil {
		t.Fatal(err)
	}
}

// Windows can read PNG-compressed entries directly from an ICO file.
func writeIcon(t *testing.T) {
	sizes := []int{16, 24, 32, 48, 64, 128, 256}
	var header, images bytes.Buffer
	header.Write([]byte{0, 0, 1, 0, byte(len(sizes)), 0})
	for _, size := range sizes {
		offset := images.Len()
		if err := png.Encode(&images, appIcon(size)); err != nil {
			t.Fatal(err)
		}
		header.Write([]byte{byte(size), byte(size), 0, 0, 1, 0, 32, 0})
		binary.Write(&header, binary.LittleEndian, uint32(images.Len()-offset))
		binary.Write(&header, binary.LittleEndian, uint32(6+16*len(sizes)+offset))
	}
	if err := os.WriteFile("winres/yearflow.ico", append(header.Bytes(), images.Bytes()...), 0644); err != nil {
		t.Fatal(err)
	}
}

// Opt-in to regenerate the icon and README samples with the app renderer.
func TestArtwork(t *testing.T) {
	if os.Getenv("YEARFLOW_ART") != "1" {
		t.Skip("set YEARFLOW_ART=1 to update images")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := os.MkdirAll("docs", 0755); err != nil {
		t.Fatal(err)
	}
	writePNG(t, "winres/yearflow.png", appIcon(256))
	writeIcon(t)
	p := painter{image.NewRGBA(image.Rect(0, 0, 1176, 296)), 2}
	for y := 0; y < 296; y++ {
		for x := 0; x < 1176; x++ {
			u, v := float64(x)/1176, float64(y)/296
			// A soft background behind the three real window states.
			a, b, c := rgb(0xe2e6f8), rgb(0xffdecf), rgb(0xb4e1d8)
			mix := func(i, j, k uint8) uint8 {
				q := math.Exp(-6*(u-.68)*(u-.68) - 1.4*(v+u-1.1)*(v+u-1.1))
				return uint8((1-u)*float64(i) + u*float64(k) + q*(float64(j)-(1-u)*float64(i)-u*float64(k)))
			}
			p.SetRGBA(x, y, color.RGBA{mix(a.R, b.R, c.R), mix(a.G, b.G, c.G), mix(a.B, b.B, c.B), 255})
		}
	}
	d := newDigits(2)
	frames := []frame{
		{text: "09:41", scale: 2},
		{text: "18:24", scale: 2, mode: focus, secondsLeft: 1104, total: 1500},
		{text: "03:12", scale: 2, mode: shortBreak, secondsLeft: 192, total: 300, light: true},
	}
	for i, f := range frames {
		x := 114 + 180*i
		for n := 20; n >= 1; n-- {
			r := float64(n) * 1.4
			alpha := byte(4*math.Exp(-r*r/125) + .5)
			p.box(float64(x), 79, 138+r, 50+r, 18+r/2, color.RGBA{28, 28, 46, alpha})
		}
		img := f.render(d)
		draw.Draw(p.RGBA, img.Bounds().Add(image.Pt(2*x-140, 96)), img, image.Point{}, draw.Over)
	}
	writePNG(t, "docs/preview.png", p)
}
