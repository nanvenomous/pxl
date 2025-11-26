package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"math/rand"
	"os"
	"time"
)

const (
	width     = 3840
	height    = 2160
	gridLines = 22
)

var horizonY = int(math.Round(float64(height) * 0.62))

func render() error {
	palette, err := buildPalette(defaultPaletteSpec)
	if err != nil {
		return err
	}

	canvas := image.NewRGBA(image.Rect(0, 0, width, height))

	paintSky(canvas, palette)
	paintSun(canvas, palette)
	addSunGlow(canvas, palette)
	paintMountains(canvas, palette)
	paintGrid(canvas, palette)
	addHaze(canvas, palette)
	addVignette(canvas)
	addGrain(canvas)

	file, err := os.Create("synthwave_sunset.png")
	if err != nil {
		return err
	}
	defer file.Close()

	return png.Encode(file, canvas)
}

func paintSky(img *image.RGBA, palette Palette) {
	stops := palette.Sky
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
	draw.Draw(img, image.Rect(0, horizonY, width, height), &image.Uniform{palette.Ground}, image.Point{}, draw.Src)
}

func paintSun(img *image.RGBA, palette Palette) {
	centerX := width / 2
	centerY := int(math.Round(float64(height) * 0.44))
	radius := int(math.Round(float64(height) * 0.17))

	sunStops := palette.Sun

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

func paintMountains(img *image.RGBA, palette Palette) {
	baseColors := palette.Mountains
	// Three passes to build parallax layers.
	heightScales := []float64{0.22, 0.17, 0.12}      // taller in the distance, lower in the foreground
	roughnesses := []float64{0.0014, 0.0018, 0.0023} // nearer layers get a bit more jagged
	offsets := []float64{0, 70, 140}
	for layer := 0; layer < 3; layer++ {
		col := baseColors[layer]
		heightScale := heightScales[layer]
		roughness := roughnesses[layer]
		offset := offsets[layer]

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

func paintGrid(img *image.RGBA, palette Palette) {
	gridColor := palette.Grid
	baseSpacing := 90.0
	vanishX := float64(width) / 2
	vanishY := float64(horizonY)

	// Converging vertical lines.
	for i := -gridLines; i <= gridLines; i++ {
		offset := float64(i) * baseSpacing
		startX := float64(width)/2 + offset
		lineColor := modulateColor(gridColor, 1.0, 1.0)
		drawLine(img, int(startX), height-1, int(vanishX), int(vanishY), lineColor)
	}

	// Horizontal grid bands that compress toward the horizon.
	bands := 18
	for i := 1; i <= bands; i++ {
		t := float64(i) / float64(bands)
		// Nonlinear spacing for perspective.
		y := int(vanishY + math.Pow(t, 1.6)*float64(height-1-int(vanishY)))
		alphaScale := 1 - 0.35*t
		shine := 1.0
		if i%4 == 0 {
			shine = 1.35
		} else if i%7 == 0 {
			shine = 1.18
		}
		lineColor := modulateColor(gridColor, shine, alphaScale)
		drawLine(img, 0, y, width-1, y, lineColor)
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

func addSunGlow(img *image.RGBA, palette Palette) {
	centerX := width / 2
	centerY := int(math.Round(float64(height) * 0.44))
	coreRadius := int(math.Round(float64(height) * 0.17))

	glowRadius := int(float64(coreRadius) * 1.2)

	for y := centerY - glowRadius; y <= centerY+glowRadius; y++ {
		if y < 0 || y >= height {
			continue
		}
		if y >= horizonY {
			continue
		}
		for x := centerX - glowRadius; x <= centerX+glowRadius; x++ {
			if x < 0 || x >= width {
				continue
			}
			dx := float64(x - centerX)
			dy := float64(y - centerY)
			dist := math.Sqrt(dx*dx + dy*dy)
			if dist > float64(glowRadius) {
				continue
			}

			norm := dist / float64(glowRadius)
			glowAlpha := math.Pow(1-norm, 1.3)
			glow := sampleGradient(palette.Sun, math.Min(norm*1.05, 1))
			glow.A = uint8(glowAlpha * 55)

			dst := img.RGBAAt(x, y)
			img.SetRGBA(x, y, blendOver(dst, glow))
		}
	}
}

func addHaze(img *image.RGBA, palette Palette) {
	hazeBase := palette.Sky[len(palette.Sky)-1]

	for y := 0; y < height; y++ {
		dist := math.Abs(float64(y-horizonY)) / float64(height)
		if dist >= 0.2 {
			continue
		}
		alpha := (0.2 - dist) / 0.2
		haze := hazeBase
		haze.A = uint8(alpha * 60)

		for x := 0; x < width; x++ {
			dst := img.RGBAAt(x, y)
			img.SetRGBA(x, y, blendOver(dst, haze))
		}
	}
}

func addVignette(img *image.RGBA) {
	cx := float64(width) / 2
	cy := float64(height) / 2
	maxRadius := math.Hypot(cx, cy)

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			dx := float64(x) - cx
			dy := float64(y) - cy
			dist := math.Hypot(dx, dy) / maxRadius
			intensity := clamp((dist-0.78)/0.22, 0, 1)
			if intensity <= 0 {
				continue
			}

			shadow := color.RGBA{0, 0, 0, uint8(intensity * 80)}
			dst := img.RGBAAt(x, y)
			img.SetRGBA(x, y, blendOver(dst, shadow))
		}
	}
}

func addGrain(img *image.RGBA) {
	src := rand.New(rand.NewSource(time.Now().UnixNano()))
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.RGBAAt(x, y)
			noise := src.Intn(5) - 2 // [-2, 2]
			nR := clampByteFloat(float64(int(c.R) + noise))
			nG := clampByteFloat(float64(int(c.G) + noise))
			nB := clampByteFloat(float64(int(c.B) + noise))
			img.SetRGBA(x, y, color.RGBA{R: nR, G: nG, B: nB, A: c.A})
		}
	}
}

func blendOver(dst, src color.RGBA) color.RGBA {
	srcA := float64(src.A) / 255.0
	invA := 1 - srcA
	return color.RGBA{
		R: uint8(float64(src.R)*srcA + float64(dst.R)*invA),
		G: uint8(float64(src.G)*srcA + float64(dst.G)*invA),
		B: uint8(float64(src.B)*srcA + float64(dst.B)*invA),
		A: 255,
	}
}

func clamp(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func clampByteFloat(v float64) uint8 {
	return uint8(clamp(math.Round(v), 0, 255))
}

func modulateColor(c color.RGBA, brightness, alphaScale float64) color.RGBA {
	return color.RGBA{
		R: clampByteFloat(float64(c.R) * brightness),
		G: clampByteFloat(float64(c.G) * brightness),
		B: clampByteFloat(float64(c.B) * brightness),
		A: clampByteFloat(float64(c.A) * alphaScale),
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

// Palette defines all colors used for the scene.
type Palette struct {
	Sky       []color.RGBA
	Sun       []color.RGBA
	Ground    color.RGBA
	Mountains []color.RGBA // far to near
	Grid      color.RGBA
}

// PaletteSpec lets you drop in hex values (with optional alpha) to build a palette.
type PaletteSpec struct {
	Sky       []string
	Sun       []string
	Ground    string
	Mountains []string
	Grid      string
}

var defaultPaletteSpec = PaletteSpec{
	Sky: []string{
		"#200933", // background
		"#495495", // deep indigo/blue
		"#FC199A", // magenta
		"#FFCC00", // golden top
	},
	Sun: []string{
		"#FFFFFF", // hot center
		"#FFCC00", // bright rim
		"#FC199A", // outer glow
	},
	Ground: "#181120", // slightly deeper base
	Mountains: []string{
		"#0F0B1A", // far, cool shadow
		"#1E1436", // mid, indigo
		"#5B2E7E", // near, warmer lift
	},
	Grid: "#61E2FFB4", // cyan with alpha (0xB4)
}

func buildPalette(spec PaletteSpec) (Palette, error) {
	toRGBA := func(hexes []string) ([]color.RGBA, error) {
		out := make([]color.RGBA, len(hexes))
		for i, h := range hexes {
			c, err := parseHex(h)
			if err != nil {
				return nil, err
			}
			out[i] = c
		}
		return out, nil
	}

	sky, err := toRGBA(spec.Sky)
	if err != nil {
		return Palette{}, err
	}
	sun, err := toRGBA(spec.Sun)
	if err != nil {
		return Palette{}, err
	}
	mountains, err := toRGBA(spec.Mountains)
	if err != nil {
		return Palette{}, err
	}
	ground, err := parseHex(spec.Ground)
	if err != nil {
		return Palette{}, err
	}
	grid, err := parseHex(spec.Grid)
	if err != nil {
		return Palette{}, err
	}
	if len(mountains) < 3 {
		return Palette{}, fmt.Errorf("expected at least 3 mountain colors, got %d", len(mountains))
	}

	return Palette{
		Sky:       sky,
		Sun:       sun,
		Ground:    ground,
		Mountains: mountains,
		Grid:      grid,
	}, nil
}

func parseHex(s string) (color.RGBA, error) {
	trimmed := s
	if len(trimmed) > 0 && trimmed[0] == '#' {
		trimmed = trimmed[1:]
	}
	if len(trimmed) != 6 && len(trimmed) != 8 {
		return color.RGBA{}, fmt.Errorf("invalid hex color %q", s)
	}

	var a uint8
	if len(trimmed) == 6 {
		a = 255
	} else {
		alpha, err := hexPair(trimmed[6], trimmed[7])
		if err != nil {
			return color.RGBA{}, err
		}
		a = alpha
	}

	rr, err := hexPair(trimmed[0], trimmed[1])
	if err != nil {
		return color.RGBA{}, err
	}
	gg, err := hexPair(trimmed[2], trimmed[3])
	if err != nil {
		return color.RGBA{}, err
	}
	bb, err := hexPair(trimmed[4], trimmed[5])
	if err != nil {
		return color.RGBA{}, err
	}

	return color.RGBA{R: rr, G: gg, B: bb, A: a}, nil
}

func hexPair(a, b byte) (uint8, error) {
	v1, ok := fromHexChar(a)
	if !ok {
		return 0, fmt.Errorf("invalid hex digit %q", string(a))
	}
	v2, ok := fromHexChar(b)
	if !ok {
		return 0, fmt.Errorf("invalid hex digit %q", string(b))
	}
	return uint8(v1<<4 | v2), nil
}

func fromHexChar(c byte) (int, bool) {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0'), true
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10, true
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10, true
	default:
		return 0, false
	}
}

func main() {
	err := render()
	if err != nil {
		panic(err)
	}
}
