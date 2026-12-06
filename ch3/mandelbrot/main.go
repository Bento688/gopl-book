// Mandelbrot emits a PNG image of the Mandelbrot fractal.
package main

import (
	"image"
	"image/color"
	"image/png"
	"math/cmplx"
	"os"
)

func main() {
	const (
		xmin, ymin, xmax, ymax = -2, -2, +2, +2
		width, height          = 1024, 1024
	)

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for py := 0; py < height; py++ {
		for px := 0; px < width; px++ {
			var r, g, b uint32

			// calculate the boundaries of subpixels
			for sy := 0; sy < 2; sy++ {
				for sx := 0; sx < 2; sx++ {
					// Centers of the pixels
					sampleX := float64(px) + (float64(sx)+0.5)/2
					sampleY := float64(py) + (float64(sy)+0.5)/2

					x := sampleX/width*(xmax-xmin) + xmin
					y := sampleY/height*(ymax-ymin) + ymin

					c := mandelbrot(complex(x, y))
					r += uint32(c.R)
					g += uint32(c.G)
					b += uint32(c.B)
				}
			}

			img.SetRGBA(px, py, color.RGBA{
				R: uint8(r / 4),
				G: uint8(g / 4),
				B: uint8(b / 4),
				A: 255,
			})
		}
	}
	png.Encode(os.Stdout, img)
}

func mandelbrot(z complex128) color.RGBA {
	const iterations = 200
	const contrast = 15

	var v complex128
	for n := uint8(0); n < iterations; n++ {
		v = v*v + z
		shade := uint8(255 - contrast * n)
		if cmplx.Abs(v) > 2 {
			return color.RGBA{
				shade,
				shade,
				shade,
				255,
			}
		}
	}
	return color.RGBA{255, 0, 0, 255}
}
