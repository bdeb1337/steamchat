package main

import (
	"bytes"
	"embed"
	"image"
	"image/draw"
	"image/png"
)

// trayIcons are the Electron app's tray icons: 32 px macOS template images
// (*-mac.png) and 64 px colour icons (*-common.png).
//
//go:embed trayicons/*.png
var trayIcons embed.FS

// macTrayCanvas is the padded size of the 32 px macOS icons. Wails scales the
// tray image to the full menu bar height (about 22 pt), so a glyph that fills
// its image looks too big. Centering 32 px in 44 px gives the usual 16 pt.
const macTrayCanvas = 44

// padTrayIcon centers a PNG on a transparent square canvas of size pixels.
// Images already at least that large are returned unchanged.
func padTrayIcon(data []byte, size int) ([]byte, error) {
	src, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	b := src.Bounds()
	if b.Dx() >= size && b.Dy() >= size {
		return data, nil
	}
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	offset := image.Pt((size-b.Dx())/2, (size-b.Dy())/2)
	draw.Draw(dst, b.Sub(b.Min).Add(offset), src, b.Min, draw.Src)
	var out bytes.Buffer
	if err := png.Encode(&out, dst); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
