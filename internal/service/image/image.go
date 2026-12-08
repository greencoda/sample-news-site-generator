// Package image renders deterministic artwork. Raster images (PNG/JPEG) are
// category-specific illustrated scenes drawn with fogleman/gg (see scenes.go);
// SVG is a lightweight abstract gradient + shapes variant. The output is a pure function of (hue, seed), so every image URL
// always returns byte-identical content.
package image

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/greencoda/sample-news-site-generator/internal/service/rng"
)

// SVG artwork is the lightweight abstract variant; it is drawn on an 800x450 canvas.
const (
	svgWidth  = 800
	svgHeight = 450
)

type shape struct {
	circle  bool
	x, y    float64 // centre (circle) or top-left (rect), 0..1
	w, h    float64 // size relative to svgWidth (w) / svgHeight (h)
	r, g, b uint8
	alpha   float64
}

type spec struct {
	c1, c2 [3]uint8
	angle  float64
	shapes []shape
}

func newSpec(hue int, kind, seed string) spec {
	r := rng.New("img", kind, seed)

	h1 := float64((hue + r.Range(-25, 25) + 360) % 360)
	h2 := float64((hue + r.Range(25, 70)) % 360)

	s := spec{
		c1:    hsl(h1, 0.55+r.Float()*0.25, 0.32+r.Float()*0.15),
		c2:    hsl(h2, 0.55+r.Float()*0.25, 0.50+r.Float()*0.15),
		angle: r.Float() * math.Pi,
	}

	n := r.Range(5, 9)
	for i := 0; i < n; i++ {
		col := hsl(float64((hue+r.Range(-60, 120)+360)%360), 0.5+r.Float()*0.4, 0.45+r.Float()*0.35)
		sh := shape{
			circle: r.Chance(0.6),
			x:      r.Float(), y: r.Float(),
			w: 0.08 + r.Float()*0.28, h: 0.10 + r.Float()*0.35,
			r: col[0], g: col[1], b: col[2],
			alpha: 0.18 + r.Float()*0.45,
		}
		s.shapes = append(s.shapes, sh)
	}

	return s
}

// SVG renders the artwork as an SVG document.
func SVG(hue int, kind, seed string) []byte {
	s := newSpec(hue, kind, seed)

	dx, dy := math.Cos(s.angle), math.Sin(s.angle)

	var b strings.Builder

	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" role="img">`, svgWidth, svgHeight, svgWidth, svgHeight)
	fmt.Fprintf(&b, `<defs><linearGradient id="g" x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f">`, 0.5-dx/2, 0.5-dy/2, 0.5+dx/2, 0.5+dy/2)
	fmt.Fprintf(&b, `<stop offset="0" stop-color="#%02x%02x%02x"/><stop offset="1" stop-color="#%02x%02x%02x"/>`, s.c1[0], s.c1[1], s.c1[2], s.c2[0], s.c2[1], s.c2[2])
	b.WriteString(`</linearGradient></defs>`)
	fmt.Fprintf(&b, `<rect width="%d" height="%d" fill="url(#g)"/>`, svgWidth, svgHeight)

	for _, sh := range s.shapes {
		fill := fmt.Sprintf(`fill="#%02x%02x%02x" fill-opacity="%.2f"`, sh.r, sh.g, sh.b, sh.alpha)
		if sh.circle {
			fmt.Fprintf(&b, `<circle cx="%.0f" cy="%.0f" r="%.0f" %s/>`, sh.x*svgWidth, sh.y*svgHeight, sh.w*svgWidth/2, fill)
		} else {
			fmt.Fprintf(&b, `<rect x="%.0f" y="%.0f" width="%.0f" height="%.0f" rx="12" %s/>`, sh.x*svgWidth, sh.y*svgHeight, sh.w*svgWidth, sh.h*svgHeight, fill)
		}
	}

	b.WriteString(`</svg>`)

	return []byte(b.String())
}

func hsl(h, s, l float64) [3]uint8 {
	c := (1 - math.Abs(2*l-1)) * s
	hp := math.Mod(h, 360) / 60
	x := c * (1 - math.Abs(math.Mod(hp, 2)-1))

	var r, g, b float64

	switch {
	case hp < 1:
		r, g, b = c, x, 0
	case hp < 2:
		r, g, b = x, c, 0
	case hp < 3:
		r, g, b = 0, c, x
	case hp < 4:
		r, g, b = 0, x, c
	case hp < 5:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}

	m := l - c/2

	return [3]uint8{uint8((r + m) * 255), uint8((g + m) * 255), uint8((b + m) * 255)}
}

func rgba(c [3]uint8, a float64) color.Color { return rgbaA(c, a) }

func rgbaA(c [3]uint8, a float64) color.Color {
	return color.NRGBA{R: c[0], G: c[1], B: c[2], A: uint8(a * 255)}
}
