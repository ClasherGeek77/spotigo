// Command icon draws the Spotigo app icon (green rounded square, white equalizer bars) as an .iconset folder.
//
// Usage:
//
//	go run ./tools/icon <output.iconset>   then: iconutil -c icns <output.iconset>   (macOS)
//	go run ./tools/icon -ico <output.ico>  a 256x256 PNG-in-ICO file                  (Windows shortcut)
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
)

const supersample = 4

type iconFile struct {
	name string
	size int
}

var iconFiles = []iconFile{
	{"icon_16x16.png", 16},
	{"icon_16x16@2x.png", 32},
	{"icon_32x32.png", 32},
	{"icon_32x32@2x.png", 64},
	{"icon_128x128.png", 128},
	{"icon_128x128@2x.png", 256},
	{"icon_256x256.png", 256},
	{"icon_256x256@2x.png", 512},
	{"icon_512x512.png", 512},
	{"icon_512x512@2x.png", 1024},
}

// barHeights are the relative heights of the five equalizer bars.
var barHeights = []float64{0.34, 0.58, 0.82, 0.50, 0.28}

func insideRoundedSquare(x, y, size, radius float64) bool {
	margin := size * 0.04
	left, top := margin, margin
	right, bottom := size-margin, size-margin
	if x < left || x > right || y < top || y > bottom {
		return false
	}
	cornerX := math.Min(x-left, right-x)
	cornerY := math.Min(y-top, bottom-y)
	if cornerX >= radius || cornerY >= radius {
		return true
	}
	dx := radius - cornerX
	dy := radius - cornerY
	return dx*dx+dy*dy <= radius*radius
}

func insideBar(x, y, size float64) bool {
	count := float64(len(barHeights))
	barWidth := size * 0.085
	gap := size * 0.055
	total := count*barWidth + (count-1)*gap
	start := (size - total) / 2
	for index, relative := range barHeights {
		barLeft := start + float64(index)*(barWidth+gap)
		barRight := barLeft + barWidth
		height := size * 0.62 * relative
		barTop := (size - height) / 2
		barBottom := barTop + height
		if x < barLeft || x > barRight || y < barTop || y > barBottom {
			continue
		}
		radius := barWidth / 2
		capTop := barTop + radius
		capBottom := barBottom - radius
		if y >= capTop && y <= capBottom {
			return true
		}
		centerX := (barLeft + barRight) / 2
		centerY := capTop
		if y > capBottom {
			centerY = capBottom
		}
		dx := x - centerX
		dy := y - centerY
		if dx*dx+dy*dy <= radius*radius {
			return true
		}
	}
	return false
}

func background(y, size float64) (float64, float64, float64) {
	t := y / size
	red := 34 + (21-34)*t
	green := 197 + (128-197)*t
	blue := 94 + (61-94)*t
	return red, green, blue
}

func render(size int) *image.RGBA {
	image := image.NewRGBA(imageRect(size))
	full := float64(size)
	radius := full * 0.2237
	for pixelY := 0; pixelY < size; pixelY++ {
		for pixelX := 0; pixelX < size; pixelX++ {
			var red, green, blue, alpha float64
			for subY := 0; subY < supersample; subY++ {
				for subX := 0; subX < supersample; subX++ {
					x := float64(pixelX) + (float64(subX)+0.5)/supersample
					y := float64(pixelY) + (float64(subY)+0.5)/supersample
					if !insideRoundedSquare(x, y, full, radius) {
						continue
					}
					alpha++
					if insideBar(x, y, full) {
						red += 255
						green += 255
						blue += 255
						continue
					}
					r, g, b := background(y, full)
					red += r
					green += g
					blue += b
				}
			}
			samples := float64(supersample * supersample)
			if alpha == 0 {
				continue
			}
			image.SetRGBA(pixelX, pixelY, color.RGBA{
				R: uint8(red / alpha),
				G: uint8(green / alpha),
				B: uint8(blue / alpha),
				A: uint8(255 * alpha / samples),
			})
		}
	}
	return image
}

func imageRect(size int) image.Rectangle {
	return image.Rect(0, 0, size, size)
}

const (
	icoSize       = 256
	icoHeaderSize = 22
)

// icoHeader is the ICONDIR plus one ICONDIRENTRY that point at a PNG image, which ICO has allowed since Vista.
type icoHeader struct {
	Reserved    uint16
	Kind        uint16
	Count       uint16
	Width       uint8 // 0 means 256
	Height      uint8 // 0 means 256
	Colors      uint8
	Padding     uint8
	Planes      uint16
	BitCount    uint16
	ImageBytes  uint32
	ImageOffset uint32
}

func writeICO(path string) error {
	var pngData bytes.Buffer
	err := png.Encode(&pngData, render(icoSize))
	if err != nil {
		return err
	}
	header := icoHeader{
		Kind:        1,
		Count:       1,
		Planes:      1,
		BitCount:    32,
		ImageBytes:  uint32(pngData.Len()),
		ImageOffset: icoHeaderSize,
	}
	var file bytes.Buffer
	err = binary.Write(&file, binary.LittleEndian, header)
	if err != nil {
		return err
	}
	file.Write(pngData.Bytes())
	return os.WriteFile(path, file.Bytes(), 0o644)
}

func writeIconset(directory string) error {
	err := os.MkdirAll(directory, 0o755)
	if err != nil {
		return err
	}
	for _, file := range iconFiles {
		path := filepath.Join(directory, file.name)
		output, err := os.Create(path)
		if err != nil {
			return err
		}
		err = png.Encode(output, render(file.size))
		output.Close()
		if err != nil {
			return err
		}
	}
	fmt.Printf("wrote %d icons to %s\n", len(iconFiles), directory)
	return nil
}

func main() {
	if len(os.Args) == 3 && os.Args[1] == "-ico" {
		err := writeICO(os.Args[2])
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("wrote %s\n", os.Args[2])
		return
	}
	if len(os.Args) != 2 {
		log.Fatal("usage: icon <output.iconset> | icon -ico <output.ico>")
	}
	err := writeIconset(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
}
