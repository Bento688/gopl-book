// Surface computes an SVG rendering a 3-D surface function
package main

import (
	"errors"
	"fmt"
	"math"
	"os"
)

const (
	width, height = 600, 320            // canvas size in pixels
	cells         = 100                 // number of grid cells
	xyrange       = 30.0                // axis ranges (-xyrange..+xyrange)
	xyscale       = width / 2 / xyrange // pixels per x or y unit
	zscale        = height * 0.4        // pixels per z unit
	angle         = math.Pi / 6         // angle of x, y axes (=30°)
)

var sin30, cos30 = math.Sin(angle), math.Cos(angle) // sin(30°), cos(30°)
var filename = "pic.svg"

func main() {
	if checkFile() != true {
		os.Exit(1)
	}

	header := fmt.Sprintf("<svg xmlns='http://www.w3.org/2000/svg' "+
		"style ='stroke: grey; fill: white; stroke-width: 0.7' "+
		"width='%d' height='%d'>", width, height)

	err := appendToFile(header)
	if err != nil {
		fmt.Printf("Error: %v", err)	
		os.Exit(1)
	}

	for i := range cells {
		for j := range cells {
			ax, ay := corner(i+1, j)
			bx, by := corner(i, j)
			cx, cy := corner(i, j+1)
			dx, dy := corner(i+1, j+1)

			value := fmt.Sprintf("<polygon points='%g,%g,%g,%g,%g,%g,%g,%g'/>\n", ax, ay, bx, by, cx, cy, dx, dy)
			err := appendToFile(value)
			if err != nil {
				fmt.Printf("Error: %v", err)	
				os.Exit(1)
			}
		}
	}

	err = appendToFile("</svg>")
	if err != nil {
		fmt.Printf("Error: %v", err)	
		os.Exit(1)
	}
}

func checkFile() bool {
	info, err := os.Stat(filename)
	if err == nil {
		// Path exists; ensure it is a file and not a directory
		if !info.IsDir() {
			fmt.Println("File exists. removing")
			err := os.Remove(filename)
			if err != nil {
				fmt.Println("Error deleting file")
				return false
			}

			_, err = os.Create(filename)
			if err != nil {
				fmt.Println("Error creating file")
				return false
			}
			return true
		} else {
			fmt.Println("Path exists, but it is a directory. removing")
			err := os.Remove(filename)
			if err != nil {
				fmt.Println("Error deleting file")
				return false
			}

			_, err = os.Create(filename)
			if err != nil {
				fmt.Println("Error creating file")
				return false
			}
			return true
		}
	} else if errors.Is(err, os.ErrNotExist) {
		fmt.Println("File does not exist. creating")
		_, err := os.Create(filename)
		if err != nil {
			fmt.Println("Error creating file")
			return false
		}
		return true
	} else {
		// Handle other potential errors (e.g., permission denied)
		fmt.Println("Error checking file:", err)
		return false
	}
}

func appendToFile(val string) (err error) {
	// Open the file in append-only and write-only mode, creating it if it doesn't exist
	f, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	// Append text to the file (use f.Write for []byte data)
	if _, err := f.WriteString(val); err != nil {
		return err
	}
	return nil
}

func corner(i, j int) (float64, float64) {
	// Find point (x,y) at corner of cell (i,j)
	x := xyrange * (float64(i)/cells - 0.5)
	y := xyrange * (float64(j)/cells - 0.5)

	// Compute surface height of z
	z := f(x, y)

	// Project (x,y,z) isometricallly onto 2-d SVG canvas (sx,sy).
	sx := width/2 + (x-y)*cos30*xyscale
	sy := height/2 + (x+y)*sin30*xyscale - z*zscale

	return sx, sy
}

func f(x, y float64) float64 {
	r := math.Hypot(x, y) // distance from (0,0)
	if r == 0 {
		return 1
	}
	return math.Sin(r) / r
}
