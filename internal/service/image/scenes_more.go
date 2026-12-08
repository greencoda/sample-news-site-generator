package image

import (
	"math"

	"github.com/fogleman/gg"
)

// More illustrations; registered in the variants table (variants.go).

// ---- world: dotted map with pins -------------------------------------------

func (c *canvas) worldMap() {
	c.fillBG(c.p(0, 0.5, 0.08), c.p(15, 0.5, 0.17))

	for y := 12.0; y < c.h; y += 16 {
		for x := 12.0; x < c.w; x += 16 {
			c.set(rgb{255, 255, 255}, 0.07)
			c.dc.DrawCircle(x, y, 1.6)
			c.dc.Fill()
		}
	}

	// continents as dotted blobs
	for i := 0; i < c.r.Range(6, 9); i++ {
		bx, by, br := c.rnd(c.w*0.1, c.w*0.9), c.rnd(c.h*0.2, c.h*0.8), c.rnd(c.h*0.12, c.h*0.3)
		col := c.p(120+c.rnd(-20, 40), 0.5, 0.5)

		for y := by - br; y < by+br; y += 11 {
			for x := bx - br*1.5; x < bx+br*1.5; x += 11 {
				dx, dy := (x-bx)/1.5, y-by
				if math.Hypot(dx, dy) < br*c.rnd(0.7, 1.05) {
					c.set(col, 0.85)
					c.dc.DrawCircle(x, y, 3.4)
					c.dc.Fill()
				}
			}
		}
	}

	n := c.r.Range(4, 6)
	pins := make([][2]float64, n)

	for i := range pins {
		pins[i] = [2]float64{c.rnd(c.w*0.1, c.w*0.9), c.rnd(c.h*0.25, c.h*0.85)}
	}

	arc := c.p(40, 0.95, 0.65)
	c.dc.SetLineWidth(3.5)
	c.dc.SetDash(10, 8)

	for i := 1; i < n; i++ {
		a, b := pins[i-1], pins[i]
		c.set(arc, 0.9)
		c.dc.MoveTo(a[0], a[1])
		c.dc.QuadraticTo((a[0]+b[0])/2, math.Min(a[1], b[1])-c.h*0.25, b[0], b[1])
		c.dc.Stroke()
	}

	c.dc.SetDash()

	for _, pt := range pins {
		g := gg.NewRadialGradient(pt[0], pt[1], 2, pt[0], pt[1], 46)
		g.AddColorStop(0, rgbaA(arc, 0.6))
		g.AddColorStop(1, rgbaA(arc, 0))
		c.dc.SetFillStyle(g)
		c.dc.DrawCircle(pt[0], pt[1], 46)
		c.dc.Fill()

		c.set(rgb{255, 255, 255}, 1)
		c.dc.DrawCircle(pt[0], pt[1]-26, 15)
		c.dc.Fill()
		c.dc.MoveTo(pt[0]-12, pt[1]-18)
		c.dc.LineTo(pt[0]+12, pt[1]-18)
		c.dc.LineTo(pt[0], pt[1])
		c.dc.ClosePath()
		c.dc.Fill()
		c.set(arc, 1)
		c.dc.DrawCircle(pt[0], pt[1]-26, 6)
		c.dc.Fill()
	}
}

// ---- local: a residential street --------------------------------------------

func (c *canvas) localStreet() {
	c.sky()
	c.sun(c.w*c.rnd(0.15, 0.85), c.h*c.rnd(0.15, 0.3), c.h*0.07)

	ground := c.h * 0.72
	c.set(c.p(110-c.hue, 0.45, 0.42), 1)
	c.dc.DrawRectangle(0, ground, c.w, c.h-ground)
	c.dc.Fill()
	c.set(c.p(0, 0.1, 0.25), 1)
	c.dc.DrawRectangle(0, c.h*0.88, c.w, c.h*0.12)
	c.dc.Fill()
	c.set(rgb{255, 255, 255}, 0.6)

	for x := 20.0; x < c.w; x += 110 {
		c.dc.DrawRectangle(x, c.h*0.935, 56, 6)
		c.dc.Fill()
	}

	x := -10.0
	for x < c.w {
		hw, hh := c.rnd(150, 220), c.rnd(c.h*0.2, c.h*0.3)
		body := c.p(c.rnd(-40, 60), 0.35, c.rnd(0.62, 0.82))
		roof := c.p(c.rnd(0, 40), 0.55, c.rnd(0.28, 0.4))
		top := ground + 10 - hh

		c.set(body, 1)
		c.dc.DrawRectangle(x, top, hw, hh)
		c.dc.Fill()
		c.set(roof, 1)
		c.dc.MoveTo(x-12, top)
		c.dc.LineTo(x+hw/2, top-hh*0.5)
		c.dc.LineTo(x+hw+12, top)
		c.dc.ClosePath()
		c.dc.Fill()

		if c.r.Chance(0.6) {
			c.dc.DrawRectangle(x+hw*0.72, top-hh*0.52, 18, hh*0.4)
			c.dc.Fill()
		}

		c.set(c.p(20, 0.4, 0.3), 1)
		c.dc.DrawRoundedRectangle(x+hw*0.42, top+hh*0.4, hw*0.16, hh*0.6+10, 4)
		c.dc.Fill()

		for _, wx := range []float64{0.12, 0.7} {
			if c.night {
				c.set(rgb{255, 224, 140}, 0.95)
			} else {
				c.set(rgb{170, 205, 235}, 0.95)
			}

			c.dc.DrawRectangle(x+hw*wx, top+hh*0.28, hw*0.18, hh*0.26)
			c.dc.Fill()
		}

		// a tree between houses
		tx := x + hw + c.rnd(18, 40)
		c.set(rgb{90, 60, 40}, 1)
		c.dc.DrawRectangle(tx-5, ground-30, 10, 45)
		c.dc.Fill()
		c.set(c.p(80-c.hue, 0.55, 0.32), 1)
		c.dc.DrawCircle(tx, ground-58, c.rnd(30, 44))
		c.dc.Fill()

		x = tx + c.rnd(40, 70)
	}
}

// ---- local: the town hall ---------------------------------------------------

func (c *canvas) localTownHall() {
	c.sky()
	c.sun(c.w*c.rnd(0.12, 0.25), c.h*0.2, c.h*0.06)

	ground := c.h * 0.82
	c.set(c.p(110-c.hue, 0.4, 0.4), 1)
	c.dc.DrawRectangle(0, ground, c.w, c.h-ground)
	c.dc.Fill()

	cx := c.w / 2
	stone := c.p(30, 0.2, 0.86)
	shade := c.p(30, 0.2, 0.7)

	// steps
	for i := 0; i < 4; i++ {
		c.set(stone, 1)
		c.dc.DrawRectangle(cx-c.w*0.27+float64(i)*16, ground-float64(i+1)*14, c.w*0.54-float64(i)*32, 15)
		c.dc.Fill()
		c.set(shade, 1)
		c.dc.DrawRectangle(cx-c.w*0.27+float64(i)*16, ground-float64(i)*14-4, c.w*0.54-float64(i)*32, 4)
		c.dc.Fill()
	}

	left, right := cx-c.w*0.23, cx+c.w*0.23
	bodyTop, bodyBottom := c.h*0.36, ground-56

	c.set(shade, 1)
	c.dc.DrawRectangle(left, bodyTop, right-left, bodyBottom-bodyTop)
	c.dc.Fill()

	n := 6
	for i := 0; i < n; i++ {
		x := left + 10 + float64(i)*(right-left-20-26)/float64(n-1)
		c.set(stone, 1)
		c.dc.DrawRectangle(x, bodyTop, 26, bodyBottom-bodyTop)
		c.dc.Fill()
		c.set(shade, 1)
		c.dc.DrawRectangle(x+18, bodyTop, 8, bodyBottom-bodyTop)
		c.dc.Fill()
	}

	// pediment, clock, flag
	c.set(stone, 1)
	c.dc.MoveTo(left-20, bodyTop)
	c.dc.LineTo(cx, bodyTop-c.h*0.2)
	c.dc.LineTo(right+20, bodyTop)
	c.dc.ClosePath()
	c.dc.Fill()
	c.set(shade, 1)
	c.dc.DrawRectangle(left-20, bodyTop-8, right-left+40, 14)
	c.dc.Fill()
	c.set(rgb{255, 255, 255}, 1)
	c.dc.DrawCircle(cx, bodyTop-c.h*0.085, 34)
	c.dc.Fill()
	c.dc.SetLineWidth(4)
	c.set(rgb{40, 40, 50}, 1)
	c.dc.DrawCircle(cx, bodyTop-c.h*0.085, 34)
	c.dc.Stroke()
	a := c.rnd(0, 2*math.Pi)
	c.dc.DrawLine(cx, bodyTop-c.h*0.085, cx+math.Cos(a)*24, bodyTop-c.h*0.085+math.Sin(a)*24)
	c.dc.DrawLine(cx, bodyTop-c.h*0.085, cx, bodyTop-c.h*0.085-17)
	c.dc.Stroke()

	c.set(rgb{60, 60, 70}, 1)
	c.dc.DrawRectangle(cx-2, bodyTop-c.h*0.34, 4, c.h*0.15)
	c.dc.Fill()
	c.set(c.p(0, 0.75, 0.5), 1)
	c.dc.MoveTo(cx+2, bodyTop-c.h*0.34)
	c.dc.LineTo(cx+60, bodyTop-c.h*0.31)
	c.dc.LineTo(cx+2, bodyTop-c.h*0.28)
	c.dc.ClosePath()
	c.dc.Fill()

	// lamp posts
	for _, x := range []float64{c.w * 0.08, c.w * 0.92} {
		c.set(rgb{50, 50, 60}, 1)
		c.dc.DrawRectangle(x-3, ground-130, 6, 135)
		c.dc.Fill()
		c.set(rgb{255, 230, 150}, 1)
		c.dc.DrawCircle(x, ground-136, 11)
		c.dc.Fill()
	}
}

// ---- business: coin stacks with a growth arrow ----------------------------------

func (c *canvas) businessCoins() {
	c.fillBG(c.p(0, 0.45, 0.12), c.p(25, 0.5, 0.22))

	n := c.r.Range(4, 6)
	gold1, gold2 := rgb{244, 196, 48}, rgb{190, 140, 20}
	base := c.h * 0.86
	pts := make([][2]float64, n)

	for i := 0; i < n; i++ {
		x := c.w*0.1 + c.w*0.8*float64(i)/float64(n-1)
		count := 1 + int(float64(i)/float64(n-1)*7) + c.r.Intn(2)
		rw, rh, th := c.w*0.055, c.w*0.017, c.h*0.034

		for k := 0; k < count; k++ {
			y := base - float64(k)*th

			c.set(gold2, 1)
			c.dc.DrawEllipse(x, y, rw, rh)
			c.dc.Fill()
			c.dc.DrawRectangle(x-rw, y-th, rw*2, th)
			c.dc.Fill()
			c.dc.DrawEllipse(x, y, rw, rh)
			c.dc.Fill()
			c.set(gold1, 1)
			c.dc.DrawEllipse(x, y-th, rw, rh)
			c.dc.Fill()
			c.set(rgb{255, 230, 140}, 1)
			c.dc.DrawEllipse(x, y-th, rw*0.7, rh*0.65)
			c.dc.Fill()
		}

		pts[i] = [2]float64{x, base - float64(count)*th - c.h*0.1}
	}

	c.dc.SetLineWidth(8)
	c.dc.SetLineCap(gg.LineCapRound)
	c.set(c.p(150, 0.9, 0.62), 1)
	c.dc.MoveTo(pts[0][0], pts[0][1])

	for _, pt := range pts[1:] {
		c.dc.LineTo(pt[0], pt[1])
	}

	c.dc.Stroke()

	last, prev := pts[n-1], pts[n-2]
	ang := math.Atan2(last[1]-prev[1], last[0]-prev[0])

	c.dc.MoveTo(last[0]+math.Cos(ang)*28, last[1]+math.Sin(ang)*28)
	c.dc.LineTo(last[0]+math.Cos(ang+2.5)*30, last[1]+math.Sin(ang+2.5)*30)
	c.dc.LineTo(last[0]+math.Cos(ang-2.5)*30, last[1]+math.Sin(ang-2.5)*30)
	c.dc.ClosePath()
	c.dc.Fill()
}

// ---- technology: server racks -----------------------------------------------------

func (c *canvas) technologyRacks() {
	c.fillBG(c.p(0, 0.4, 0.07), c.p(0, 0.45, 0.14))

	n := c.r.Range(4, 6)
	gap := c.w * 0.025
	rw := (c.w*0.86 - gap*float64(n-1)) / float64(n)
	top, bottom := c.h*0.12, c.h*0.9

	for i := 0; i < n; i++ {
		x := c.w*0.07 + float64(i)*(rw+gap)

		c.set(c.p(0, 0.25, 0.16), 1)
		c.dc.DrawRoundedRectangle(x, top, rw, bottom-top, 8)
		c.dc.Fill()

		for y := top + 14; y < bottom-26; y += 30 {
			c.set(c.p(0, 0.2, 0.24), 1)
			c.dc.DrawRoundedRectangle(x+10, y, rw-20, 22, 4)
			c.dc.Fill()

			for k := 0; k < 3; k++ {
				switch c.r.Intn(4) {
				case 0:
					c.set(rgb{255, 90, 90}, 1)
				case 1:
					c.set(rgb{90, 160, 255}, 1)
				default:
					c.set(rgb{70, 230, 140}, 1)
				}

				c.dc.DrawCircle(x+22+float64(k)*14, y+11, 4)
				c.dc.Fill()
			}

			c.set(rgb{255, 255, 255}, 0.18)

			for k := 0; k < 5; k++ {
				c.dc.DrawRectangle(x+rw-30-float64(k)*8, y+5, 4, 12)
				c.dc.Fill()
			}
		}
	}

	g := c.gradient(0, bottom, 0, c.h, c.p(0, 0.9, 0.5), c.p(0, 0.9, 0.1))
	c.dc.SetFillStyle(g)
	c.dc.DrawRectangle(0, bottom, c.w, c.h-bottom)
	c.dc.Fill()
}

// ---- technology: a laptop showing code -------------------------------------------------

func (c *canvas) technologyLaptop() {
	c.fillBG(c.p(20, 0.5, 0.1), c.p(40, 0.55, 0.22))

	cx, cy := c.w/2, c.h*0.46
	glow := gg.NewRadialGradient(cx, cy, 20, cx, cy, c.h*0.8)
	glow.AddColorStop(0, rgbaA(c.p(0, 0.9, 0.55), 0.45))
	glow.AddColorStop(1, rgbaA(c.p(0, 0.9, 0.55), 0))
	c.dc.SetFillStyle(glow)
	c.dc.DrawRectangle(0, 0, c.w, c.h)
	c.dc.Fill()

	sw, sh := c.w*0.5, c.h*0.5
	x, y := cx-sw/2, cy-sh/2

	c.set(rgb{30, 32, 40}, 1)
	c.dc.DrawRoundedRectangle(x-14, y-14, sw+28, sh+28, 16)
	c.dc.Fill()
	c.set(rgb{18, 20, 28}, 1)
	c.dc.DrawRoundedRectangle(x, y, sw, sh, 6)
	c.dc.Fill()

	// code lines
	ly := y + 22
	for ly < y+sh-22 {
		indent := float64(c.r.Intn(4)) * 28
		lx := x + 22 + indent

		for lx < x+sw-60 && c.r.Chance(0.88) {
			w := c.rnd(30, 120)
			if lx+w > x+sw-24 {
				break
			}

			switch c.r.Intn(4) {
			case 0:
				c.set(c.p(0, 0.8, 0.65), 1)
			case 1:
				c.set(c.p(150, 0.8, 0.65), 1)
			case 2:
				c.set(c.p(280, 0.7, 0.7), 1)
			default:
				c.set(rgb{170, 178, 190}, 0.85)
			}

			c.dc.DrawRoundedRectangle(lx, ly, w, 11, 5)
			c.dc.Fill()
			lx += w + 12
		}

		ly += 24
	}

	// base
	c.set(rgb{52, 55, 66}, 1)
	c.dc.MoveTo(x-50, y+sh+14)
	c.dc.LineTo(x+sw+50, y+sh+14)
	c.dc.LineTo(x+sw+80, y+sh+46)
	c.dc.LineTo(x-80, y+sh+46)
	c.dc.ClosePath()
	c.dc.Fill()
	c.set(rgb{30, 32, 40}, 1)
	c.dc.DrawRoundedRectangle(cx-60, y+sh+14, 120, 12, 6)
	c.dc.Fill()
}

// ---- technology: a network graph ---------------------------------------------------

func (c *canvas) technologyNetwork() {
	c.fillBG(c.p(200, 0.5, 0.08), c.p(220, 0.55, 0.17))

	n := c.r.Range(14, 20)
	pts := make([][2]float64, n)
	size := make([]float64, n)

	for i := range pts {
		pts[i] = [2]float64{c.rnd(c.w*0.06, c.w*0.94), c.rnd(c.h*0.08, c.h*0.92)}
		size[i] = c.rnd(6, 13)

		if c.r.Chance(0.2) {
			size[i] = c.rnd(18, 28)
		}
	}

	c.dc.SetLineWidth(2)

	for i := range pts {
		for j := i + 1; j < n; j++ {
			d := math.Hypot(pts[i][0]-pts[j][0], pts[i][1]-pts[j][1])
			if d < c.w*0.22 {
				c.set(c.p(0, 0.8, 0.7), 0.55*(1-d/(c.w*0.22))+0.1)
				c.dc.DrawLine(pts[i][0], pts[i][1], pts[j][0], pts[j][1])
				c.dc.Stroke()
			}
		}
	}

	for i, pt := range pts {
		col := c.p(float64(c.r.Intn(3))*70, 0.85, 0.62)
		g := gg.NewRadialGradient(pt[0], pt[1], size[i]*0.3, pt[0], pt[1], size[i]*3.2)
		g.AddColorStop(0, rgbaA(col, 0.5))
		g.AddColorStop(1, rgbaA(col, 0))
		c.dc.SetFillStyle(g)
		c.dc.DrawCircle(pt[0], pt[1], size[i]*3.2)
		c.dc.Fill()
		c.set(col, 1)
		c.dc.DrawCircle(pt[0], pt[1], size[i])
		c.dc.Fill()
		c.set(rgb{255, 255, 255}, 0.9)
		c.dc.DrawCircle(pt[0]-size[i]*0.25, pt[1]-size[i]*0.25, size[i]*0.3)
		c.dc.Fill()
	}
}

// ---- sports: a trophy ----------------------------------------------------------------

func (c *canvas) sportsTrophy() {
	c.fillBG(c.p(0, 0.45, 0.1), c.p(0, 0.5, 0.2))

	cx := c.w / 2
	spot := gg.NewRadialGradient(cx, c.h*0.45, 20, cx, c.h*0.45, c.h*0.75)
	spot.AddColorStop(0, rgbaA(rgb{255, 235, 170}, 0.55))
	spot.AddColorStop(1, rgbaA(rgb{255, 235, 170}, 0))
	c.dc.SetFillStyle(spot)
	c.dc.DrawRectangle(0, 0, c.w, c.h)
	c.dc.Fill()

	for i := 0; i < 90; i++ { // confetti
		c.dc.Push()
		c.dc.RotateAbout(c.rnd(0, math.Pi), c.rnd(0, c.w), c.rnd(0, c.h))
		c.set(c.p(c.rnd(0, 360), 0.85, 0.6), c.rnd(0.5, 0.95))
		c.dc.DrawRectangle(c.rnd(0, c.w), c.rnd(0, c.h), c.rnd(8, 18), c.rnd(4, 9))
		c.dc.Fill()
		c.pop()
	}

	gold := c.gradient(cx-c.h*0.2, 0, cx+c.h*0.2, 0, rgb{255, 226, 120}, rgb{176, 124, 18})
	c.dc.SetFillStyle(gold)

	cup := c.h * 0.2
	top, base := c.h*0.2, c.h*0.84

	// handles
	c.dc.SetLineWidth(c.h * 0.022)
	c.set(rgb{222, 170, 40}, 1)
	c.dc.DrawEllipticalArc(cx-cup*1.03, top+cup*0.75, cup*0.38, cup*0.5, math.Pi*0.5, math.Pi*1.5)
	c.dc.Stroke()
	c.dc.DrawEllipticalArc(cx+cup*1.03, top+cup*0.75, cup*0.38, cup*0.5, -math.Pi*0.5, math.Pi*0.5)
	c.dc.Stroke()

	// cup, stem, base
	c.dc.SetFillStyle(gold)
	c.dc.MoveTo(cx-cup*1.05, top)
	c.dc.LineTo(cx+cup*1.05, top)
	c.dc.QuadraticTo(cx+cup*1.05, top+cup*1.5, cx, top+cup*1.7)
	c.dc.QuadraticTo(cx-cup*1.05, top+cup*1.5, cx-cup*1.05, top)
	c.dc.ClosePath()
	c.dc.Fill()
	c.dc.DrawRectangle(cx-cup*0.12, top+cup*1.6, cup*0.24, base-top-cup*1.95)
	c.dc.Fill()
	c.dc.DrawRoundedRectangle(cx-cup*0.55, base-cup*0.38, cup*1.1, cup*0.38, 8)
	c.dc.Fill()
	c.set(rgb{255, 255, 255}, 0.35)
	c.dc.DrawRoundedRectangle(cx-cup*0.82, top+cup*0.12, cup*0.16, cup*1.1, 8)
	c.dc.Fill()

	// star
	c.set(rgb{255, 250, 220}, 0.95)
	c.dc.DrawRegularPolygon(5, cx, top+cup*0.62, cup*0.3, -math.Pi/2)
	c.dc.Fill()
}

// ---- culture: a vinyl record ----------------------------------------------------------

func (c *canvas) cultureVinyl() {
	c.fillBG(c.p(20, 0.4, 0.1), c.p(340, 0.45, 0.2))

	cx, cy, R := c.w*0.36, c.h*0.46, c.h*0.36

	c.set(rgb{0, 0, 0}, 0.35)
	c.dc.DrawCircle(cx+12, cy+16, R)
	c.dc.Fill()
	c.set(rgb{16, 16, 20}, 1)
	c.dc.DrawCircle(cx, cy, R)
	c.dc.Fill()

	c.dc.SetLineWidth(1.2)

	for r := R * 0.42; r < R*0.97; r += 6 {
		c.set(rgb{255, 255, 255}, c.rnd(0.04, 0.12))
		c.dc.DrawCircle(cx, cy, r)
		c.dc.Stroke()
	}

	sheen := gg.NewLinearGradient(cx-R, cy-R, cx+R, cy+R)
	sheen.AddColorStop(0.3, rgbaA(rgb{255, 255, 255}, 0))
	sheen.AddColorStop(0.5, rgbaA(rgb{255, 255, 255}, 0.12))
	sheen.AddColorStop(0.7, rgbaA(rgb{255, 255, 255}, 0))
	c.dc.SetFillStyle(sheen)
	c.dc.DrawCircle(cx, cy, R)
	c.dc.Fill()
	c.set(c.p(0, 0.8, 0.55), 1)
	c.dc.DrawCircle(cx, cy, R*0.3)
	c.dc.Fill()
	c.set(rgb{255, 255, 255}, 1)
	c.dc.DrawCircle(cx, cy, R*0.05)
	c.dc.Fill()

	// tonearm
	c.dc.SetLineWidth(9)
	c.dc.SetLineCap(gg.LineCapRound)
	c.set(rgb{200, 200, 208}, 1)
	c.dc.MoveTo(cx+R*1.3, cy-R*0.8)
	c.dc.LineTo(cx+R*1.3, cy+R*0.2)
	c.dc.LineTo(cx+R*0.55, cy+R*0.62)
	c.dc.Stroke()
	c.dc.DrawRoundedRectangle(cx+R*0.42, cy+R*0.55, 40, 20, 4)
	c.dc.Fill()

	// equalizer
	bars := 18
	bw := c.w * 0.3 / float64(bars)

	for i := 0; i < bars; i++ {
		h := c.h * c.rnd(0.08, 0.5)
		g := c.gradient(0, c.h*0.9-h, 0, c.h*0.9, c.p(150, 0.9, 0.62), c.p(0, 0.9, 0.55))
		c.dc.SetFillStyle(g)
		c.dc.DrawRoundedRectangle(c.w*0.66+float64(i)*bw*1.2, c.h*0.9-h, bw, h, 3)
		c.dc.Fill()
	}

	// music notes
	for i := 0; i < 3; i++ {
		nx, ny := c.w*(0.7+0.07*float64(i)), c.h*c.rnd(0.14, 0.3)
		c.set(rgb{255, 255, 255}, 0.85)
		c.dc.DrawEllipse(nx, ny, 13, 10)
		c.dc.Fill()
		c.dc.SetLineWidth(4)
		c.dc.DrawLine(nx+11, ny, nx+11, ny-52)
		c.dc.DrawLine(nx+11, ny-52, nx+30, ny-40)
		c.dc.Stroke()
	}
}

// ---- culture: an art gallery ----------------------------------------------------------

func (c *canvas) cultureGallery() {
	c.fillBG(c.p(30, 0.25, 0.86), c.p(30, 0.25, 0.74))
	floor := c.h * 0.84
	c.set(c.p(30, 0.3, 0.3), 1)
	c.dc.DrawRectangle(0, floor, c.w, c.h-floor)
	c.dc.Fill()

	n := c.r.Range(2, 4)
	slot := c.w / float64(n)

	for i := 0; i < n; i++ {
		fw, fh := slot*c.rnd(0.5, 0.7), c.h*c.rnd(0.34, 0.52)
		x, y := slot*float64(i)+(slot-fw)/2, c.h*c.rnd(0.14, 0.26)

		c.set(rgb{0, 0, 0}, 0.18)
		c.dc.DrawRectangle(x+10, y+12, fw, fh)
		c.dc.Fill()
		c.set(rgb{196, 150, 62}, 1)
		c.dc.DrawRectangle(x-12, y-12, fw+24, fh+24)
		c.dc.Fill()
		c.set(rgb{244, 240, 230}, 1)
		c.dc.DrawRectangle(x, y, fw, fh)
		c.dc.Fill()

		c.dc.Push()
		c.dc.DrawRectangle(x+12, y+12, fw-24, fh-24)
		c.dc.Clip()
		c.dc.SetFillStyle(c.gradient(x, y, x+fw, y+fh, c.p(c.rnd(0, 360), 0.7, 0.5), c.p(c.rnd(0, 360), 0.7, 0.6)))
		c.dc.DrawRectangle(x, y, fw, fh)
		c.dc.Fill()

		for k := 0; k < c.r.Range(4, 7); k++ {
			c.set(c.p(c.rnd(0, 360), 0.75, c.rnd(0.35, 0.8)), c.rnd(0.5, 0.9))

			if c.r.Chance(0.5) {
				c.dc.DrawCircle(x+c.rnd(0, fw), y+c.rnd(0, fh), c.rnd(14, fw*0.25))
			} else {
				c.dc.DrawRectangle(x+c.rnd(0, fw*0.7), y+c.rnd(0, fh*0.7), c.rnd(20, fw*0.4), c.rnd(20, fh*0.4))
			}

			c.dc.Fill()
		}

		c.pop()

		// picture light
		g := gg.NewRadialGradient(x+fw/2, y-24, 4, x+fw/2, y+fh*0.4, fw*0.8)
		g.AddColorStop(0, rgbaA(rgb{255, 240, 190}, 0.5))
		g.AddColorStop(1, rgbaA(rgb{255, 240, 190}, 0))
		c.dc.SetFillStyle(g)
		c.dc.DrawRectangle(x-fw*0.4, y-30, fw*1.8, fh*1.5)
		c.dc.Fill()
		c.set(rgb{60, 50, 40}, 1)
		c.dc.DrawRoundedRectangle(x+fw/2-34, y-30, 68, 8, 4)
		c.dc.Fill()
	}

	// a bench
	c.set(c.p(20, 0.4, 0.22), 1)
	c.dc.DrawRoundedRectangle(c.w*0.38, floor-30, c.w*0.24, 18, 6)
	c.dc.Fill()
	c.dc.DrawRectangle(c.w*0.4, floor-12, 10, 28)
	c.dc.DrawRectangle(c.w*0.6-10, floor-12, 10, 28)
	c.dc.Fill()
}

// ---- health: pills and capsules --------------------------------------------------------

func (c *canvas) healthPills() {
	c.fillBG(c.p(180, 0.45, 0.9), c.p(200, 0.5, 0.78))

	for i := 0; i < c.r.Range(10, 15); i++ {
		x, y, ang := c.rnd(0, c.w), c.rnd(0, c.h), c.rnd(0, math.Pi)
		l, w := c.rnd(c.h*0.16, c.h*0.26), c.rnd(c.h*0.06, c.h*0.09)

		c.dc.Push()
		c.dc.RotateAbout(ang, x, y)

		c.set(rgb{0, 0, 0}, 0.13)
		c.dc.DrawRoundedRectangle(x-l/2+6, y-w/2+9, l, w, w/2)
		c.dc.Fill()

		if c.r.Chance(0.65) {
			// two-tone capsule
			c.set(c.p(c.rnd(-20, 160), 0.7, 0.55), 1)
			c.dc.DrawRoundedRectangle(x-l/2, y-w/2, l, w, w/2)
			c.dc.Fill()
			c.set(rgb{255, 255, 255}, 1)
			c.dc.Push()
			c.dc.DrawRoundedRectangle(x-l/2, y-w/2, l, w, w/2)
			c.dc.Clip()
			c.dc.DrawRectangle(x, y-w, l, 2*w)
			c.dc.Fill()
			c.pop()
			c.set(rgb{255, 255, 255}, 0.4)
			c.dc.DrawRoundedRectangle(x-l/2+8, y-w/2+6, l-16, 6, 3)
			c.dc.Fill()
		} else {
			// round tablet with a score line
			c.set(rgb{250, 250, 250}, 1)
			c.dc.DrawCircle(x, y, w*0.8)
			c.dc.Fill()
			c.set(rgb{0, 0, 0}, 0.15)
			c.dc.SetLineWidth(3)
			c.dc.DrawLine(x-w*0.8, y, x+w*0.8, y)
			c.dc.Stroke()
		}

		c.pop()
	}
}

// ---- lifestyle: a coffee cup from above -------------------------------------------------

func (c *canvas) lifestyleCoffee() {
	c.dc.SetFillStyle(c.gradient(0, 0, c.w, c.h, c.p(30-c.hue, 0.45, 0.35), c.p(25-c.hue, 0.45, 0.22)))
	c.dc.DrawRectangle(0, 0, c.w, c.h)
	c.dc.Fill()

	for y := 0.0; y < c.h; y += 26 { // wood grain
		c.set(rgb{0, 0, 0}, c.rnd(0.03, 0.09))
		c.dc.DrawRectangle(0, y, c.w, c.rnd(2, 6))
		c.dc.Fill()
	}

	cx, cy, R := c.w*c.rnd(0.4, 0.6), c.h/2, c.h*0.36

	for i := 0; i < 14; i++ { // beans
		bx, by := c.rnd(0, c.w), c.rnd(0, c.h)
		if math.Hypot(bx-cx, by-cy) < R*1.1 {
			continue
		}

		c.dc.Push()
		c.dc.RotateAbout(c.rnd(0, math.Pi), bx, by)
		c.set(rgb{70, 40, 25}, 1)
		c.dc.DrawEllipse(bx, by, 22, 14)
		c.dc.Fill()
		c.set(rgb{30, 18, 10}, 1)
		c.dc.SetLineWidth(3)
		c.dc.DrawLine(bx-18, by, bx+18, by)
		c.dc.Stroke()
		c.pop()
	}

	c.set(rgb{0, 0, 0}, 0.3)
	c.dc.DrawCircle(cx+14, cy+18, R*1.1)
	c.dc.Fill()
	c.set(rgb{244, 242, 238}, 1) // saucer
	c.dc.DrawCircle(cx, cy, R*1.1)
	c.dc.Fill()
	c.dc.DrawRoundedRectangle(cx+R*0.75, cy-R*0.18, R*0.62, R*0.36, R*0.18) // handle
	c.dc.Fill()
	c.set(rgb{255, 255, 255}, 1)
	c.dc.DrawCircle(cx, cy, R*0.84)
	c.dc.Fill()
	c.set(rgb{210, 205, 198}, 1)
	c.dc.SetLineWidth(5)
	c.dc.DrawCircle(cx, cy, R*0.84)
	c.dc.Stroke()
	c.set(rgb{80, 46, 26}, 1)
	c.dc.DrawCircle(cx, cy, R*0.7)
	c.dc.Fill()

	// latte art: a heart
	c.set(rgb{236, 214, 184}, 0.95)
	c.dc.DrawCircle(cx-R*0.14, cy-R*0.08, R*0.17)
	c.dc.DrawCircle(cx+R*0.14, cy-R*0.08, R*0.17)
	c.dc.Fill()
	c.dc.MoveTo(cx-R*0.3, cy)
	c.dc.LineTo(cx+R*0.3, cy)
	c.dc.LineTo(cx, cy+R*0.34)
	c.dc.ClosePath()
	c.dc.Fill()
}

// ---- lifestyle: mountains over a lake, with a plane ---------------------------------------

func (c *canvas) lifestyleMountains() {
	c.fillBG(c.p(20, 0.75, 0.55), c.p(45, 0.85, 0.82))
	c.sun(c.w*c.rnd(0.25, 0.75), c.h*0.36, c.h*0.08)

	water := c.h * 0.7

	type peak struct{ x, y, w float64 }

	var peaks []peak

	for layer := 0; layer < 3; layer++ {
		base := water - float64(2-layer)*c.h*0.02
		col := c.p(240-c.hue+float64(layer)*10, 0.3+0.1*float64(layer), 0.55-0.14*float64(layer))
		c.set(col, 1)
		c.dc.MoveTo(0, base)

		x := 0.0
		for x < c.w {
			peakH := c.rnd(c.h*0.12, c.h*(0.3-0.06*float64(layer)))
			pw := c.rnd(c.w*0.15, c.w*0.3)

			c.dc.LineTo(x+pw*0.5, base-peakH)
			c.dc.LineTo(x+pw, base-c.rnd(0, peakH*0.3))

			if layer == 0 {
				peaks = append(peaks, peak{x + pw*0.5, base - peakH, pw})
			}

			x += pw
		}

		c.dc.LineTo(c.w, base)
		c.dc.ClosePath()
		c.dc.Fill()
	}

	// snow caps on the far range
	c.set(rgb{255, 255, 255}, 0.92)

	for _, pk := range peaks {
		c.dc.MoveTo(pk.x, pk.y)
		c.dc.LineTo(pk.x+pk.w*0.09, pk.y+c.h*0.05)
		c.dc.LineTo(pk.x+pk.w*0.03, pk.y+c.h*0.04)
		c.dc.LineTo(pk.x-pk.w*0.02, pk.y+c.h*0.07)
		c.dc.LineTo(pk.x-pk.w*0.09, pk.y+c.h*0.05)
		c.dc.ClosePath()
		c.dc.Fill()
	}

	// lake
	c.dc.SetFillStyle(c.gradient(0, water, 0, c.h, c.p(30, 0.5, 0.5), c.p(220, 0.55, 0.25)))
	c.dc.DrawRectangle(0, water, c.w, c.h-water)
	c.dc.Fill()

	for i := 0; i < 26; i++ {
		c.set(rgb{255, 255, 255}, c.rnd(0.08, 0.25))
		c.dc.DrawRoundedRectangle(c.rnd(0, c.w), c.rnd(water+8, c.h), c.rnd(40, 160), 3, 1.5)
		c.dc.Fill()
	}

	// plane and contrail
	px, py := c.w*c.rnd(0.55, 0.8), c.h*c.rnd(0.12, 0.2)

	c.dc.SetLineWidth(5)
	c.set(rgb{255, 255, 255}, 0.5)
	c.dc.MoveTo(px-c.w*0.4, py+c.h*0.12)
	c.dc.QuadraticTo(px-c.w*0.2, py+c.h*0.08, px-10, py+2)
	c.dc.Stroke()
	c.set(rgb{255, 255, 255}, 1)
	c.dc.DrawEllipse(px, py, 38, 8)
	c.dc.Fill()
	c.dc.MoveTo(px-6, py)
	c.dc.LineTo(px-22, py+26)
	c.dc.LineTo(px+4, py+4)
	c.dc.ClosePath()
	c.dc.Fill()
	c.dc.MoveTo(px-6, py)
	c.dc.LineTo(px-22, py-20)
	c.dc.LineTo(px+4, py-4)
	c.dc.ClosePath()
	c.dc.Fill()
}

// ---- opinion: a megaphone -----------------------------------------------------------------

func (c *canvas) opinionMegaphone() {
	c.fillBG(c.p(0, 0.65, 0.5), c.p(30, 0.7, 0.3))

	for i := 0; i < 10; i++ {
		c.set(rgb{255, 255, 255}, c.rnd(0.03, 0.08))
		c.dc.DrawCircle(c.rnd(0, c.w), c.rnd(0, c.h), c.rnd(40, 160))
		c.dc.Fill()
	}

	cx, cy := c.w*0.42, c.h*0.52

	c.dc.Push()
	c.dc.RotateAbout(c.rnd(-0.25, 0.1), cx, cy)

	// sound waves
	c.dc.SetLineWidth(10)
	c.dc.SetLineCap(gg.LineCapRound)

	for i := 1; i <= 3; i++ {
		c.set(rgb{255, 255, 255}, 0.9-0.2*float64(i))
		c.dc.DrawArc(cx+c.w*0.2, cy, c.h*0.12*float64(i)+c.h*0.12, -0.7, 0.7)
		c.dc.Stroke()
	}

	// handle, body, bell
	c.set(rgb{40, 40, 50}, 1)
	c.dc.DrawRoundedRectangle(cx-c.w*0.12, cy+c.h*0.05, c.w*0.05, c.h*0.2, 8)
	c.dc.Fill()
	c.set(c.p(150, 0.8, 0.58), 1)
	c.dc.MoveTo(cx-c.w*0.2, cy-c.h*0.08)
	c.dc.LineTo(cx+c.w*0.1, cy-c.h*0.26)
	c.dc.LineTo(cx+c.w*0.1, cy+c.h*0.26)
	c.dc.LineTo(cx-c.w*0.2, cy+c.h*0.08)
	c.dc.ClosePath()
	c.dc.Fill()
	c.set(c.p(150, 0.8, 0.4), 1)
	c.dc.DrawEllipse(cx+c.w*0.1, cy, c.h*0.07, c.h*0.26)
	c.dc.Fill()
	c.set(rgb{255, 255, 255}, 0.9)
	c.dc.DrawEllipse(cx+c.w*0.1, cy, c.h*0.035, c.h*0.18)
	c.dc.Fill()
	c.set(rgb{40, 40, 50}, 1)
	c.dc.DrawRoundedRectangle(cx-c.w*0.25, cy-c.h*0.1, c.w*0.07, c.h*0.2, 10)
	c.dc.Fill()
	c.pop()
}

// ---- science: lab glassware ---------------------------------------------------------------

func (c *canvas) scienceLab() {
	c.fillBG(c.p(170, 0.45, 0.1), c.p(190, 0.5, 0.2))

	// bench
	c.set(c.p(190, 0.2, 0.12), 1)
	c.dc.DrawRectangle(0, c.h*0.82, c.w, c.h*0.18)
	c.dc.Fill()

	liquid := c.p(c.rnd(0, 360), 0.85, 0.55)

	// flask
	fx, fy := c.w*c.rnd(0.3, 0.45), c.h*0.82
	fw, fh := c.h*0.42, c.h*0.62

	flask := func() {
		c.dc.MoveTo(fx-fw*0.11, fy-fh)
		c.dc.LineTo(fx+fw*0.11, fy-fh)
		c.dc.LineTo(fx+fw*0.11, fy-fh*0.62)
		c.dc.LineTo(fx+fw*0.5, fy-fh*0.04)
		c.dc.QuadraticTo(fx+fw*0.52, fy, fx+fw*0.4, fy)
		c.dc.LineTo(fx-fw*0.4, fy)
		c.dc.QuadraticTo(fx-fw*0.52, fy, fx-fw*0.5, fy-fh*0.04)
		c.dc.LineTo(fx-fw*0.11, fy-fh*0.62)
		c.dc.ClosePath()
	}

	c.set(rgb{255, 255, 255}, 0.12)
	flask()
	c.dc.Fill()
	c.dc.Push()
	flask()
	c.dc.Clip()
	c.set(liquid, 0.9)
	c.dc.DrawRectangle(fx-fw, fy-fh*0.36, fw*2, fh)
	c.dc.Fill()
	c.pop()

	for i := 0; i < 9; i++ {
		c.set(rgb{255, 255, 255}, c.rnd(0.3, 0.7))
		c.dc.DrawCircle(fx+c.rnd(-fw*0.3, fw*0.3), fy-c.rnd(fh*0.05, fh*0.95), c.rnd(4, 11))
		c.dc.Stroke()
	}

	c.dc.SetLineWidth(5)
	c.set(rgb{255, 255, 255}, 0.7)
	flask()
	c.dc.Stroke()

	// test tubes
	for i := 0; i < 3; i++ {
		tx := c.w*0.62 + float64(i)*c.w*0.1
		th, tw := c.h*c.rnd(0.4, 0.55), c.w*0.045

		c.set(rgb{255, 255, 255}, 0.14)
		c.dc.DrawRoundedRectangle(tx, c.h*0.82-th, tw, th, tw/2)
		c.dc.Fill()
		c.set(c.p(c.rnd(0, 360), 0.85, 0.55), 0.92)
		c.dc.Push()
		c.dc.DrawRoundedRectangle(tx, c.h*0.82-th, tw, th, tw/2)
		c.dc.Clip()
		c.dc.DrawRectangle(tx, c.h*0.82-th*c.rnd(0.35, 0.75), tw, th)
		c.dc.Fill()
		c.pop()
		c.dc.SetLineWidth(4)
		c.set(rgb{255, 255, 255}, 0.65)
		c.dc.DrawRoundedRectangle(tx, c.h*0.82-th, tw, th, tw/2)
		c.dc.Stroke()
	}
}
