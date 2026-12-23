package main

import (
	"fmt"
	"math"
)

// ---------- วาดเกมตุ๊กตุ๊กซิ่ง ----------

// พื้นถนน กว้างหนึ่งจอพอดีและต่อกันได้ทั้งซ้ายขวา จึงเลื่อนวนได้ไม่รู้จบ
var rcLook = []struct {
	grass, dark, road, edge uint32
	tint                    uint32 // สีของต้นไม้ข้างทาง
	deco                    string // f พุ่มไม้ r หิน b ร่ม s เจดีย์ h กองฟาง
}{
	{0x8ccc58, 0x58a448, 0x9c8c88, 0xe8d8a8, 0xffffff, "fffhhr"},
	{0x7cc070, 0x4a9468, 0x908a98, 0xf0e0b8, 0xffffff, "ffffrb"},
	{0xe0bc84, 0xc89a68, 0x8c8494, 0xfff0d0, 0xfff0d0, "bbbbfr"},
	{0x4e9c5c, 0x2c6c4c, 0x7c7c88, 0xc8c090, 0xa8d8b0, "ffffff"},
	{0x3a4c80, 0x24305c, 0x5c5880, 0xb8a8d8, 0x8090c8, "bbffbs"},
	{0xecb070, 0xc4784c, 0x907488, 0xffe8c0, 0xffd8a8, "ffhsfr"},
}

func init() {
	const top, bot = rcY0 - 30, rcY1 - 30 // ภาพเริ่มใต้แถบสถานะ
	for n, k := range rcLook {
		n := n
		c0, c1, rd, sh := hx(k.grass), hx(k.dark), hx(k.road), hx(k.edge)
		wrap := func(f func(x, y float64) float64, x, y float64) float64 { // ลบรอยต่อซ้ายขวา
			t := clamp((x-(W-70))/70, 0, 1)
			return f(x, y)*(1-t) + f(x-W, y)*t
		}
		big := func(x, y float64) float64 { return vnoise(x*0.05+40, y*0.05)*0.6 + vnoise(x*0.35+400, y*0.35)*0.4 }
		fine := func(x, y float64) float64 { return vnoise(x*1.3+900, y*0.8+30) }
		raster(fmt.Sprint("road", n), W, 240, 3, func(x, y float64) (F3, float64) {
			nz, fz := wrap(big, x, y), wrap(fine, x, y)
			c := c0.mix(c1, clamp(nz*1.5-0.35, 0, 1))
			if fz > 0.74 {
				c = c.mix(F3{1, 1, 0.8}, (fz-0.74)*0.9)
			}
			if n == 0 && (y < 26 || y > 214) && int(x/8)%2 == 0 { // แถวกล้าข้าว
				c = c.mix(hx(0x3c9440), 0.28*clamp(1-abs(math.Mod(x, 8)-4)/4, 0, 1)*2)
			}
			if n == 1 { // คลองด้านล่าง
				e := y - 219 - 2*math.Sin(x/W*2*math.Pi*3)
				c = c.mix(hx(0xf0e0b0), clamp(e+4, 0, 1)*0.8)
				w := hx(0x3c9cc8).mix(hx(0xb8f0f8), clamp(math.Sin(x/W*2*math.Pi*12+y*0.9)*2-1.2, 0, 1)*0.7)
				c = c.mix(w, clamp(e, 0, 1))
			}
			d := math.Max(top-y, y-bot) // ระยะพ้นขอบถนน ติดลบคืออยู่ในถนน
			c = c.mix(hx(0x201828), 0.35*clamp(1-(d-4)/6, 0, 1))
			c = c.mix(sh.mix(c1, 0.25*nz), clamp((4.5-d)*3, 0, 1))
			r := rd.mix(F3{1, 1, 1}, 0.12*(fz-0.3)+0.05)
			r = r.mix(hx(0x2c2438), 0.25*clamp(1+d/12, 0, 1))
			c = c.mix(r, clamp(-d*3+0.5, 0, 1))
			if e := abs(d + 3); e < 1.3 {
				c = c.mix(hx(0xfff4d0), 0.75*clamp((1.3-e)*2, 0, 1))
			}
			for l := 1.0; l < 4; l++ { // เส้นแบ่งเลน
				if e := abs(y - top - l*rcLane); e < 1.4 && int(x/20)%2 == 0 {
					c = c.mix(hx(0xfff4d0), 0.55*clamp((1.4-e)*2, 0, 1))
				}
			}
			return c, 1
		})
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
	def("cone", -8, -13, 8, 7, func(p *Paint) {
		o := mt(0xa83c10, 0xff7a28, 0xffc890, 2.4).Spec(0.6)
		p.Add(box(0, 3.6, 6.4, 2.2, 1.2), mt(0x8c3010, 0xe86020, 0xffb070, 1.4))
		p.Add(poly(0.8, -4.2, 3, -1, -10.4, 1, -10.4, 4.2, 3), o)
		p.Add(both(poly(0.8, -4.2, 3, -1, -10.4, 1, -10.4, 4.2, 3), box(0, -3.4, 6, 1.5, 0)), mWhite)
	})
	def("block", -7, -37, 7, 37, func(p *Paint) { // แผงกั้นสองช่อง
		for _, y := range []float64{-26, 26} {
			p.Add(box(0, y, 5.6, 2.2, 1), mWoodD)
		}
		p.Add(box(0, 0, 3.4, 34, 1.4), mWhite)
		for i := -3.0; i <= 3; i++ {
			p.Add(both(box(0, 0, 3.4, 34, 1.4), poly(0, -4, i*10-5, 4, i*10-1, 4, i*10+4, -4, i*10)), mRed)
		}
		for _, y := range []float64{-33, 33} {
			p.Add(circ(0, y, 2.6), mt(0xc06010, 0xffc030, 0xfff8c0, 2).Spec(1))
		}
	})
	def("truck", -28, -13, 27, 13, func(p *Paint) { // รถสองแถวขนทุเรียน มองจากบน
		for _, x := range []float64{-16, 14} {
			for _, y := range []float64{-9.6, 9.6} {
				p.Add(box(x, y, 4, 1.7, 0.8), mTread)
			}
		}
		b := mt(0x14586c, 0x30a8b8, 0xb0f8f0, 3).Spec(0.6)
		p.Add(box(0, 0, 25, 9.4, 3), b)
		p.Add(box(-9, 0, 14.4, 7.6, 1), mWoodD)
		for i, q := range [][2]float64{{-19, -3.4}, {-12, -3.8}, {-5, -3.2}, {1, -3.8}, {-18, 3.6}, {-11, 3.4}, {-4, 3.8}, {1.4, 3}} {
			p.Add(rough(circ(q[0], q[1], 3.7), 0.7, 2.4), mt(0x4c6018, 0xa8b838, 0xf0f088, 2.4+float64(i%2)*0.4))
		}
		p.Add(box(14, 0, 2, 7, 1), mt(0x3c70a0, 0xa0dcf8, 0xf0ffff, 1).Spec(0.8))
		p.Add(box(9.4, 0, 3, 7.4, 1.2), b)
		for _, s := range []float64{-1, 1} {
			p.Add(circ(24.4, s*6, 1.3), mt(0xffe890, 0xfffce0, 0xffffff, 0))
			p.Add(box(-25.4, s*6.6, 0.7, 1.4, 0.4), mRed)
		}
	})
	def("kwai", -19, -12, 20, 12, func(p *Paint) { // ควายมองจากบน หันหัวไปทางขวา
		m := mt(0x2c2838, 0x6c6478, 0xb4a8b8, 5).Spec(0.25)
		p.Add(limb(-14, 0, -18, 2, 0.8, 0.6), m)
		p.Add(join(2.4, ell(-5, 0, 10.4, 7.4, 0), ell(4, 0, 6, 5.6, 0)), m)
		for _, s := range []float64{-1, 1} { // เขาโค้งไปด้านหลัง
			p.Add(join(0.8, limb(10.4, s*2.6, 9, s*8, 1.5, 1.2), limb(9, s*8, 3.6, s*10.6, 1.2, 0.4)), mt(0x6c5c50, 0xd8c8a8, 0xfff8e0, 1.4).Spec(0.5))
			p.Add(ell(8, s*5, 2.6, 1.3, s*-0.5), mt(0x6c4450, 0xc88c90, 0xf0c0b8, 1))
		}
		p.Add(join(1.6, ell(11, 0, 4.4, 3.8, 0), ell(15.4, 0, 2.8, 2.8, 0)), m)
		p.Add(ell(17, 0, 1.3, 2, 0), mt(0x503848, 0x907080, 0xd0b0b8, 1))
		for _, s := range []float64{-1, 1} {
			p.Add(circ(12, s*2.6, 1.2), mWhite)
			p.Add(circ(12.4, s*2.6, 0.7), mInk)
		}
	})
	def("hay", -14, -14, 14, 14, func(p *Paint) {
		p.Add(rough(circ(0, 0, 11), 0.9, 1.6), mt(0xa87820, 0xf0c850, 0xfff8b0, 8))
		p.Add(rough(circ(0, 0, 5), 0.6, 2), mt(0xc89030, 0xffe070, 0xfffcd0, 4))
		p.Add(circ(0, 0, 1.2), mWoodD)
	})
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
	lk := rcLook[g.road]
	c.Rect(0, 0, W, 31, rgb(0x2a2048))
	if g.shake > 0 {
		c.ShX, c.ShY = float64(g.st%3-1), float64(g.st/2%3-1)
	}
	off := math.Mod(g.d, W)
	bg := fmt.Sprint("road", g.road)
	c.Spr(bg, W-off-0.3, 30, SprOp{})
	c.Spr(bg, -off, 30, SprOp{})
	night := g.road == 4
	tint := rgb(lk.tint)
	for k := int(g.d/52) - 1; k <= int((g.d+W)/52)+1; k++ { // ของข้างทาง
		for s := 0; s < 2; s++ {
			h := hash2(k*2+s, g.road*7+3)
			x := float64(k)*52 + h*30 - g.d + 10
			y := 49 + hash2(k, s+9)*3
			if s == 1 {
				y = 250 + hash2(k, s+5)*8
				if g.road == 1 { // ฝั่งคลองปล่อยโล่ง
					continue
				}
			}
			kind := lk.deco[int(h*97)%len(lk.deco)]
			sw := math.Sin(float64(g.st)/40+float64(k)) * 0.04
			switch kind {
			case 'f':
				c.Shade(x+4, y+5, 13, 10, 0.5)
				c.Spr("foliage"+num(int(h*31)%3), x, y, SprOp{Ang: sw, Tint: tint})
			case 'r':
				c.Shade(x+3, y+4, 9, 7, 0.5)
				c.Spr("rock"+num(int(h*31)%3), x, y, SprOp{Tint: tint})
			case 'h':
				c.Shade(x+3, y+4, 13, 11, 0.5)
				c.Spr("hay", x, y, SprOp{Tint: tint, Scale: 0.9})
			case 'b':
				c.Shade(x+4, y+6, 14, 11, 0.55)
				c.Spr("brolly"+num(int(h*31)%3), x, y, SprOp{Tint: tint})
				if night {
					c.Glow(x, y, 30, rgb(0xffb050), 0.4)
				}
			case 's':
				if s == 0 {
					c.Spr("stupa", x, y+16, SprOp{Scale: 0.62, Tint: tint})
				}
			}
		}
	}
	for _, m := range []float64{g.long / 2, g.long} { // เส้นครึ่งทางและเส้นชัย
		x := m - g.d + 90
		if g.vs && m != g.long || x < -20 || x > W+20 {
			continue
		}
		if m != g.long {
			c.Rect(x-3, rcY0+1, 6, rcLane*4-2, alpha(cGold, 0.75))
			continue
		}
		for i := 0; i < 20; i++ {
			for j := 0; j < 2; j++ {
				cl := rgb(0xfffaf0)
				if (i+j)%2 == 0 {
					cl = rgb(0x241c30)
				}
				c.Rect(x+float64(j)*8-8, rcY0+float64(i)*8, 8, 8, cl)
			}
		}
	}
	tm := float64(g.st)
	for i, e := range g.it {
		if e.kind == 's' {
			c.Shade(e.x+1, e.y+4, 5, 3, 0.4)
			c.Glow(e.x, e.y, 11, cGold, 0.35)
			c.Spr("i_star", e.x, e.y+math.Sin(tm/9+float64(i))*1.2, SprOp{Scale: 0.85})
			continue
		}
		c.ItemIcon(map[byte]string{'h': "i_heart", 'p': "i_chili", 'g': "i_shield"}[e.kind], e.x, e.y, g.st)
	}
	for i := range g.ob {
		if o := &g.ob[i]; o.kind != 'b' {
			g.drawOb(c, o)
		}
	}
	for i := range g.ob {
		if o := &g.ob[i]; o.kind == 'b' {
			g.drawOb(c, o)
		}
	}
	for _, air := range []bool{false, true} {
		for p := range g.c {
			if q := &g.c[p]; !q.out && (q.air > 0) == air {
				g.drawCar(c, p)
			}
		}
	}
	g.fx.Draw(c)
	c.ShX, c.ShY = 0, 0
	if night {
		c.Rect(0, 30, W, H-30, alpha(rgb(0x182058), 0.16))
	}
	if g.road == 5 {
		c.Rect(0, 30, W, H-30, alpha(rgb(0xff7030), 0.07))
	}
	c.Glow(60, 40, 260, rgb(0xffeaa0), 0.10)
	c.Spr("vig", 0, 0, SprOp{Tint: rgb(0x140c30), Alpha: 0.7})
	c.Box(0, 28, W, 2.6, 0, rgb(0x6c5a98), rgb(0x2c2050), 0, cInk, 0)
	g.hud(c)
	switch {
	case g.state == 0:
		s := T("ขึ้นลงเพื่อหลบ   A กระโดด   B บีบแตร", "Up/down to dodge   A hops   B honks")
		banner(c, fmt.Sprintf(T("เส้นทาง %d  %s", "Road %d  %s"), g.road+1, tt(rcRoads[g.road].name)), s)
	case g.state == 1 && g.st < 50:
		c.Text(T("ไป!", "GO!"), 240, 150, 40-float64(g.st)*0.2, cGold, alCenter)
	case g.state == 2 && g.vs:
		s := T("เสมอกัน", "A tie")
		if g.last < 2 {
			s = fmt.Sprintf(T("%s เข้าเส้นชัยก่อน", "%s wins this road"), g.driver(c, g.last))
		}
		banner(c, s, fmt.Sprintf("%d : %d", g.c[0].won, g.c[1].won))
	case g.state == 2:
		banner(c, T("ถึงแล้ว!", "You made it!"), T("เก็บหัวใจเต็มแล้วไปต่อ", "Hearts refilled, on to the next road"))
	case g.state == 3:
		s := T("จบการเดินทาง", "End of the road")
		if g.retry > 0 {
			s = fmt.Sprintf(T("ลองเส้นทางนี้ใหม่ได้อีก %d ครั้ง", "Try this road again, %d left"), g.retry)
		}
		banner(c, T("รถพังหมดแล้ว", "Out of hearts"), s)
	}
}

func (g *raceGame) driver(c *Canvas, i int) string {
	if i == 1 && c.who == plCPU {
		return T("เครื่อง", "Computer")
	}
	return fmt.Sprintf(T("ผู้เล่น %d", "Player %d"), i+1)
}

func (g *raceGame) drawOb(c *Canvas, o *rcObs) {
	switch o.kind {
	case 'c':
		c.Shade(o.x+2, o.y+3, 7, 3.5, 0.6)
		c.Spr("cone", o.x, o.y, SprOp{Scale: 1.05})
	case 'k':
		c.Shade(o.x+2, o.y+4, 11, 9, 0.6)
		c.Spr("crate", o.x-9, o.y-9, SprOp{Scale: 1.12})
	case 'r':
		c.Shade(o.x+2, o.y+4, 11, 8, 0.6)
		c.Spr("rock"+num(o.look%3), o.x, o.y, SprOp{Scale: 1.15})
	case 'p':
		c.Shade(o.x+1, o.y+2, 7, 5, 0.5)
		c.Spr("i_peel", o.x, o.y, SprOp{Scale: 1.1})
	case 'w':
		c.Shade(o.x+4, o.y+3, 5, 36, 0.55)
		c.Spr("block", o.x, o.y, SprOp{})
	case 'b':
		a := math.Pi / 2 * sgn(o.vy)
		w := math.Sin(float64(g.st)/9) * 0.05
		if o.run > 0 {
			w = math.Sin(float64(g.st)/2) * 0.1
			c.Text("!", o.x+13, o.y-8, 15, cGold, alCenter)
		}
		c.Shade(o.x+3, o.y+3, 11, 17, 0.6)
		c.Spr("kwai", o.x, o.y, SprOp{Ang: a + w})
	default:
		n, l := "truck", 27.0
		if o.kind == 't' {
			n, l = "tuk"+num(2+o.look%2), 19
		}
		a := clamp((o.ty-o.y)*0.03, -0.3, 0.3)
		c.Shade(o.x+3, o.y+5, l, 11, 0.6)
		if g.road == 4 {
			c.Glow(o.x+l+16, o.y, 26, rgb(0xffd070), 0.22)
		}
		sc := 1.0
		if o.kind == 't' {
			sc = 1.5
		}
		c.Spr(n, o.x, o.y, SprOp{Ang: a, Scale: sc})
		if o.kind == 't' {
			c.Spr([]string{"fly", "beetle"}[o.look%2], o.x-6, o.y, SprOp{Scale: 0.68})
		}
	}
}

func (g *raceGame) drawCar(c *Canvas, p int) {
	q := &g.c[p]
	z := 0.0
	if q.air > 0 {
		z = math.Sin(float64(q.air)/rcAir*math.Pi) * 20
	}
	c.Shade(q.x+3+z*0.3, q.y+5+z*0.2, 18-z*0.2, 11-z*0.15, 0.65-z*0.012)
	y := q.y - z
	a := q.tilt
	if q.spin > 0 {
		a = float64(40-q.spin) / 40 * 2 * math.Pi
	}
	if g.road == 4 {
		c.Glow(q.x+44, q.y, 38, rgb(0xffd070), 0.24)
	}
	if q.turbo > 0 {
		f := 1 + 0.2*math.Sin(float64(g.st))
		c.Glow(q.x-20, y, 26, rgb(0xff7a20), 0.9)
		c.Spr("puff", q.x-22, y, SprOp{Scale: 0.8 * f, Ang: float64(g.st)})
		if q.turbo > 50 || q.turbo/5%2 == 0 {
			c.Glow(q.x, y, 30, cGold, 0.5)
		}
	}
	sc := 1.5 + z*0.008
	o := SprOp{Ang: a, Scale: sc}
	if q.inv > 0 && q.spin == 0 && q.inv/5%2 == 0 {
		o.Alpha = 0.45
	}
	b := math.Sin(float64(g.d)/7+float64(p)) * 0.4 // รถสั่นนิดๆ ตอนวิ่ง
	if q.shield {
		c.Bubble(q.x, y, 21, g.st)
	}
	c.Spr("tuk"+num(p), q.x, y+b, o)
	c.Hero(p, q.x-5, y+b+9, HeroPose{Head: true, Scale: 0.72, KO: q.spin > 0, Face: 1})
	if q.horn > 82 { // เสียงแตรเป็นวงๆ
		for k := 0.0; k < 3; k++ {
			r := float64(100-q.horn)*1.2 + k*7
			for j := -2.0; j < 2; j++ {
				t0, t1 := j*0.25, (j+1)*0.25
				c.Line(q.x+18+math.Cos(t0)*r, y+math.Sin(t0)*r, q.x+18+math.Cos(t1)*r, y+math.Sin(t1)*r, 1.6, alpha(cGold, 0.8))
			}
		}
	}
	if q.rest > 0 { // แถบรอกระโดด
		c.Box(q.x-10, q.y+14, 20, 3, 1.5, alpha(cInk, 0.6), alpha(cInk, 0.6), 0, cInk, 0)
		c.Box(q.x-10, q.y+14, 20*(1-float64(q.rest)/rcRest), 3, 1.5, pal['c'], pal['c'], 0, cInk, 0)
	}
	if g.state == 0 {
		c.Glow(q.x, q.y, 30, cP[p], 0.4+0.3*math.Sin(float64(g.st)/6))
		if !(g.alone) {
			c.Text(g.driver(c, p), q.x, q.y-14, 9, cP[p], alCenter)
		}
	}
}

func (g *raceGame) hud(c *Canvas) {
	for p := 0; p < 2; p++ {
		q := &g.c[p]
		if g.alone && p == 1 {
			continue
		}
		it := []hudItem{{icon: "i_heart", n: q.hp, m: g.maxHP()}, {icon: "i_star", txt: num(q.star)}}
		note := ""
		if g.vs {
			it[0] = hudItem{icon: "i_flag", txt: fmt.Sprintf("%d/%d", q.won, rcGoal)}
		} else if q.out && g.state == 1 {
			if note = T("ซ่อมรถอยู่", "In the garage"); !g.half {
				note = T("รอที่ครึ่งทาง", "Back at halfway")
			}
		}
		hud(c, p, 1, it, note)
	}
	// ระยะทางถึงเส้นชัย
	c.Text(tt(rcRoads[g.road].name), 240, 12, 9, cGold, alCenter)
	const x0, w = 180.0, 120.0
	c.Box(x0, 17, w, 5, 2.5, rgb(0x18102c), rgb(0x18102c), 0.8, rgb(0x7a68b0), 0)
	k := clamp(g.d/g.long, 0, 1)
	c.Box(x0, 17, math.Max(5, w*k), 5, 2.5, cGold, rgb(0xe08030), 0, cInk, 0)
	if !g.vs {
		c.Line(x0+w/2, 16, x0+w/2, 23, 1, cWhite)
	}
	c.Spr("i_flag", x0+w+7, 18, SprOp{Scale: 0.6})
	c.Spr("tuk0", x0+w*k, 19.5, SprOp{Scale: 0.6})
}

func raceLabel(c *Canvas, x, y float64, t int) {
	c.Rect(x, y, 90, 60, rgb(0x6cb850))
	c.Spr("foliage0", x+76, y+4, SprOp{Scale: 0.8})
	c.Spr("foliage1", x+10, y+57, SprOp{Scale: 0.8})
	c.Rect(x, y+10, 90, 40, rgb(0xe8d8a8))
	c.Rect(x, y+12, 90, 36, rgb(0x7c7688))
	o := math.Mod(float64(t)*1.6, 18)
	for i := 0.0; i < 5; i++ {
		c.Line(x+i*18+(18-o)*0.4, y+30, x+i*18+(18-o)*0.4+8, y+30, 1.4, rgb(0xfff0c0))
	}
	c.Shade(x+75, y+25, 7, 3, 0.6)
	c.Spr("cone", x+74, y+22, SprOp{Scale: 1})
	c.Shade(x+68, y+43, 10, 7, 0.6)
	c.Spr("crate", x+59, y+32, SprOp{})
	a := math.Sin(float64(t)/20) * 3
	for i, q := range [][2]float64{{36 + a, 21}, {24 - a, 39}} {
		px, py := x+q[0], y+q[1]
		c.Shade(px+1, py+3, 13, 8, 0.6)
		c.Spr("tuk"+num(i), px, py, SprOp{Scale: 1.2, Ang: math.Sin(float64(t)/9+float64(i)) * 0.05})
		c.Hero(i, px-4, py+8, HeroPose{Head: true, Scale: 0.6, Face: 1})
	}
}
