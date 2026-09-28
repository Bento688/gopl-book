// server lissajous on a web-server

package main

import (
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"log"
	"math"
	"math/rand"
	"net/http"
	"strconv"
	"sync"
)

var mu sync.Mutex
var count int

var palette = []color.Color{
	color.Black,
	color.RGBA{255, 0, 0, 255},   // red
	color.RGBA{255, 255, 0, 255}, // red / green
	color.RGBA{0, 255, 0, 255},   // green
	color.RGBA{0, 255, 255, 255}, // green / blue
	color.RGBA{0, 0, 255, 255},   // green
}

const (
	blackIndex = 0 // next color in palette
	greenIndex = 1 // first color in palette
)

type LissajousConfig struct {
	w      http.ResponseWriter
	cycles int
}

func main() {
	handler := func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			log.Print(err)
		}

		if r.URL.Query().Has("cycles") {

			queryValues := r.URL.Query()
			cycles, err := strconv.Atoi(queryValues.Get("cycles"))
			if err != nil {
				fmt.Fprint(w, err)
				return
			}

			config := LissajousConfig{
				w:      w,
				cycles: cycles,
			}

			lissajous(config)
		}

		config := LissajousConfig{
			w:      w,
			cycles: 5,
		}
		lissajous(config)
	}
	http.HandleFunc("/", handler)
	http.HandleFunc("/count", counter)
	log.Fatal(http.ListenAndServe("localhost:8000", nil))
}

// echoes the number of counts so far
func counter(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	fmt.Fprintf(w, "Count %d\n", count)
	mu.Unlock()
}

func lissajous(config LissajousConfig) {
	const (
		res     = 0.001 // angular resolutoin
		size    = 100   // image canvas covers [-size..+size]
		nframes = 64    // number of animation frames
		delay   = 8     // delay between frames in 10ms units
	)

	var cycles int

	if config.cycles == 0 {
		cycles = 5
	} else {
		cycles = config.cycles
	}

	freq := rand.Float64() * 3.0 // relative frequency of y oscillator
	anim := gif.GIF{LoopCount: nframes}
	phase := 0.0 // phase difference
	for range nframes {
		rect := image.Rect(0, 0, 2*size+1, 2*size+1)
		img := image.NewPaletted(rect, palette)
		for t := 0.0; t < float64(cycles)*2*math.Pi; t += res {
			x := math.Sin(t)
			y := math.Sin(t*freq + phase)
			img.SetColorIndex(size+int(x*size+0.5), size+int(y*size+0.5),
				uint8(rand.Intn(len(palette))))
		}
		phase += 0.1
		anim.Delay = append(anim.Delay, delay)
		anim.Image = append(anim.Image, img)
	}
	gif.EncodeAll(config.w, &anim)
}
