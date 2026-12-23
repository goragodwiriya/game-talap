package main

import (
	"fmt"
	"image/color"
	"math"
)

// ---------- วาดเกมตุ๊กตุ๊กซิ่ง ----------

var rcCol = [4]color.RGBA{cP[0], cP[1], rgb(0x7ad860), rgb(0x60b0ff)}

func (g *raceGame) col(i int) color.RGBA { return rcCol[i] }

type rcDeco struct {
	x, y float64
	kind int
}

var rcDecos [][]rcDeco

func init() {
	pal4 := [][4]uint32{ // หญ้า หญ้าเข้ม ถนน ขอบถนน
		{0x7cc456, 0x4e9c48, 0x8a8494, 0xe8d8b0},
		{0x86c06a, 0x4a9080, 0x9c8470, 0xf0e0b8},
		{0x3a4c80, 0x24305c, 0x5c5880, 0xb8a8d8},
		{0xe8b070, 0xc07c50, 0x8c7080, 0xffe8c0},
	}
	for n := range rcTracks {
		n := n
		tr := rcRoads[n]
		c0, c1, rd, sh := hx(pal4[n][0]), hx(pal4[n][1]), hx(pal4[n][2]), hx(pal4[n][3])
		const gw, gh = int(W/2) + 2, int(rcH/2) + 2
		var dg []float32
		var ig []int16
		raster(fmt.Sprint("road", n), W, rcH, 3, func(x, y float64) (F3, float64) {
			if dg == nil {
				dg, ig = make([]float32, gw*gh), make([]int16, gw*gh)
				for j := 0; j < gh; j++ {
					for i := 0; i < gw; i++ {
						d, k := tr.dist(float64(i*2), float64(j*2))
						dg[j*gw+i], ig[j*gw+i] = float32(d), int16(k)
					}
				}
			}
			u, v := x/2, y/2
			i, j := int(u), int(v)
			fu, fv := u-float64(i), v-float64(j)
			at := func(i, j int) float64 { return float64(dg[j*gw+i]) }
			d := (at(i, j)*(1-fu)+at(i+1, j)*fu)*(1-fv) + (at(i, j+1)*(1-fu)+at(i+1, j+1)*fu)*fv
			k := int(ig[int(v+0.5)*gw+int(u+0.5)])
			nz := vnoise(x*0.05, y*0.05)*0.6 + vnoise(x*0.35, y*0.35)*0.4
			c := c0.mix(c1, clamp(nz*1.5-0.35, 0, 1))
			if t := vnoise(x*1.3, y*0.7+30); t > 0.75 {
				c = c.mix(F3{1, 1, 0.8}, (t-0.75)*0.9)
			}
			edge := func(r float64) float64 { return clamp((r-d)*3+0.5, 0, 1) }
			c = c.mix(hx(0x201828), 0.35*clamp(1-(d-rcHalf-4)/7, 0, 1)) // เงาข้างถนน
			c = c.mix(sh.mix(c1, 0.25*nz), edge(rcHalf+4.5))
			// ขอบทางแดงขาวตรงโค้ง
			if abs(tr.k[k]) > 0.3 {
				q := hx(0xfff8f0)
				if k/2%2 == 0 {
					q = hx(0xe84848)
				}
				c = c.mix(q, edge(rcHalf+2.4))
			}
			r := rd.mix(F3{1, 1, 1}, 0.10*(vnoise(x*1.6, y*1.6)-0.3)+0.10*(1-d/rcHalf))
			r = r.mix(hx(0x2c2438), 0.22*math.Pow(clamp(d/rcHalf, 0, 1), 3))
			c = c.mix(r, edge(rcHalf))
			if d < 1.5 && k%8 < 4 {
				c = c.mix(hx(0xfff4d0), 0.7*clamp((1.5-d)*2, 0, 1))
			}
			// เส้นสตาร์ตลายหมากรุก
			a := tr.a[0]
			dx, dy := x-tr.p[0][0], y-tr.p[0][1]
			f, l := dx*math.Cos(a)+dy*math.Sin(a), -dx*math.Sin(a)+dy*math.Cos(a)
			if abs(f) < 4 && abs(l) < rcHalf {
				q := hx(0xffffff)
				if (int(f/2+20)+int(l/2+50))%2 == 0 {
					q = hx(0x241c30)
				}
				c = q
			}
			return c, 1
		})
		var ds []rcDeco
		for i := 0; i < 500 && len(ds) < 34; i++ {
			x, y := 6+hash2(i, n*7+1)*(W-12), 8+hash2(i, n*7+2)*(rcH-16)
			if d, _ := tr.dist(x, y); d < rcHalf+17 {
				continue
			}
			ok := true
			for _, o := range ds {
				ok = ok && math.Hypot(o.x-x, o.y-y) > 19
			}
			if ok {
				ds = append(ds, rcDeco{x, y, int(hash2(i, n*7+3) * 10)})
			}
		}
		rcDecos = append(rcDecos, ds)
	}
	// ตุ๊กตุ๊กมองจากบน หันหัวไปทางขวา
	body := [4]Mat{mTeam[0], mTeam[1], mt(0x226a3a, 0x6cc04a, 0xe0f890, 3).Spec(0.5), mt(0x16305e, 0x3c78c4, 0xa8e0ff, 3).Spec(0.6)}
	for i := range body {
		m := body[i]
		def("tuk"+num(i), -12, -9, 13, 9, func(p *Paint) {
			for _, w := range [][2]float64{{-6, -6.2}, {-6, 6.2}} {
				p.Add(box(w[0], w[1], 3, 1.7, 0.8), mTread)
			}
			p.Add(box(8.6, 0, 2.6, 1.3, 0.7), mTread)
			p.Add(join(1.5, box(-3.4, 0, 6.6, 5.8, 2), ell(4.6, 0, 5.8, 4, 0)), m)
			p.Add(box(4, 0, 1.2, 3.8, 0.8), mt(0x3c70a0, 0xa0dcf8, 0xf0ffff, 1).Spec(0.8)) // กระจกหน้า
			p.Add(box(-3.6, 0, 5.4, 4.8, 1.4), mt(0xb06a20, 0xffc848, 0xfff4b0, 2).Spec(0.4))
			for _, y := range []float64{-3, 0, 3} {
				p.Add(limb(-8, y, 0.8, y, 0.6, 0.6), m)
			}
			for _, s := range []float64{-1, 1} {
				p.Add(circ(9.4, s*2.4, 1.1), mt(0xffe890, 0xfffce0, 0xffffff, 0))
				p.Add(box(-10.2, s*4, 0.6, 1.1, 0.4), mRed)
			}
		})
	}
	def("i_chili", -8, -9, 8, 9, func(p *Paint) {
		p.Add(join(1.4, limb(-1, -3.4, 1.6, 1, 2.9, 2.6), limb(1.6, 1, -2.6, 6.6, 2.4, 0.4)), mt(0x9c1020, 0xf03828, 0xffa888, 2.6).Spec(1))
		p.Add(join(0.6, ell(-1.4, -5, 2.8, 1.5, 0), limb(-1.4, -5, 0.6, -7.8, 0.8, 0.6)), gLeaf)
	})
	def("i_peel", -9, -9, 9, 8, func(p *Paint) {
		y := mt(0xb87818, 0xffd840, 0xffffa8, 1.8).Spec(0.5)
		for _, a := range []float64{0.3, 1.57, 2.84, -2.2, -0.9} {
			p.Add(join(1, limb(0, -0.6, math.Cos(a)*4, math.Sin(a)*3.4-0.6, 1.8, 1.7), limb(math.Cos(a)*4, math.Sin(a)*3.4-0.6, math.Cos(a)*7, math.Sin(a)*5.6, 1.6, 0.5)), y)
		}
		p.Add(limb(0, -1, 0.4, -5.6, 1.6, 1), y)
		p.Add(circ(0.4, -5.8, 1), mWoodD)
	})
	def("i_flag", -8, -9, 8, 9, func(p *Paint) {
		p.Add(limb(-4.6, -7, -4.6, 7.4, 0.9, 0.9), mWood)
		p.Add(box(1, -2.8, 5.4, 4, 0.6), mGlassW)
		for i := 0; i < 8; i++ {
			if (i%4+i/4)%2 == 0 {
				p.Add(box(-3+float64(i%4)*2.7, -4.8+float64(i/4)*4, 1.35, 2, 0), mInk)
			}
		}
	})
	def("rcbox", -9, -9, 9, 9, func(p *Paint) { // กล่องของขวัญ
		p.Add(box(0, 0, 6.6, 6.6, 1.8), mt(0xa02c78, 0xf460a8, 0xffc8e4, 4).Spec(0.7))
		p.Add(box(0, 0, 1.4, 6.6, 0.4), mGold)
		p.Add(box(0, 0, 6.6, 1.4, 0.4), mGold)
		for _, s := range []float64{-1, 1} {
			p.Add(ell(s*2.6, -1.2, 2.6, 1.5, s*0.5), mGold)
		}
		p.Add(circ(0, 0, 1.4), mGold)
	})
	for i, k := range [][2]uint32{{0xf05048, 0xfff4e0}, {0x40a0e0, 0xfff4e0}, {0xf0b030, 0xe85888}} {
		a, b := k[0], k[1]
		def("brolly"+num(i), -13, -13, 13, 13, func(p *Paint) { // ร่มแผงลอยมองจากบน
			tn := func(v uint32) Mat {
				q := tone(rgb(v), 0.6)
				return mt(uint32(q.R)<<16|uint32(q.G)<<8|uint32(q.B), v, 0xffffff, 9)
			}
			p.Add(circ(0, 0, 11.4), tn(a))
			for j := 0; j < 8; j += 2 {
				t0, t1 := float64(j)*math.Pi/4, float64(j+1)*math.Pi/4
				w := poly(0, 0, 0, math.Cos(t0)*17, math.Sin(t0)*17, math.Cos(t1)*17, math.Sin(t1)*17)
				p.Add(both(circ(0, 0, 11.4), w), tn(b).A(0.9))
			}
			p.Add(circ(0, 0, 1.6), mGold)
		})
	}
	def("stupa", -26, -56, 26, 8, func(p *Paint) {
		p.Add(ell(0, 0, 24, 6, 0), mt(0x6e6480, 0xb9aec6, 0xf2ecf4, 2))
		chedi(p, 0, 0, 0.9, mt(0xa8602c, 0xf4bc50, 0xfffbd0, 7).Spec(0.6))
	})
}

func (g *raceGame) Draw(c *Canvas) {
	c.Cam(0, 0)
	c.Rect(0, 0, W, rcTop, rgb(0x2a2048))
	c.Cam(0, -rcTop)
	c.Spr(fmt.Sprint("road", g.tr), 0, 0, SprOp{})
	for _, s := range g.skid {
		a := clamp(1-(float64(g.t)-s[2])/260, 0, 1)
		c.Disc(s[0], s[1], 1.6, alpha(cInk, 0.32*a))
	}
	night := g.tr == 2
	for i, d := range rcDecos[g.tr] {
		switch {
		case d.kind < 5:
			c.Shade(d.x+4, d.y+5, 11, 9, 0.5)
			o := SprOp{Scale: 0.86, Ang: math.Sin(float64(g.st)/40+d.x) * 0.04}
			if night {
				o.Tint = rgb(0x8090c8)
			}
			if g.tr == 3 {
				o.Tint = rgb(0xffd8a8)
			}
			c.Spr("foliage"+num(d.kind%3), d.x, d.y, o)
		case d.kind < 7:
			c.Shade(d.x+3, d.y+4, 8, 6, 0.5)
			c.Spr("rock"+num(d.kind%3), d.x, d.y, SprOp{Scale: 0.9})
		default:
			c.Shade(d.x+4, d.y+6, 12, 10, 0.55)
			c.Spr("brolly"+num(i%3), d.x, d.y, SprOp{Scale: 0.82})
		}
	}
	if g.tr == 3 {
		c.Shade(243, 128, 24, 9, 0.6)
		c.Spr("stupa", 240, 126, SprOp{Scale: 0.5})
	}
	for _, p := range g.peel {
		c.Shade(p.x+1, p.y+2, 6, 4, 0.5)
		c.Spr("i_peel", p.x, p.y, SprOp{Scale: 0.8})
	}
	for i, b := range g.box {
		if b.wait > 0 {
			continue
		}
		s := 0.84 + 0.05*math.Sin(float64(g.st)/9+float64(i))
		c.Shade(b.x+1, b.y+5, 7, 4, 0.5)
		c.Glow(b.x, b.y, 16, cGold, 0.4)
		c.Spr("rcbox", b.x, b.y, SprOp{Scale: s, Ang: math.Sin(float64(g.st)/22+float64(i)) * 0.2})
	}
	for i := 3; i >= 0; i-- {
		g.drawCar(c, i)
	}
	g.fx.Draw(c)
	c.Cam(0, 0)
	if night {
		c.Rect(0, rcTop, W, H, alpha(rgb(0x182058), 0.18))
	}
	c.Glow(60, 40, 260, rgb(0xffeaa0), 0.10)
	c.Spr("vig", 0, 0, SprOp{Tint: rgb(0x140c30), Alpha: 0.8})
	c.Box(0, rcTop-2, W, 2.6, 0, rgb(0x6c5a98), rgb(0x2c2050), 0, cInk, 0)
	g.hud(c)
	if g.state == 0 && g.st > 20 { // ไฟสตาร์ต
		c.Panel(196, 64, 88, 34, rgb(0x3c2f68), cGold)
		for k := 0; k < 3; k++ {
			x := 216 + float64(k)*24
			on := g.st > 60+k*40
			cl := rgb(0x4c3c50)
			if on {
				cl = []color.RGBA{rgb(0xff4c40), rgb(0xffa030), rgb(0xffe040)}[k]
				c.Glow(x, 81, 26, cl, 0.8)
			}
			c.Disc(x, 81, 9, cInk)
			c.Disc(x, 81, 7.6, cl)
			c.Disc(x-2, 78.5, 2.4, alpha(cWhite, 0.5))
		}
		banner(c, fmt.Sprintf(T("สนาม %d  %s", "Race %d  %s"), g.tr+1, tt(rcTracks[g.tr].name)), T("กด A ค้างเพื่อเร่ง ซ้ายขวาเพื่อเลี้ยว B ใช้ของ", "Hold A to drive, left/right to steer, B uses your item"))
	}
	if g.state == 1 && g.st < 50 {
		c.Text(T("ไป!", "GO!"), 240, 150, 40-float64(g.st)*0.2, cGold, alCenter)
	}
	if g.state == 2 && !c.quiet {
		g.table(c)
	}
}

func (g *raceGame) driver(c *Canvas, i int) string {
	if g.human(i) {
		if i == 1 && c.who == plCPU {
			return T("เครื่อง", "Computer")
		}
		if i == 1 {
			return T("ผู้เล่น 2", "Player 2")
		}
		return T("ผู้เล่น 1", "Player 1")
	}
	return [4]string{"", T("ยุงซิ่ง", "Zoomquito"), T("ตั๊กแตนเทอร์โบ", "Turbo Hopper"), T("ด้วงสายฟ้า", "Bolt Beetle")}[i]
}

// table ตารางผลหลังจบแต่ละสนาม
func (g *raceGame) table(c *Canvas) {
	k := clamp(float64(g.st)/14, 0, 1)
	x, y := 125.0, 74-(1-k)*20
	c.Box(x, y+3, 230, 124, 14, alpha(cInk, 0.7*k), alpha(cInk, 0.7*k), 0, cInk, 12)
	c.Box(x, y, 230, 124, 14, alpha(rgb(0x5a3c8c), 0.94*k), alpha(rgb(0x241848), 0.96*k), 1.8, cGold, 0)
	c.Text(tt(rcTracks[g.tr].name), 240, y+19, 14, cGold, alCenter)
	for i, j := range g.order() {
		yy := y + 40 + float64(i)*20
		q := &g.c[j]
		c.Text(num(i+1), x+20, yy, 13, []color.RGBA{cGold, pal['l'], rgb(0xf0a060), pal['g']}[i], alCenter)
		c.Spr("tuk"+num(j), x+42, yy-4, SprOp{Scale: 0.9})
		c.Text(g.driver(c, j), x+60, yy, 11.5, rcCol[j], alLeft)
		c.Text(fmt.Sprintf("+%d", []int{5, 3, 2, 1}[i]), x+172, yy, 11, cWhite, alRight)
		c.Text(num(q.pts), x+214, yy, 13, cGold, alRight)
	}
}

func (g *raceGame) hud(c *Canvas) {
	for i := 0; i < 2; i++ {
		if !g.human(i) {
			continue
		}
		q := &g.c[i]
		lap := min(rcLaps, max(1, floorDiv(q.prog, len(g.road.p))+1))
		it := []hudItem{{icon: "i_flag", txt: fmt.Sprintf("%d/%d", lap, rcLaps)}, {icon: "gem1", txt: fmt.Sprintf(T("ที่ %d", "P%d"), max(1, q.place))}, {icon: "i_star", txt: num(q.pts)}}
		hud(c, i, 1, it, "")
		x := 176.0
		if i == 1 {
			x = W - 176
		}
		c.Panel(x-11, 3, 22, 22, rgb(0x3c2f68), rcCol[i])
		ic := map[byte]string{'p': "i_chili", 'b': "i_peel", 's': "i_shield"}[q.item]
		if q.roll > 0 {
			ic = []string{"i_chili", "i_peel", "i_shield"}[g.t/4%3]
		}
		if ic != "" {
			c.Glow(x, 14, 16, cGold, 0.35)
			c.Spr(ic, x, 14, SprOp{Scale: 1})
		}
	}
	c.Text(fmt.Sprintf(T("สนาม %d/%d", "Race %d/%d"), g.tr+1, len(rcTracks)), 240, 13, 9, cGold, alCenter)
	c.Text(tt(rcTracks[g.tr].name), 240, 24, 9, cWhite, alCenter)
}

func (g *raceGame) drawCar(c *Canvas, i int) {
	q := &g.c[i]
	cs, sn := math.Cos(q.a), math.Sin(q.a)
	c.Shade(q.x+2, q.y+3, 9, 7, 0.65)
	if g.tr == 2 { // ไฟหน้าส่องตอนกลางคืน
		c.Glow(q.x+cs*20, q.y+sn*20, 20, rgb(0xfff0b0), 0.45)
	}
	if q.boost > 0 {
		f := 1 + 0.2*math.Sin(float64(g.t))
		c.Glow(q.x-cs*13, q.y-sn*13, 18, rgb(0xff7a20), 0.9)
		c.Spr("puff", q.x-cs*13, q.y-sn*13, SprOp{Scale: 0.6 * f, Ang: float64(g.t)})
	}
	if q.inv > 0 && q.spin == 0 && q.inv/4%2 == 0 {
		c.Spr("tuk"+num(i), q.x, q.y, SprOp{Ang: q.a, Alpha: 0.5, Scale: 0.92})
	} else {
		c.Spr("tuk"+num(i), q.x, q.y, SprOp{Ang: q.a, Scale: 0.92})
	}
	if g.human(i) { // คนขับโผล่บนหลังคา
		c.Hero(i, q.x-cs*3, q.y-sn*3+6, HeroPose{Head: true, Scale: 0.46, KO: q.spin > 0, Face: sgn(math.Round(cs * 2))})
	} else {
		n := [4]string{"", "fly", "hopper", "beetle"}[i]
		c.Spr(n, q.x-cs*3, q.y-sn*3+map[int]float64{2: 4}[i], SprOp{Scale: 0.42, Flip: cs < 0})
	}
	if q.shield > 0 && (q.shield > 90 || q.shield/6%2 == 0) {
		c.Bubble(q.x, q.y, 13, g.t)
	}
	if g.state == 0 && g.human(i) {
		c.Glow(q.x, q.y, 26, rcCol[i], 0.4+0.3*math.Sin(float64(g.st)/6))
		c.Text(g.driver(c, i), q.x, q.y+rcTop-14, 8.5, rcCol[i], alCenter)
	}
}

func raceLabel(c *Canvas, x, y float64, t int) {
	c.Rect(x, y, 90, 60, rgb(0x6cb850))
	c.Spr("foliage0", x+76, y+10, SprOp{Scale: 0.9})
	c.Spr("foliage1", x+8, y+52, SprOp{Scale: 0.8})
	for i := -1; i < 12; i++ {
		px := x + float64(i)*9
		cl := cWhite
		if i%2 == 0 {
			cl = rgb(0xe84848)
		}
		for _, d := range []float64{12, 44} {
			c.Line(px, y+d+float64(i)*0.2, px+9, y+d+float64(i+1)*0.2, 4, cl)
		}
	}
	c.Rect(x, y+14, 90, 30, rgb(0x7c7688))
	o := math.Mod(float64(t)*1.6, 18)
	for i := -1.0; i < 6; i++ {
		c.Line(x+i*18-o+18, y+29, x+i*18-o+27, y+29, 1.4, rgb(0xfff0c0))
	}
	a := math.Sin(float64(t)/20) * 5
	for i, q := range [][2]float64{{50 + a, 22}, {30 - a, 37}} {
		px, py := x+q[0], y+q[1]
		c.Shade(px+1, py+3, 13, 8, 0.6)
		c.Spr("tuk"+num(i), px, py, SprOp{Scale: 1.3, Ang: math.Sin(float64(t)/9+float64(i)) * 0.05})
		c.Hero(i, px-4, py+8, HeroPose{Head: true, Scale: 0.6, Face: 1})
		if i == 0 && t/40%2 == 0 {
			c.Glow(px-20, py, 14, rgb(0xff7a20), 0.9)
			c.Spr("puff", px-19, py, SprOp{Scale: 0.7, Ang: float64(t)})
		}
	}
}
