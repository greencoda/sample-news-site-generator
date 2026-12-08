package image

import (
	"bytes"
	"image/jpeg"
	"image/png"
	"io"
	"math"

	"github.com/fogleman/gg"

	stdimage "image"

	"github.com/greencoda/sample-news-site-generator/internal/service/rng"
)

// Raster canvas size (16:9).
const (
	Width  = 1200
	Height = 675
)

// Scenes. The ten news category keys select the matching illustration;
// "portrait" is used for avatars and "abstract" as the fallback.
const (
	SceneWorld      = "world"
	SceneLocal      = "local"
	SceneBusiness   = "business"
	SceneTechnology = "technology"
	SceneSports     = "sports"
	SceneCulture    = "culture"
	SceneHealth     = "health"
	SceneScience    = "science"
	SceneOpinion    = "opinion"
	SceneLifestyle  = "lifestyle"
	ScenePortrait   = "portrait"
	SceneAbstract   = "abstract"
)

// CategoryScenes lists the scenes that gallery images are drawn from.
var CategoryScenes = []string{
	SceneWorld, SceneLocal, SceneBusiness, SceneTechnology, SceneSports,
	SceneCulture, SceneHealth, SceneScience, SceneOpinion, SceneLifestyle,
}

// VariantCount is the number of different illustrations a scene has.
func VariantCount(scene string) int {
	if fns, ok := variants[scene]; ok {
		return len(fns)
	}

	return 1
}

// Spec identifies one image. Same Spec => byte-identical output.
type Spec struct {
	Scene string
	Hue   int    // site hue, 0..359
	Seed  string // makes every image of a scene different
}

// Encoders are variables so tests can exercise the (otherwise unreachable)
// encoding error paths.
var (
	pngEncode = func(w io.Writer, img stdimage.Image) error {
		enc := png.Encoder{CompressionLevel: png.BestSpeed}

		return enc.Encode(w, img)
	}
	jpegEncode = func(w io.Writer, img stdimage.Image) error {
		return jpeg.Encode(w, img, &jpeg.Options{Quality: 86})
	}
)

// PNG renders the scene as a PNG.
func PNG(s Spec) ([]byte, error) {
	var buf bytes.Buffer

	if err := pngEncode(&buf, render(s).Image()); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// JPEG renders the scene as a JPEG.
func JPEG(s Spec) ([]byte, error) {
	var buf bytes.Buffer

	if err := jpegEncode(&buf, render(s).Image()); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

type canvas struct {
	dc    *gg.Context
	r     *rng.Source
	hue   float64
	night bool
	w, h  float64
}

func newCanvasFor(s Spec) *canvas {
	c := &canvas{
		dc:  gg.NewContext(Width, Height),
		r:   rng.New("scene", s.Scene, s.Seed),
		hue: float64(s.Hue),
		w:   Width, h: Height,
	}
	c.night = c.r.Chance(0.45)

	return c
}

func render(s Spec) *gg.Context {
	c := newCanvasFor(s)

	if fns, ok := variants[s.Scene]; ok {
		fns[c.r.Intn(len(fns))](c)
	} else if s.Scene == ScenePortrait {
		c.portrait()
	} else {
		c.abstract()
	}

	c.vignette()

	return c.dc
}

// pop restores the transform saved by dc.Push(). gg's Pop deliberately keeps
// the clip mask, so it is reset explicitly (clips are never nested here).
func (c *canvas) pop() {
	c.dc.ResetClip()
	c.dc.Pop()
}

// ---- helpers ---------------------------------------------------------------

type rgb = [3]uint8

// p is a palette colour: the site hue shifted by dh with saturation s, lightness l.
func (c *canvas) p(dh, s, l float64) rgb { return hsl(c.hue+dh+360, s, l) }

func (c *canvas) set(col rgb, a float64) {
	c.dc.SetRGBA(float64(col[0])/255, float64(col[1])/255, float64(col[2])/255, a)
}

func (c *canvas) gradient(x0, y0, x1, y1 float64, c0, c1 rgb) gg.Gradient {
	g := gg.NewLinearGradient(x0, y0, x1, y1)
	g.AddColorStop(0, rgba(c0, 1))
	g.AddColorStop(1, rgba(c1, 1))

	return g
}

// fillBG paints a vertical gradient over the whole canvas.
func (c *canvas) fillBG(top, bottom rgb) {
	c.dc.SetFillStyle(c.gradient(0, 0, 0, c.h, top, bottom))
	c.dc.DrawRectangle(0, 0, c.w, c.h)
	c.dc.Fill()
}

func (c *canvas) vignette() {
	g := gg.NewRadialGradient(c.w/2, c.h/2, c.h*0.45, c.w/2, c.h/2, c.w*0.75)
	g.AddColorStop(0, rgbaA(rgb{0, 0, 0}, 0))
	g.AddColorStop(1, rgbaA(rgb{0, 0, 0}, 0.38))
	c.dc.SetFillStyle(g)
	c.dc.DrawRectangle(0, 0, c.w, c.h)
	c.dc.Fill()
}

func (c *canvas) rnd(lo, hi float64) float64 { return lo + c.r.Float()*(hi-lo) }

func (c *canvas) sky() {
	if c.night {
		c.fillBG(c.p(0, 0.5, 0.10), c.p(25, 0.45, 0.28))
		for i := 0; i < 70; i++ {
			c.set(rgb{255, 255, 255}, c.rnd(0.25, 0.9))
			c.dc.DrawCircle(c.rnd(0, c.w), c.rnd(0, c.h*0.6), c.rnd(0.8, 2.2))
			c.dc.Fill()
		}

		return
	}

	c.fillBG(c.p(-10, 0.65, 0.72), c.p(30, 0.75, 0.90))
}

// sun draws the sun or the moon with a soft glow.
func (c *canvas) sun(x, y, r float64) {
	g := gg.NewRadialGradient(x, y, r*0.6, x, y, r*3)
	glow := rgb{255, 240, 200}
	if c.night {
		glow = rgb{210, 225, 255}
	}

	g.AddColorStop(0, rgbaA(glow, 0.55))
	g.AddColorStop(1, rgbaA(glow, 0))
	c.dc.SetFillStyle(g)
	c.dc.DrawCircle(x, y, r*3)
	c.dc.Fill()
	c.set(glow, 1)
	c.dc.DrawCircle(x, y, r)
	c.dc.Fill()
}

// ---- world: a globe over a starfield ---------------------------------------

func (c *canvas) worldGlobe() {
	c.fillBG(c.p(0, 0.5, 0.06), c.p(20, 0.5, 0.18))

	for i := 0; i < 110; i++ {
		c.set(rgb{255, 255, 255}, c.rnd(0.2, 0.9))
		c.dc.DrawCircle(c.rnd(0, c.w), c.rnd(0, c.h), c.rnd(0.7, 2))
		c.dc.Fill()
	}

	cx, cy, R := c.w*c.rnd(0.4, 0.6), c.h*0.52, c.h*0.36

	glow := gg.NewRadialGradient(cx, cy, R*0.9, cx, cy, R*1.5)
	glow.AddColorStop(0, rgbaA(c.p(180, 0.8, 0.6), 0.45))
	glow.AddColorStop(1, rgbaA(c.p(180, 0.8, 0.6), 0))
	c.dc.SetFillStyle(glow)
	c.dc.DrawCircle(cx, cy, R*1.5)
	c.dc.Fill()

	ocean := gg.NewRadialGradient(cx-R*0.35, cy-R*0.4, R*0.1, cx, cy, R)
	ocean.AddColorStop(0, rgba(c.p(190, 0.7, 0.55), 1))
	ocean.AddColorStop(1, rgba(c.p(200, 0.75, 0.22), 1))
	c.dc.SetFillStyle(ocean)
	c.dc.DrawCircle(cx, cy, R)
	c.dc.Fill()

	c.dc.Push()
	c.dc.DrawCircle(cx, cy, R)
	c.dc.Clip()

	// continents: noisy blobs
	for i := 0; i < c.r.Range(5, 8); i++ {
		bx, by := cx+c.rnd(-R*0.9, R*0.9), cy+c.rnd(-R*0.8, R*0.8)
		br := c.rnd(R*0.15, R*0.38)
		c.set(c.p(80+c.rnd(-30, 30), 0.5, c.rnd(0.35, 0.5)), 0.95)

		pts := 14
		for k := 0; k <= pts; k++ {
			a := float64(k) / float64(pts) * 2 * math.Pi
			rad := br * c.rnd(0.55, 1.1)

			x, y := bx+math.Cos(a)*rad*1.3, by+math.Sin(a)*rad*0.8
			if k == 0 {
				c.dc.MoveTo(x, y)
			} else {
				c.dc.LineTo(x, y)
			}
		}

		c.dc.Fill()
	}

	// graticule
	c.dc.SetLineWidth(1.4)
	c.set(rgb{255, 255, 255}, 0.22)

	for i := 1; i < 6; i++ {
		f := float64(i) / 6
		c.dc.DrawEllipse(cx, cy, R*math.Abs(math.Cos(f*math.Pi/2+0.2)), R)
		c.dc.Stroke()

		y := cy - R + 2*R*f
		half := math.Sqrt(math.Max(R*R-(y-cy)*(y-cy), 0))
		c.dc.DrawLine(cx-half, y, cx+half, y)
		c.dc.Stroke()
	}

	shade := gg.NewRadialGradient(cx-R*0.4, cy-R*0.45, R*0.2, cx+R*0.2, cy+R*0.2, R*1.25)
	shade.AddColorStop(0, rgbaA(rgb{255, 255, 255}, 0.18))
	shade.AddColorStop(1, rgbaA(rgb{0, 0, 20}, 0.55))
	c.dc.SetFillStyle(shade)
	c.dc.DrawRectangle(0, 0, c.w, c.h)
	c.dc.Fill()
	c.pop()

	// orbit / flight arc
	c.dc.SetLineWidth(3)
	c.set(c.p(40, 0.9, 0.7), 0.8)
	c.dc.DrawEllipticalArc(cx, cy, R*1.35, R*0.45, math.Pi*0.1, math.Pi*0.85)
	c.dc.Stroke()
}

// ---- local: a city skyline -------------------------------------------------

func (c *canvas) localSkyline() {
	c.sky()
	c.sun(c.w*c.rnd(0.15, 0.85), c.h*c.rnd(0.15, 0.35), c.h*0.07)

	layers := []struct {
		light, minH, maxH float64
		windows           bool
	}{{0.34, 0.22, 0.5, false}, {0.2, 0.18, 0.62, true}}

	for li, layer := range layers {
		x := -20.0
		for x < c.w {
			bw := c.rnd(70, 150)
			bh := c.h * c.rnd(layer.minH, layer.maxH)
			top := c.h*0.9 - bh

			body := c.p(10*float64(li)+c.rnd(-10, 10), 0.28, layer.light)
			if !c.night {
				body = c.p(10*float64(li)+c.rnd(-10, 10), 0.3, layer.light+0.12)
			}

			c.set(body, 1)
			c.dc.DrawRectangle(x, top, bw, bh)
			c.dc.Fill()

			if c.r.Chance(0.3) { // antenna
				c.dc.SetLineWidth(3)
				c.dc.DrawLine(x+bw/2, top, x+bw/2, top-c.rnd(15, 45))
				c.dc.Stroke()
			}

			if layer.windows {
				for wy := top + 14; wy < c.h*0.9-14; wy += 22 {
					for wx := x + 12; wx < x+bw-16; wx += 20 {
						if c.r.Chance(0.5) {
							if c.night {
								c.set(rgb{255, 224, 140}, 0.9)
							} else {
								c.set(rgb{255, 255, 255}, 0.55)
							}
						} else {
							c.set(rgb{0, 0, 0}, 0.25)
						}

						c.dc.DrawRectangle(wx, wy, 9, 12)
						c.dc.Fill()
					}
				}
			}

			x += bw + c.rnd(-4, 10)
		}
	}

	c.set(c.p(0, 0.15, 0.12), 1)
	c.dc.DrawRectangle(0, c.h*0.9, c.w, c.h*0.1)
	c.dc.Fill()
	c.set(rgb{255, 255, 255}, 0.5)

	for x := 0.0; x < c.w; x += 90 {
		c.dc.DrawRectangle(x, c.h*0.95, 46, 5)
		c.dc.Fill()
	}
}

// ---- business: a growing bar chart ----------------------------------------

func (c *canvas) businessBars() {
	c.fillBG(c.p(0, 0.45, 0.14), c.p(15, 0.45, 0.24))

	left, right, top, bottom := c.w*0.1, c.w*0.9, c.h*0.14, c.h*0.84

	c.dc.SetLineWidth(1.5)

	for i := 0; i <= 5; i++ {
		y := bottom - (bottom-top)*float64(i)/5
		c.set(rgb{255, 255, 255}, 0.14)
		c.dc.DrawLine(left, y, right, y)
		c.dc.Stroke()
	}

	n := c.r.Range(8, 12)
	bw := (right - left) / float64(n)
	up := c.r.Chance(0.75)
	pts := make([][2]float64, n)

	for i := 0; i < n; i++ {
		f := float64(i) / float64(n-1)
		if !up {
			f = 1 - f
		}

		val := math.Min(0.95, math.Max(0.12, 0.18+0.65*f+c.rnd(-0.14, 0.14)))
		x, hgt := left+float64(i)*bw+bw*0.16, (bottom-top)*val

		g := c.gradient(0, bottom-hgt, 0, bottom, c.p(0, 0.75, 0.62), c.p(0, 0.75, 0.38))
		c.dc.SetFillStyle(g)
		c.dc.DrawRoundedRectangle(x, bottom-hgt, bw*0.68, hgt, 5)
		c.dc.Fill()

		pts[i] = [2]float64{x + bw*0.34, bottom - hgt - 14 - c.rnd(0, 30)}
	}

	c.dc.SetLineWidth(5)
	c.set(c.p(150, 0.9, 0.65), 0.95)

	for i, pt := range pts {
		if i == 0 {
			c.dc.MoveTo(pt[0], pt[1])
		} else {
			c.dc.LineTo(pt[0], pt[1])
		}
	}

	c.dc.Stroke()

	for _, pt := range pts {
		c.set(rgb{255, 255, 255}, 1)
		c.dc.DrawCircle(pt[0], pt[1], 7)
		c.dc.Fill()
	}
}

// ---- technology: a circuit board ------------------------------------------

func (c *canvas) technologyCircuit() {
	c.fillBG(c.p(40, 0.5, 0.08), c.p(40, 0.6, 0.16))

	const step = 30.0

	cx, cy, size := c.w/2, c.h/2, c.h*0.2
	dirs := [][2]float64{{1, 0}, {0, 1}, {-1, 0}, {0, -1}, {1, 1}, {-1, 1}, {1, -1}, {-1, -1}}

	c.dc.SetLineWidth(3)
	c.dc.SetLineCap(gg.LineCapRound)

	for i := 0; i < 34; i++ {
		x, y := math.Round(c.rnd(0, c.w)/step)*step, math.Round(c.rnd(0, c.h)/step)*step
		c.set(c.p(c.rnd(-15, 25), 0.85, c.rnd(0.5, 0.68)), 0.85)
		c.dc.MoveTo(x, y)

		for k := 0; k < c.r.Range(3, 6); k++ {
			d := dirs[c.r.Intn(len(dirs))]
			l := step * float64(c.r.Range(1, 4))
			x, y = x+d[0]*l, y+d[1]*l
			c.dc.LineTo(x, y)
		}

		c.dc.Stroke()
		c.dc.DrawCircle(x, y, 7)
		c.dc.Stroke()
		c.dc.DrawCircle(x, y, 2.5)
		c.dc.Fill()
	}

	// the chip
	glow := gg.NewRadialGradient(cx, cy, size*0.5, cx, cy, size*2.4)
	glow.AddColorStop(0, rgbaA(c.p(0, 0.9, 0.55), 0.4))
	glow.AddColorStop(1, rgbaA(c.p(0, 0.9, 0.55), 0))
	c.dc.SetFillStyle(glow)
	c.dc.DrawCircle(cx, cy, size*2.4)
	c.dc.Fill()

	c.set(c.p(0, 0.2, 0.55), 1)

	for i := -3; i <= 3; i++ {
		o := float64(i) * size / 3.4
		c.dc.DrawRectangle(cx+o-4, cy-size-26, 8, 26)
		c.dc.DrawRectangle(cx+o-4, cy+size, 8, 26)
		c.dc.DrawRectangle(cx-size-26, cy+o-4, 26, 8)
		c.dc.DrawRectangle(cx+size, cy+o-4, 26, 8)
		c.dc.Fill()
	}

	c.dc.SetFillStyle(c.gradient(cx-size, cy-size, cx+size, cy+size, c.p(0, 0.3, 0.28), c.p(0, 0.35, 0.12)))
	c.dc.DrawRoundedRectangle(cx-size, cy-size, size*2, size*2, 14)
	c.dc.Fill()
	c.set(c.p(0, 0.9, 0.62), 1)
	c.dc.SetLineWidth(4)
	c.dc.DrawRoundedRectangle(cx-size*0.55, cy-size*0.55, size*1.1, size*1.1, 8)
	c.dc.Stroke()
	c.dc.DrawCircle(cx, cy, size*0.18)
	c.dc.Fill()
}

// ---- sports: a pitch with a ball ------------------------------------------

func (c *canvas) sportsPitch() {
	grass1, grass2 := c.p(110-c.hue, 0.55, 0.34), c.p(110-c.hue, 0.55, 0.30)
	stripes := 12

	for i := 0; i < stripes; i++ {
		if i%2 == 0 {
			c.set(grass1, 1)
		} else {
			c.set(grass2, 1)
		}

		c.dc.DrawRectangle(c.w/float64(stripes)*float64(i), 0, c.w/float64(stripes)+1, c.h)
		c.dc.Fill()
	}

	m := c.h * 0.08
	c.dc.SetLineWidth(5)
	c.set(rgb{255, 255, 255}, 0.85)
	c.dc.DrawRectangle(m, m, c.w-2*m, c.h-2*m)
	c.dc.Stroke()
	c.dc.DrawLine(c.w/2, m, c.w/2, c.h-m)
	c.dc.Stroke()
	c.dc.DrawCircle(c.w/2, c.h/2, c.h*0.17)
	c.dc.Stroke()
	c.dc.DrawRectangle(m, c.h*0.27, c.w*0.14, c.h*0.46)
	c.dc.Stroke()
	c.dc.DrawRectangle(c.w-m-c.w*0.14, c.h*0.27, c.w*0.14, c.h*0.46)
	c.dc.Stroke()

	// motion arc and the ball
	bx, by, br := c.w*c.rnd(0.35, 0.7), c.h*c.rnd(0.4, 0.62), c.h*0.075
	c.dc.SetLineWidth(6)
	c.dc.SetDash(14, 12)
	c.set(rgb{255, 255, 255}, 0.7)
	c.dc.MoveTo(c.w*0.1, c.h*0.85)
	c.dc.QuadraticTo(c.w*0.3, c.h*0.1, bx-br, by)
	c.dc.Stroke()
	c.dc.SetDash()

	c.set(rgb{0, 0, 0}, 0.3)
	c.dc.DrawEllipse(bx+br*0.3, by+br*1.15, br*1.2, br*0.35)
	c.dc.Fill()

	ball := gg.NewRadialGradient(bx-br*0.3, by-br*0.3, br*0.1, bx, by, br)
	ball.AddColorStop(0, rgba(rgb{255, 255, 255}, 1))
	ball.AddColorStop(1, rgba(rgb{205, 205, 205}, 1))
	c.dc.SetFillStyle(ball)
	c.dc.DrawCircle(bx, by, br)
	c.dc.Fill()
	c.set(rgb{30, 30, 30}, 1)

	for i := 0; i < 5; i++ {
		a := float64(i)*2*math.Pi/5 + 0.3
		c.dc.DrawRegularPolygon(5, bx+math.Cos(a)*br*0.62, by+math.Sin(a)*br*0.62, br*0.2, a)
		c.dc.Fill()
	}

	c.dc.DrawRegularPolygon(5, bx, by, br*0.28, -math.Pi/2)
	c.dc.Fill()

	// floodlight glows
	for _, x := range []float64{0, c.w} {
		g := gg.NewRadialGradient(x, 0, 0, x, 0, c.h*0.9)
		g.AddColorStop(0, rgbaA(rgb{255, 255, 235}, 0.55))
		g.AddColorStop(1, rgbaA(rgb{255, 255, 235}, 0))
		c.dc.SetFillStyle(g)
		c.dc.DrawRectangle(0, 0, c.w, c.h)
		c.dc.Fill()
	}
}

// ---- culture: a stage with curtains and a spotlight -----------------------

func (c *canvas) cultureStage() {
	c.fillBG(c.p(0, 0.3, 0.07), c.p(0, 0.35, 0.16))

	// spotlight cone
	cx := c.w * c.rnd(0.4, 0.6)
	g := gg.NewLinearGradient(0, 0, 0, c.h*0.85)
	g.AddColorStop(0, rgbaA(rgb{255, 245, 210}, 0.75))
	g.AddColorStop(1, rgbaA(rgb{255, 245, 210}, 0.08))
	c.dc.SetFillStyle(g)
	c.dc.MoveTo(cx-18, 0)
	c.dc.LineTo(cx+18, 0)
	c.dc.LineTo(cx+c.w*0.2, c.h*0.85)
	c.dc.LineTo(cx-c.w*0.2, c.h*0.85)
	c.dc.ClosePath()
	c.dc.Fill()

	// floor
	c.set(c.p(20, 0.3, 0.2), 1)
	c.dc.DrawRectangle(0, c.h*0.82, c.w, c.h*0.18)
	c.dc.Fill()
	c.set(rgb{255, 245, 210}, 0.5)
	c.dc.DrawEllipse(cx, c.h*0.85, c.w*0.2, c.h*0.045)
	c.dc.Fill()

	// curtains
	curtain := c.p(c.rnd(-20, 20), 0.75, 0.3)
	folds := 7

	for side := 0; side < 2; side++ {
		width := c.w * 0.27

		x0 := 0.0
		if side == 1 {
			x0 = c.w - width
		}

		for i := 0; i < folds; i++ {
			fw := width / float64(folds)

			shade := 0.78 + 0.4*math.Abs(math.Sin(float64(i)*1.1+float64(side)))
			c.set(rgb{uint8(float64(curtain[0]) * shade), uint8(float64(curtain[1]) * shade), uint8(float64(curtain[2]) * shade)}, 1)
			c.dc.DrawRectangle(x0+float64(i)*fw, 0, fw+1, c.h*0.84)
			c.dc.Fill()
		}
	}

	c.set(curtain, 1)
	c.dc.DrawRectangle(0, 0, c.w, c.h*0.09) // valance
	c.dc.Fill()

	// a performer's silhouette
	c.set(rgb{10, 8, 14}, 1)
	c.dc.DrawCircle(cx, c.h*0.52, c.h*0.05)
	c.dc.Fill()
	c.dc.DrawRoundedRectangle(cx-c.h*0.05, c.h*0.58, c.h*0.1, c.h*0.26, 14)
	c.dc.Fill()
}

// ---- health: a heartbeat line and a cross ----------------------------------

func (c *canvas) healthECG() {
	c.fillBG(c.p(170, 0.5, 0.88), c.p(190, 0.55, 0.72))

	for i := 0; i < 12; i++ {
		c.set(rgb{255, 255, 255}, c.rnd(0.15, 0.4))
		c.dc.DrawCircle(c.rnd(0, c.w), c.rnd(0, c.h), c.rnd(12, 60))
		c.dc.Fill()
	}

	cx, cy, r := c.w*c.rnd(0.3, 0.7), c.h*0.36, c.h*0.2
	c.set(c.p(-170, 0.7, 0.5), 1)
	c.dc.DrawCircle(cx, cy, r)
	c.dc.Fill()
	c.set(rgb{255, 255, 255}, 1)
	c.dc.DrawRoundedRectangle(cx-r*0.18, cy-r*0.6, r*0.36, r*1.2, 8)
	c.dc.DrawRoundedRectangle(cx-r*0.6, cy-r*0.18, r*1.2, r*0.36, 8)
	c.dc.Fill()

	// ECG
	y := c.h * 0.74
	c.dc.SetLineWidth(6)
	c.dc.SetLineCap(gg.LineCapRound)
	c.dc.SetLineJoin(gg.LineJoinRound)
	c.set(c.p(-170, 0.75, 0.42), 1)
	c.dc.MoveTo(0, y)

	x := 0.0
	for x < c.w {
		seg := c.rnd(90, 150)
		c.dc.LineTo(x+seg*0.35, y)
		c.dc.LineTo(x+seg*0.42, y-c.rnd(10, 22))
		c.dc.LineTo(x+seg*0.5, y+c.rnd(30, 50))
		c.dc.LineTo(x+seg*0.58, y-c.rnd(110, 170))
		c.dc.LineTo(x+seg*0.68, y+c.rnd(40, 70))
		c.dc.LineTo(x+seg*0.76, y)
		c.dc.LineTo(x+seg, y)
		x += seg
	}

	c.dc.Stroke()
}

// ---- science: an atom ------------------------------------------------------

func (c *canvas) scienceAtom() {
	c.fillBG(c.p(10, 0.5, 0.07), c.p(10, 0.55, 0.17))

	cx, cy := c.w/2, c.h/2
	glow := gg.NewRadialGradient(cx, cy, 10, cx, cy, c.h*0.6)
	glow.AddColorStop(0, rgbaA(c.p(150, 0.9, 0.6), 0.5))
	glow.AddColorStop(1, rgbaA(c.p(150, 0.9, 0.6), 0))
	c.dc.SetFillStyle(glow)
	c.dc.DrawCircle(cx, cy, c.h*0.6)
	c.dc.Fill()

	tilt := c.rnd(0, math.Pi)

	for i := 0; i < 3; i++ {
		c.dc.Push()
		c.dc.RotateAbout(tilt+float64(i)*math.Pi/3, cx, cy)
		c.dc.SetLineWidth(3.5)
		c.set(c.p(150, 0.8, 0.7), 0.85)
		c.dc.DrawEllipse(cx, cy, c.h*0.46, c.h*0.17)
		c.dc.Stroke()

		a := c.rnd(0, 2*math.Pi)
		c.set(rgb{255, 255, 255}, 1)
		c.dc.DrawCircle(cx+math.Cos(a)*c.h*0.46, cy+math.Sin(a)*c.h*0.17, 11)
		c.dc.Fill()
		c.pop()
	}

	for i := 0; i < 9; i++ {
		a, d := c.rnd(0, 2*math.Pi), c.rnd(0, c.h*0.07)
		if i%2 == 0 {
			c.set(c.p(-120, 0.85, 0.6), 1)
		} else {
			c.set(c.p(40, 0.85, 0.62), 1)
		}

		c.dc.DrawCircle(cx+math.Cos(a)*d, cy+math.Sin(a)*d, c.h*0.036)
		c.dc.Fill()
	}
}

// ---- opinion: speech bubbles -----------------------------------------------

func (c *canvas) opinionBubbles() {
	c.fillBG(c.p(0, 0.55, 0.9), c.p(30, 0.6, 0.78))

	n := c.r.Range(3, 4)
	for i := 0; i < n; i++ {
		bw, bh := c.rnd(c.w*0.28, c.w*0.4), c.rnd(c.h*0.22, c.h*0.32)
		x := c.w*0.06 + (c.w*0.88-bw)*float64(i)/float64(n-1) + c.rnd(-30, 30)
		y := c.h*0.1 + (c.h*0.8-bh)*c.rnd(0, 1)
		col := c.p(c.rnd(-40, 160), 0.65, c.rnd(0.45, 0.65))
		right := c.r.Chance(0.5)

		c.set(rgb{0, 0, 0}, 0.12)
		c.dc.DrawRoundedRectangle(x+8, y+10, bw, bh, 26)
		c.dc.Fill()
		c.set(col, 1)
		c.dc.DrawRoundedRectangle(x, y, bw, bh, 26)
		c.dc.Fill()

		tx := x + bw*0.2
		dir := 1.0

		if right {
			tx, dir = x+bw*0.8, -1
		}

		c.dc.MoveTo(tx, y+bh-2)
		c.dc.LineTo(tx+dir*40, y+bh-2)
		c.dc.LineTo(tx+dir*8, y+bh+34)
		c.dc.ClosePath()
		c.dc.Fill()

		c.set(rgb{255, 255, 255}, 0.85)

		for l := 0; l < 3; l++ {
			lw := bw * c.rnd(0.45, 0.78)
			if l == 2 {
				lw *= 0.6
			}

			c.dc.DrawRoundedRectangle(x+bw*0.1, y+bh*(0.24+0.22*float64(l)), lw, 9, 4.5)
			c.dc.Fill()
		}
	}
}

// ---- lifestyle: sunny hills with trees ------------------------------------

func (c *canvas) lifestyleHills() {
	c.fillBG(c.p(20, 0.75, 0.8), c.p(45, 0.85, 0.92))
	c.sun(c.w*c.rnd(0.2, 0.8), c.h*c.rnd(0.16, 0.3), c.h*0.09)

	for layer := 0; layer < 3; layer++ {
		base := c.h * (0.5 + 0.13*float64(layer))
		amp := c.rnd(30, 70)
		freq, phase := c.rnd(0.003, 0.007), c.rnd(0, 6)

		c.set(c.p(80-c.hue+float64(layer)*8, 0.5, 0.5-0.12*float64(layer)), 1)
		c.dc.MoveTo(0, c.h)

		for x := 0.0; x <= c.w; x += 8 {
			c.dc.LineTo(x, base+math.Sin(x*freq+phase)*amp)
		}

		c.dc.LineTo(c.w, c.h)
		c.dc.ClosePath()
		c.dc.Fill()

		for t := 0; t < 4; t++ {
			tx := c.rnd(40, c.w-40)
			ty := base + math.Sin(tx*freq+phase)*amp + 6
			th := c.rnd(40, 80) * (0.7 + 0.2*float64(layer))

			c.set(rgb{90, 60, 40}, 1)
			c.dc.DrawRectangle(tx-4, ty-th*0.35, 8, th*0.4)
			c.dc.Fill()
			c.set(c.p(80-c.hue+float64(layer)*8, 0.55, 0.3-0.06*float64(layer)), 1)
			c.dc.DrawCircle(tx, ty-th*0.6, th*0.38)
			c.dc.Fill()
		}
	}
}

// ---- portrait: avatar -------------------------------------------------------

func (c *canvas) portrait() {
	c.fillBG(c.p(c.rnd(-30, 30), 0.5, 0.6), c.p(c.rnd(30, 90), 0.55, 0.42))

	skin := rng.Pick(c.r, []rgb{{244, 214, 190}, {232, 190, 160}, {198, 146, 108}, {150, 100, 70}, {104, 70, 50}})
	hair := rng.Pick(c.r, []rgb{{35, 28, 25}, {80, 55, 35}, {150, 110, 60}, {190, 190, 190}, {120, 40, 30}})
	shirt := c.p(c.rnd(0, 360), 0.55, c.rnd(0.35, 0.55))
	cx := c.w / 2

	if c.r.Chance(0.4) { // long hair behind the head and shoulders
		c.set(hair, 1)
		c.dc.DrawRoundedRectangle(cx-c.h*0.26, c.h*0.2, c.h*0.52, c.h*0.62, c.h*0.2)
		c.dc.Fill()
	}

	c.set(shirt, 1)
	c.dc.DrawEllipse(cx, c.h*1.02, c.w*0.3, c.h*0.4)
	c.dc.Fill()
	c.set(rgb{255, 255, 255}, 0.9) // collar
	c.dc.MoveTo(cx-c.h*0.1, c.h*0.68)
	c.dc.LineTo(cx, c.h*0.8)
	c.dc.LineTo(cx+c.h*0.1, c.h*0.68)
	c.dc.ClosePath()
	c.dc.Fill()
	c.set(skin, 1)
	c.dc.DrawRectangle(cx-c.h*0.07, c.h*0.5, c.h*0.14, c.h*0.2)
	c.dc.Fill()

	c.set(hair, 1)
	c.dc.DrawEllipse(cx, c.h*0.4, c.h*0.235, c.h*0.27)
	c.dc.Fill()
	c.set(skin, 1)
	c.dc.DrawEllipse(cx, c.h*0.43, c.h*0.2, c.h*0.245)
	c.dc.Fill()
	c.set(hair, 1)
	c.dc.DrawEllipticalArc(cx, c.h*0.36, c.h*0.21, c.h*0.19, math.Pi, 2*math.Pi)
	c.dc.Fill()

	c.set(rgb{40, 30, 30}, 1)
	c.dc.DrawCircle(cx-c.h*0.075, c.h*0.43, c.h*0.015)
	c.dc.DrawCircle(cx+c.h*0.075, c.h*0.43, c.h*0.015)
	c.dc.Fill()
	c.dc.SetLineWidth(4)
	c.dc.DrawArc(cx, c.h*0.48, c.h*0.06, math.Pi*0.15, math.Pi*0.85)
	c.dc.Stroke()

	if c.r.Chance(0.4) { // glasses
		c.set(rgb{30, 30, 40}, 1)
		c.dc.SetLineWidth(5)
		c.dc.DrawCircle(cx-c.h*0.075, c.h*0.43, c.h*0.045)
		c.dc.DrawCircle(cx+c.h*0.075, c.h*0.43, c.h*0.045)
		c.dc.Stroke()
		c.dc.DrawLine(cx-c.h*0.03, c.h*0.43, cx+c.h*0.03, c.h*0.43)
		c.dc.Stroke()
	}

	if c.r.Chance(0.25) { // a beard
		c.set(hair, 0.9)
		c.dc.DrawEllipticalArc(cx, c.h*0.5, c.h*0.17, c.h*0.16, 0.1, math.Pi-0.1)
		c.dc.Fill()
	}
}

// ---- abstract: fallback ----------------------------------------------------

func (c *canvas) abstract() {
	c.dc.SetFillStyle(c.gradient(0, 0, c.w, c.h, c.p(c.rnd(-25, 25), 0.65, 0.38), c.p(c.rnd(25, 70), 0.65, 0.55)))
	c.dc.DrawRectangle(0, 0, c.w, c.h)
	c.dc.Fill()

	for i := 0; i < c.r.Range(6, 10); i++ {
		c.set(c.p(c.rnd(-60, 120), 0.7, c.rnd(0.5, 0.75)), c.rnd(0.2, 0.5))
		c.dc.DrawCircle(c.rnd(0, c.w), c.rnd(0, c.h), c.rnd(40, 200))
		c.dc.Fill()
	}
}
