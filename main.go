package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
)

const (
	width     = 3840
	height    = 2160
	gridLines = 22
)

var horizonY = int(math.Round(float64(height) * 0.62))

func render() error {
	canvas := image.NewRGBA(image.Rect(0, 0, width, height))

	paintSky(canvas)
	paintSun(canvas)
	paintMountains(canvas)
	paintGrid(canvas)

	file, err := os.Create("synthwave_sunset.png")
	if err != nil {
		return err
	}
	defer file.Close()

	return png.Encode(file, canvas)
}

func paintSky(img *image.RGBA) {
	stops := []color.RGBA{
		{17, 12, 47, 255},   // deep indigo
		{42, 23, 89, 255},   // violet
		{96, 35, 135, 255},  // magenta-purple
		{176, 59, 144, 255}, // neon magenta
		{244, 132, 91, 255}, // warm orange
	}

	for y := 0; y < horizonY; y++ {
		t := float64(y) / float64(horizonY-1)
		// Quantize the gradient to preserve a pixel-art feel.
		quantized := math.Round(t*24) / 24
		col := sampleGradient(stops, quantized)
		for x := 0; x < width; x++ {
			img.Set(x, y, col)
		}
	}

	// Below the horizon gets a deep base for silhouettes and the neon grid.
	ground := color.RGBA{10, 6, 24, 255}
	draw.Draw(img, image.Rect(0, horizonY, width, height), &image.Uniform{ground}, image.Point{}, draw.Src)
}

func paintSun(img *image.RGBA) {
	centerX := width / 2
	centerY := int(math.Round(float64(height) * 0.44))
	radius := int(math.Round(float64(height) * 0.17))

	// Gradient from white-hot center to neon orange edge.
	sunStops := []color.RGBA{
		{255, 249, 224, 255},
		{255, 206, 120, 255},
		{255, 140, 96, 255},
		{252, 95, 122, 255},
	}

	for dy := -radius; dy <= radius; dy++ {
		y := centerY + dy
		if y < 0 || y >= height {
			continue
		}

		// Skip every few rows to create scanline bands through the sun.
		if (y/4)%2 == 0 {
			continue
		}

		dx := int(math.Sqrt(float64(radius*radius - dy*dy)))
		for x := centerX - dx; x <= centerX+dx; x++ {
			if x < 0 || x >= width {
				continue
			}
			dist := math.Sqrt(float64(dx*dx+dy*dy)) / float64(radius)
			col := sampleGradient(sunStops, dist)
			img.Set(x, y, col)
		}
	}
}

func paintMountains(img *image.RGBA) {
	baseColors := []color.RGBA{
		{28, 11, 53, 255},  // far layer
		{45, 12, 79, 255},  // mid layer
		{73, 17, 110, 255}, // near layer
	}

	// Three passes to build parallax layers.
	for layer := 0; layer < 3; layer++ {
		col := baseColors[layer]
		heightScale := 0.12 + float64(layer)*0.06
		roughness := 0.0016 + float64(layer)*0.0008
		offset := float64(layer) * 70

		for x := 0; x < width; x++ {
			peakBase := float64(horizonY) - float64(height)*heightScale
			noise := math.Sin(float64(x)*roughness+offset)*0.5 + math.Sin(float64(x)*roughness*2+offset*1.3)*0.3
			ridge := peakBase + noise*float64(height)*0.08
			for y := int(ridge); y < height; y++ {
				if y >= 0 && y < height {
					img.Set(x, y, col)
				}
			}
		}
	}
}

func paintGrid(img *image.RGBA) {
	gridColor := color.RGBA{118, 45, 255, 180}
	baseSpacing := 90.0
	vanishX := float64(width) / 2
	vanishY := float64(horizonY)

	// Converging vertical lines.
	for i := -gridLines; i <= gridLines; i++ {
		offset := float64(i) * baseSpacing
		startX := float64(width)/2 + offset
		drawLine(img, int(startX), height-1, int(vanishX), int(vanishY), gridColor)
	}

	// Horizontal grid bands that compress toward the horizon.
	bands := 18
	for i := 1; i <= bands; i++ {
		t := float64(i) / float64(bands)
		// Nonlinear spacing for perspective.
		y := int(vanishY + math.Pow(t, 1.6)*float64(height-1-int(vanishY)))
		drawLine(img, 0, y, width-1, y, gridColor)
	}
}

func drawLine(img *image.RGBA, x0, y0, x1, y1 int, col color.RGBA) {
	dx := int(math.Abs(float64(x1 - x0)))
	dy := -int(math.Abs(float64(y1 - y0)))
	sx := 1
	if x0 >= x1 {
		sx = -1
	}
	sy := 1
	if y0 >= y1 {
		sy = -1
	}
	err := dx + dy

	for {
		if x0 >= 0 && x0 < width && y0 >= 0 && y0 < height {
			img.Set(x0, y0, col)
		}
		if x0 == x1 && y0 == y1 {
			break
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

func sampleGradient(stops []color.RGBA, t float64) color.RGBA {
	if t <= 0 {
		return stops[0]
	}
	if t >= 1 {
		return stops[len(stops)-1]
	}

	span := 1.0 / float64(len(stops)-1)
	index := int(t / span)
	localT := (t - span*float64(index)) / span

	return lerpColor(stops[index], stops[index+1], localT)
}

func lerpColor(a, b color.RGBA, t float64) color.RGBA {
	return color.RGBA{
		R: uint8(float64(a.R) + (float64(b.R)-float64(a.R))*t),
		G: uint8(float64(a.G) + (float64(b.G)-float64(a.G))*t),
		B: uint8(float64(a.B) + (float64(b.B)-float64(a.B))*t),
		A: 255,
	}
}

func main() {
	err := render()
	if err != nil {
		panic(err)
	}
}
