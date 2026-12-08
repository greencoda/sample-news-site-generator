package image

import (
	"math"

	"github.com/fogleman/gg"
)

// Each of these categories has several illustrations; the seed picks one, so
// articles of the same section on the same site do not all look alike.

// variants is the table of illustrations per scene; the seed picks one.
var variants = map[string][]func(*canvas){
	SceneWorld:      {(*canvas).worldGlobe, (*canvas).worldMap},
	SceneLocal:      {(*canvas).localSkyline, (*canvas).localStreet, (*canvas).localTownHall},
	SceneBusiness:   {(*canvas).businessBars, (*canvas).businessDonut, (*canvas).businessCandles, (*canvas).businessCoins},
	SceneTechnology: {(*canvas).technologyCircuit, (*canvas).technologyRacks, (*canvas).technologyLaptop, (*canvas).technologyNetwork},
	SceneSports:     {(*canvas).sportsPitch, (*canvas).sportsTrack, (*canvas).sportsCourt, (*canvas).sportsTrophy},
	SceneCulture:    {(*canvas).cultureStage, (*canvas).cultureVinyl, (*canvas).cultureGallery},
	SceneHealth:     {(*canvas).healthECG, (*canvas).healthPills},
	SceneScience:    {(*canvas).scienceAtom, (*canvas).scienceMolecule, (*canvas).scienceDNA, (*canvas).scienceLab},
	SceneOpinion:    {(*canvas).opinionBubbles, (*canvas).opinionQuote, (*canvas).opinionMegaphone},
	SceneLifestyle:  {(*canvas).lifestyleHills, (*canvas).lifestyleCoffee, (*canvas).lifestyleMountains},
}

// ---- science ----------------------------------------------------------------

func (c *canvas) scienceMolecule() {
	c.fillBG(c.p(200, 0.5, 0.08), c.p(220, 0.5, 0.2))

	n := c.r.Range(7, 11)
	cx, cy := c.w/2, c.h/2
	pts := make([][2]float64, n)

	for i := range pts {
		pts[i] = [2]float64{cx + c.rnd(-c.w*0.3, c.w*0.3), cy + c.rnd(-c.h*0.32, c.h*0.32)}
	}

	c.dc.SetLineWidth(9)
	c.dc.SetLineCap(gg.LineCapRound)
	c.set(rgb{255, 255, 255}, 0.55)

	for i := 1; i < n; i++ {
		best, bd := 0, math.MaxFloat64

		for j := 0; j < i; j++ {
			if d := math.Hypot(pts[i][0]-pts[j][0], pts[i][1]-pts[j][1]); d < bd {
				best, bd = j, d
			}
		}

		c.dc.DrawLine(pts[i][0], pts[i][1], pts[best][0], pts[best][1])
		c.dc.Stroke()
	}

	hues := []float64{0, 120, 210, 300}

	for _, pt := range pts {
		r := c.rnd(20, 44)
		col := c.p(hues[c.r.Intn(len(hues))], 0.75, 0.55)

		g := gg.NewRadialGradient(pt[0]-r*0.3, pt[1]-r*0.3, r*0.1, pt[0], pt[1], r)
		g.AddColorStop(0, rgba(rgb{255, 255, 255}, 1))
		g.AddColorStop(0.35, rgba(col, 1))
		g.AddColorStop(1, rgba(c.p(0, 0.6, 0.25), 1))
		c.dc.SetFillStyle(g)
		c.dc.DrawCircle(pt[0], pt[1], r)
		c.dc.Fill()
	}
}

func (c *canvas) scienceDNA() {
	c.fillBG(c.p(260, 0.5, 0.08), c.p(280, 0.5, 0.2))

	c.dc.Push()
	c.dc.RotateAbout(c.rnd(-0.35, 0.35), c.w/2, c.h/2)

	amp, freq, phase, cy := c.h*0.2, c.rnd(0.008, 0.013), c.rnd(0, 6), c.h/2
	a, b := c.p(0, 0.85, 0.62), c.p(150, 0.85, 0.6)

	for x := -100.0; x < c.w+100; x += 26 {
		y1 := cy + math.Sin(x*freq+phase)*amp
		y2 := cy - math.Sin(x*freq+phase)*amp

		c.dc.SetLineWidth(4)
		c.set(rgb{255, 255, 255}, 0.35)
		c.dc.DrawLine(x, y1, x, y2)
		c.dc.Stroke()
	}

	for x := -100.0; x < c.w+100; x += 6 {
		s := math.Sin(x*freq + phase)
		depth := 0.55 + 0.45*math.Cos(x*freq+phase)

		c.set(a, depth)
		c.dc.DrawCircle(x, cy+s*amp, 6+3*depth)
		c.dc.Fill()
		c.set(b, 1.1-depth)
		c.dc.DrawCircle(x, cy-s*amp, 6+3*(1-depth))
		c.dc.Fill()
	}

	c.pop()
}

// ---- business ---------------------------------------------------------------

func (c *canvas) businessDonut() {
	c.fillBG(c.p(0, 0.45, 0.13), c.p(20, 0.45, 0.23))

	cx, cy, R := c.w*0.36, c.h/2, c.h*0.3
	segs := c.r.Range(4, 6)
	weights := make([]float64, segs)
	total := 0.0

	for i := range weights {
		weights[i] = c.rnd(1, 4)
		total += weights[i]
	}

	angle := -math.Pi / 2
	c.dc.SetLineWidth(R * 0.5)
	c.dc.SetLineCap(gg.LineCapButt)

	for i, w := range weights {
		sweep := w / total * 2 * math.Pi
		c.set(c.p(float64(i)*360/float64(segs), 0.7, 0.55), 1)
		c.dc.DrawArc(cx, cy, R, angle+0.02, angle+sweep-0.02)
		c.dc.Stroke()

		// legend row
		y := c.h*0.24 + float64(i)*c.h*0.1
		c.dc.DrawRoundedRectangle(c.w*0.64, y, 34, 34, 8)
		c.dc.Fill()
		c.set(rgb{255, 255, 255}, 0.75)
		c.dc.DrawRoundedRectangle(c.w*0.64+52, y+6, c.w*0.2*(0.5+0.5*w/4), 10, 5)
		c.dc.Fill()
		c.set(rgb{255, 255, 255}, 0.35)
		c.dc.DrawRoundedRectangle(c.w*0.64+52, y+22, c.w*0.12, 8, 4)
		c.dc.Fill()

		angle += sweep
	}
}

func (c *canvas) businessCandles() {
	c.fillBG(c.p(0, 0.35, 0.09), c.p(0, 0.35, 0.17))

	left, right, top, bottom := c.w*0.06, c.w*0.94, c.h*0.1, c.h*0.9

	c.dc.SetLineWidth(1.5)

	for i := 0; i <= 6; i++ {
		y := top + (bottom-top)*float64(i)/6
		c.set(rgb{255, 255, 255}, 0.1)
		c.dc.DrawLine(left, y, right, y)
		c.dc.Stroke()
	}

	n := 26
	step := (right - left) / float64(n)
	price := c.rnd(0.3, 0.7)
	up, down := rgb{46, 190, 120}, rgb{225, 70, 80}

	for i := 0; i < n; i++ {
		open := price
		price = math.Min(0.92, math.Max(0.08, price+c.rnd(-0.1, 0.11)))
		hi, lo := math.Max(open, price)+c.rnd(0.01, 0.05), math.Min(open, price)-c.rnd(0.01, 0.05)

		y := func(v float64) float64 { return bottom - (bottom-top)*v }
		x := left + float64(i)*step + step/2

		col := up
		if price < open {
			col = down
		}

		c.set(col, 1)
		c.dc.SetLineWidth(3)
		c.dc.DrawLine(x, y(hi), x, y(lo))
		c.dc.Stroke()

		bodyTop, bodyH := y(math.Max(open, price)), math.Max(math.Abs(y(open)-y(price)), 4)
		c.dc.DrawRectangle(x-step*0.3, bodyTop, step*0.6, bodyH)
		c.dc.Fill()
	}
}

// ---- sports -----------------------------------------------------------------

func (c *canvas) sportsTrack() {
	c.set(c.p(110-c.hue, 0.5, 0.3), 1)
	c.dc.DrawRectangle(0, 0, c.w, c.h)
	c.dc.Fill()

	lanes := 6
	x, y, w, h := c.w*0.06, c.h*0.12, c.w*0.88, c.h*0.76
	laneW := c.h * 0.042
	clay := rgb{196, 84, 56}

	c.set(clay, 1)
	c.dc.DrawRoundedRectangle(x, y, w, h, h/2)
	c.dc.Fill()

	c.dc.SetLineWidth(3)
	c.set(rgb{255, 255, 255}, 0.9)

	for i := 0; i <= lanes; i++ {
		o := float64(i) * laneW
		c.dc.DrawRoundedRectangle(x+o, y+o, w-2*o, h-2*o, (h-2*o)/2)
		c.dc.Stroke()
	}

	o := float64(lanes) * laneW
	c.set(c.p(110-c.hue, 0.55, 0.36), 1)
	c.dc.DrawRoundedRectangle(x+o, y+o, w-2*o, h-2*o, (h-2*o)/2)
	c.dc.Fill()
	c.set(rgb{255, 255, 255}, 0.7)
	c.dc.DrawRectangle(x+w*0.3, y+h*0.35, w*0.4, h*0.3)
	c.dc.Stroke()

	// runners
	for i := 0; i < 5; i++ {
		lane := float64(c.r.Intn(lanes))
		px, py := x+w*c.rnd(0.12, 0.88), y+lane*laneW+laneW/2
		c.set(rgb{0, 0, 0}, 0.25)
		c.dc.DrawCircle(px+3, py+4, laneW*0.32)
		c.dc.Fill()
		c.set(c.p(c.rnd(0, 360), 0.8, 0.6), 1)
		c.dc.DrawCircle(px, py, laneW*0.32)
		c.dc.Fill()
	}
}

func (c *canvas) sportsCourt() {
	c.dc.SetFillStyle(c.gradient(0, 0, c.w, c.h, rgb{205, 150, 92}, rgb{176, 120, 70}))
	c.dc.DrawRectangle(0, 0, c.w, c.h)
	c.dc.Fill()

	for x := 0.0; x < c.w; x += 38 {
		c.set(rgb{0, 0, 0}, 0.05)
		c.dc.DrawRectangle(x, 0, 19, c.h)
		c.dc.Fill()
	}

	m := c.h * 0.07
	paint := c.p(0, 0.6, 0.45)

	c.set(paint, 0.9)
	c.dc.DrawRectangle(m, c.h*0.36, c.w*0.19, c.h*0.28)
	c.dc.DrawRectangle(c.w-m-c.w*0.19, c.h*0.36, c.w*0.19, c.h*0.28)
	c.dc.Fill()

	c.dc.SetLineWidth(5)
	c.set(rgb{255, 255, 255}, 0.92)
	c.dc.DrawRectangle(m, m, c.w-2*m, c.h-2*m)
	c.dc.Stroke()
	c.dc.DrawLine(c.w/2, m, c.w/2, c.h-m)
	c.dc.Stroke()
	c.dc.DrawCircle(c.w/2, c.h/2, c.h*0.14)
	c.dc.Stroke()
	c.dc.DrawArc(m+c.w*0.19, c.h/2, c.h*0.14, -math.Pi/2, math.Pi/2)
	c.dc.Stroke()
	c.dc.DrawArc(c.w-m-c.w*0.19, c.h/2, c.h*0.14, math.Pi/2, math.Pi*1.5)
	c.dc.Stroke()
	c.dc.DrawArc(m, c.h/2, c.h*0.42, -math.Pi/2.4, math.Pi/2.4)
	c.dc.Stroke()
	c.dc.DrawArc(c.w-m, c.h/2, c.h*0.42, math.Pi-math.Pi/2.4, math.Pi+math.Pi/2.4)
	c.dc.Stroke()

	// ball
	bx, by, br := c.w*c.rnd(0.3, 0.7), c.h*c.rnd(0.35, 0.65), c.h*0.065
	c.set(rgb{0, 0, 0}, 0.25)
	c.dc.DrawEllipse(bx+br*0.3, by+br*1.1, br*1.1, br*0.3)
	c.dc.Fill()
	c.set(rgb{226, 108, 36}, 1)
	c.dc.DrawCircle(bx, by, br)
	c.dc.Fill()
	c.set(rgb{40, 20, 10}, 1)
	c.dc.SetLineWidth(3)
	c.dc.DrawLine(bx-br, by, bx+br, by)
	c.dc.DrawLine(bx, by-br, bx, by+br)
	c.dc.DrawArc(bx-br*1.2, by, br*0.95, -0.9, 0.9)
	c.dc.DrawArc(bx+br*1.2, by, br*0.95, math.Pi-0.9, math.Pi+0.9)
	c.dc.Stroke()
}

// ---- opinion ----------------------------------------------------------------

func (c *canvas) opinionQuote() {
	c.fillBG(c.p(0, 0.6, 0.35), c.p(40, 0.65, 0.2))

	for i := 0; i < 14; i++ {
		c.set(rgb{255, 255, 255}, c.rnd(0.03, 0.09))
		c.dc.DrawCircle(c.rnd(0, c.w), c.rnd(0, c.h), c.rnd(30, 150))
		c.dc.Fill()
	}

	cx, cy, R := c.w/2, c.h/2, c.h*0.34
	c.set(rgb{0, 0, 0}, 0.2)
	c.dc.DrawCircle(cx+10, cy+14, R)
	c.dc.Fill()
	c.set(c.p(150, 0.7, 0.6), 1)
	c.dc.DrawCircle(cx, cy, R)
	c.dc.Fill()

	// the quote mark: two blobs with curved tails
	c.set(rgb{255, 255, 255}, 1)

	for _, dx := range []float64{-R * 0.34, R * 0.34} {
		x, y, r := cx+dx, cy+R*0.08, R*0.21
		c.dc.DrawCircle(x, y, r)
		c.dc.Fill()
		c.dc.MoveTo(x-r, y)
		c.dc.QuadraticTo(x-r, y-R*0.5, x+r*0.9, y-R*0.55)
		c.dc.LineTo(x+r*0.9, y-R*0.4)
		c.dc.QuadraticTo(x+r*0.05, y-R*0.38, x+r*0.1, y)
		c.dc.ClosePath()
		c.dc.Fill()
	}
}
