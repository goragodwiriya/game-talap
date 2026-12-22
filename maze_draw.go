package main

import (
	"fmt"
	"math"
)

// ---------- วาดเกมเขาวงกต ----------

func init() {
	// พุ่มไม้เขียวยามเย็น กำแพงอิฐวัด กำแพงหินม่วงยามค่ำ
	pals := [][6]uint32{ // พื้น พื้นเข้ม กำแพงเงา กำแพง กำแพงสว่าง ขอบทาง
		{0xe8cc98, 0xd4b07c, 0x1c5a3c, 0x46a04c, 0xc0ec7c, 0xa88050},
		{0x8c7ca8, 0x74648f, 0x7a2c20, 0xc86038, 0xffb880, 0x4c3c68},
		{0x38447c, 0x2c3668, 0x2c2060, 0x6c58b4, 0xc8b8ff, 0x1c1c48},
	}
	for n := 0; n < mzStages; n++ {
		m := mzBuild(n)
		k := pals[n%3]
		fl, fd, lo, mid, hi, ed := hx(k[0]), hx(k[1]), hx(k[2]), hx(k[3]), hx(k[4]), hx(k[5])
		brick := n%3 == 1
		wall := func(x, y int) bool { return x < 0 || y < 0 || x >= mzW || y >= mzH || m[y][x] == '#' }
		// depth ลึกเข้าไปในกำแพงเท่าไร วัดจากทางเดินที่ใกล้สุด ติดลบคืออยู่ในทางเดิน
		depth := func(x, y float64) float64 {
			cx, cy := int(math.Floor(x/mzS)), int(math.Floor(y/mzS))
			if !wall(cx, cy) {
				return -1
			}
			d := 14.0
			for j := cy - 1; j <= cy+1; j++ {
				for i := cx - 1; i <= cx+1; i++ {
					if !wall(i, j) {
						dx := math.Max(0, math.Max(float64(i)*mzS-x, x-float64(i+1)*mzS))
						dy := math.Max(0, math.Max(float64(j)*mzS-y, y-float64(j+1)*mzS))
						d = math.Min(d, math.Hypot(dx, dy))
					}
				}
			}
			return d
		}
		const gap = 1.6 // กำแพงบางลงนิดหนึ่ง ทางเดินจึงดูกว้างและมุมมน
		raster(fmt.Sprint("maze", n), W, mzH*mzS, 3, func(x, y float64) (F3, float64) {
			nz := vnoise(x*0.09, y*0.09)*0.6 + vnoise(x*0.6, y*0.6)*0.4
			c := fl.mix(fd, clamp(nz*1.6-0.4, 0, 1))
			if t := vnoise(x*1.5+20, y*1.5); t > 0.8 {
				c = c.mix(F3{1, 1, 1}, (t-0.8)*0.8)
			}
			sh := 0.0
			for _, o := range []float64{1.5, 3, 4.5} { // เงาทอดลงบนทางเดิน
				if depth(x-o*0.7, y-o) > gap {
					sh += 0.17
				}
			}
			c = c.mix(ed.mix(F3{}, 0.4), sh)
			d := depth(x, y) - gap
			if d <= -gap {
				return c, 1
			}
			a := clamp(d*3+0.5, 0, 1)
			if a == 0 {
				return c, 1
			}
			t := clamp(d/5, 0, 1)
			e := 0.5
			gx, gy := depth(x+e, y)-depth(x-e, y), depth(x, y+e)-depth(x, y-e)
			if l := math.Hypot(gx, gy); l > 0 {
				gx, gy = gx/l, gy/l
			}
			nzz := math.Sqrt(t * (2 - t))
			v := (gx*0.42+gy*0.62)*(1-t)*0.62 + nzz*0.36 + 0.24
			w := 0.0
			if brick { // ลายอิฐ
				ry := math.Floor(y / 4)
				fx, fy := math.Mod(x+4*math.Mod(ry, 2)+80, 8), math.Mod(y, 4)
				if fx < 0.7 || fy < 0.7 {
					w = -0.16
				}
				w += (hash2(int((x+4*math.Mod(ry, 2))/8), int(ry)) - 0.5) * 0.14
			} else {
				w = (vnoise(x*0.7, y*0.7)*0.6 + vnoise(x*1.8, y*1.8)*0.4 - 0.5) * 0.5
			}
			v = clamp(v+w, 0, 1)
			q := lo.mix(mid, clamp(v*2, 0, 1))
			if v > 0.5 {
				q = mid.mix(hi, v*2-1)
			}
			return c.mix(q, a), 1
		})
	}
	for i, k := range [][3]uint32{{0xc02c50, 0xff6c88, 0xffd0d8}, {0xc88018, 0xffc840, 0xfffac0}, {0x3c8c3c, 0x84d860, 0xe8ffc0}} {
		k := k
		def("sweet"+num(i), -4, -5, 4, 4, func(p *Paint) { // ลูกชุบ
			p.Add(circ(0, 0.4, 2.7), mt(k[0], k[1], k[2], 2.6).Spec(1))
			p.Add(ell(0.6, -2.4, 1.5, 0.8, -0.3), gLeaf)
		})
	}
	def("i_drum", -10, -9, 10, 9, func(p *Paint) { // กลองยาวใบเล็ก
		p.Add(join(1, box(0, 0.6, 5.8, 5.4, 2.6), ell(0, 4, 4.2, 3, 0)), mRed.Spec(0.6))
		for i := -2.0; i <= 2; i++ {
			p.Add(limb(i*2.3-0.7, -3, i*2.3+0.7, 4.4, 0.35, 0.35), mGold)
		}
		p.Add(ell(0, -4, 6.6, 2.7, 0), mWoodD)
		p.Add(ell(0, -4.4, 6, 2.2, 0), mt(0xd9a878, 0xffecc9, 0xffffff, 1.5))
		p.Add(ell(0, -4.4, 2.2, 0.8, 0), mt(0x5b2f26, 0x8a5038, 0xa96a48, 0))
	})
	def("note", -5, -7, 6, 6, func(p *Paint) { // ตัวโน้ต
		m := mt(0x2878b0, 0x80e8ff, 0xffffff, 1.4).Spec(0.8)
		p.Add(join(0.4, ell(-1.6, 3, 2.4, 1.8, -0.3), limb(0.4, 2.6, 0.4, -5, 0.6, 0.6), limb(0.4, -5, 3.6, -2.6, 0.9, 0.6)), m)
	})
	def("giftsweet", -10, -10, 10, 10, func(p *Paint) { // ขนมชั้น
		for i, c := range [][2]uint32{{0x3c9c5c, 0xa8f0b0}, {0xf8f0e0, 0xffffff}, {0x3c9c5c, 0xa8f0b0}, {0xf070a0, 0xffd0e4}} {
			p.Add(box(0, 5-float64(i)*3, 7-float64(i)*0.3, 1.9, 1), mt(tone32(c[0]), c[0], c[1], 1.6).Spec(0.5))
		}
		p.Add(circ(0, -6.4, 1.8), mGold.Spec(1))
	})
	// ผีตาโขน: หน้ากากหวดทรงสูง จมูกยาว ชุดผ้าหลากสี
	cl := [5][3]uint32{{0xe84848, 0xffd040, 0x48b0e8}, {0x40a860, 0xff80b0, 0xfff0a0}, {0x5070e0, 0xffa040, 0xf0f0ff}, {0xb050d0, 0x80e080, 0xffe060}, {0xf08030, 0x50c0c0, 0xfff0d0}}
	for i := range cl {
		k := cl[i]
		for f := 0; f < 2; f++ {
			f := f
			def([]string{"khon", "khonb"}[f]+num(i), -11, -22, 13, 10, func(p *Paint) {
				for j := -2.0; j <= 2; j++ { // ชายผ้าพลิ้ว
					y := 7.4
					if (int(j)+2+f)%2 == 0 {
						y = 9
					}
					c := k[int(j+2)%3]
					p.Add(limb(j*2.9, 0, j*3.4, y, 2.4, 1.7), mt(tone32(c), c, 0xffffff, 2.4))
				}
				p.Add(join(1, ell(0, -4, 6.6, 8.4, 0), box(0, 0, 6, 3, 2)), mt(0xb89878, 0xfff0d8, 0xffffff, 5))
				p.Add(join(1.2, poly(1, -4.8, -10, 4.8, -10, 2.2, -19, -2.2, -19), ell(0, -10, 6.4, 1.6, 0)), mt(tone32(k[0]), k[0], 0xffe8c0, 2.6).Tex(0.2))
				for y := -17.6; y < -10; y += 2.3 {
					p.Add(limb(-3-(y+18)*0.24, y, 3+(y+18)*0.24, y+0.4, 0.45, 0.45), mt(tone32(k[1]), k[1], 0xffffff, 0.5))
				}
				for _, s := range []float64{-1, 1} {
					p.Add(ell(s*2.8, -5.6, 2, 2.4, 0), mInk)
					p.Add(circ(s*2.8, -5.4, 1.1), mt(0xff5030, 0xffc040, 0xffffa0, 0))
					p.Add(join(0.3, limb(s*1, -8.2, s*4.8, -9.2, 0.6, 0.35)), mt(tone32(k[2]), k[2], 0xffffff, 0))
					p.Add(circ(s*4.6, -1.8, 1.1), mt(tone32(k[1]), k[1], 0xffffff, 0.8))
				}
				p.Add(both(ell(0, -1.6, 4.2, 3, 0), box(0, 0.4, 6, 2.2, 0)), mInk)
				for x := -2.7; x < 3; x += 1.8 { // ฟัน
					p.Add(box(x, -0.9, 0.7, 0.75, 0.2), mGlassW)
				}
				p.Add(join(0.6, limb(0, -5, 4.4, -3.6, 1.2, 0.95), limb(4.4, -3.6, 8, -6.4, 0.95, 0.5)), mt(0x9c2030, 0xf05048, 0xffb098, 1.2).Spec(0.6)) // จมูกงอน
			})
		}
	}
}

// tone32 สีเงาของสีนี้
func tone32(v uint32) uint32 {
	q := tone(rgb(v), 0.55)
	return uint32(q.R)<<16 | uint32(q.G)<<8 | uint32(q.B)
}

func (g *mazeGame) Draw(c *Canvas) {
	c.Cam(0, 0)
	c.Rect(0, 0, W, snTop, rgb(0x2a2048))
	if g.shake > 0 {
		c.ShX, c.ShY = float64(g.st%3-1), float64(g.st/2%3-1)
	}
	c.Cam(0, -snTop)
	n := g.mapNo()
	c.Spr(fmt.Sprint("maze", n), 0, 0, SprOp{})
	tm := float64(g.st)
	for y := range g.m {
		for x := range g.m[y] {
			fx, fy := (float64(x)+0.5)*mzS, (float64(y)+0.5)*mzS
			switch g.m[y][x] {
			case '.':
				c.Spr("sweet"+num((x*5+y*3)%3), fx, fy+math.Sin(tm/14+float64(x+y))*0.5, SprOp{Scale: 1.15})
			case 'D':
				c.Glow(fx, fy, 18, cGold, 0.5+0.2*math.Sin(tm/9))
				c.Shade(fx, fy+5, 6, 2.5, 0.6)
				c.Spr("i_drum", fx, fy, SprOp{Scale: 0.92 + 0.05*math.Sin(tm/9)})
			}
		}
	}
	if g.gift[2] > 0 && (g.gift[2] > 120 || g.gift[2]/6%2 == 0) {
		fx, fy := (float64(g.gift[0])+0.5)*mzS, (float64(g.gift[1])+0.5)*mzS
		c.Glow(fx, fy, 24, rgb(0xff90c8), 0.6)
		c.Shade(fx, fy+6, 7, 2.5, 0.6)
		c.Spr("giftsweet", fx, fy+math.Sin(tm/10), SprOp{Scale: 0.9})
	}
	if g.waveOn > 0 { // คลื่นเสียงกลอง
		a := float64(g.waveOn) / 22
		for k := 0.0; k < 3; k++ {
			r := g.wave[2] - k*13
			if r > 4 {
				c.Box(g.wave[0]-r, g.wave[1]-r, 2*r, 2*r, r, alpha(cP[g.waveP], 0.05*a), alpha(cP[g.waveP], 0.05*a), 2.4, alpha(cGold, a*(0.9-k*0.25)), 0)
			}
		}
	}
	for p := range g.pl {
		g.drawP(c, p)
	}
	for i := range g.gh {
		g.drawKhon(c, i)
	}
	g.fx.Draw(c)
	c.ShX, c.ShY = 0, 0
	c.Cam(0, 0)
	if n%3 == 2 { // ด่านกลางคืน แสงรอบตัวคน
		c.Rect(0, snTop, W, H, alpha(rgb(0x101848), 0.2))
		for p := range g.pl {
			if q := &g.pl[p]; g.up(p) {
				c.Glow(q.x, q.y+snTop, 70, rgb(0xffe0a0), 0.3)
			}
		}
	}
	c.Glow(60, 40, 260, rgb(0xffeaa0), 0.10)
	c.Spr("vig", 0, 0, SprOp{Tint: rgb(0x140c30), Alpha: 0.8})
	c.Box(0, snTop-2, W, 2.6, 0, rgb(0x6c5a98), rgb(0x2c2050), 0, cInk, 0)
	for p := range g.pl {
		q := &g.pl[p]
		it := []hudItem{{icon: "i_heart", txt: num(q.lives)}, {icon: "i_drum", txt: num(q.drums)}, {icon: "i_star", txt: num(q.score)}}
		if g.race {
			it = []hudItem{{icon: "giftsweet", txt: num(q.candy)}, {icon: "i_drum", txt: num(q.drums)}, {icon: "i_speed", txt: num(int(q.gas))}}
		}
		note := ""
		if q.out {
			note = T("หมดชีวิต", "Out of lives")
			if g.pl[1-p].lives > 1 {
				note = T("กด A ยืมชีวิตเพื่อน", "Press A to borrow a life")
			}
		}
		hud(c, p, 1, it, note)
	}
	last := mzStages
	if g.race {
		last = mzRounds
	}
	c.Text(fmt.Sprintf(T("เขาวงกตที่ %d/%d", "Maze %d/%d"), g.stage+1, last), 240, 13, 9, cGold, alCenter)
	c.Text(fmt.Sprintf(T("เหลือ %d", "%d left"), g.left), 240, 24, 9, cWhite, alCenter)
	switch g.state {
	case 0:
		s := T("เก็บลูกชุบให้หมด B ตีกลองให้ผีหยุดเต้น แล้วไล่จับกลับได้", "Grab every sweet. B beats the drum: ghosts dance and you can tag them")
		if g.race {
			s = T("ใครเก็บลูกชุบได้มากกว่าชนะ เสียงกลองทำให้อีกฝ่ายเผลอเต้นด้วย", "Most sweets wins. Your drum makes your rival dance too")
		}
		banner(c, fmt.Sprintf(T("เขาวงกตที่ %d", "Maze %d"), g.stage+1), s)
	case 2:
		banner(c, T("เกลี้ยงเขาวงกต!", "Maze cleared!"), "")
	case 3:
		s := ""
		if g.retry > 0 {
			s = fmt.Sprintf(T("เล่นต่อจากเดิมได้อีก %d ครั้ง", "%d continues left"), g.retry)
		}
		banner(c, T("โดนผีจับหมดแล้ว", "The ghosts caught everyone"), s)
	}
}

func (g *mazeGame) drawP(c *Canvas, p int) {
	q := &g.pl[p]
	if !g.up(p) {
		return
	}
	al := 0.0
	if q.inv > 0 && q.inv/5%2 == 0 {
		al = 0.45
	}
	c.Shade(q.x, q.y+6, 6, 2.6, 0.7)
	ps := HeroPose{Face: []float64{0, 1, 0, -1}[q.d], Up: q.d == 0, Scale: 0.6, Alpha: al, Blink: g.t/6%30 == p*7}
	if q.mov && g.state == 1 {
		ps.Walk = float64(g.t)/3.4 + 0.01
	}
	if q.stun > 0 { // เผลอเต้นตามเสียงกลอง
		ps.Up, ps.Face, ps.Air = false, sgn(math.Sin(float64(g.t)/5)), g.t/8%2 == 0
	}
	if q.beat > 0 {
		ps.Up, ps.Face, ps.Air = false, 0, true
	}
	c.Hero(p, q.x, q.y+7, ps)
	if q.beat > 0 {
		c.Spr("i_drum", q.x, q.y+3, SprOp{Scale: 0.7 + 0.15*math.Sin(float64(q.beat))})
	}
	if g.state == 0 || q.inv > 70 {
		c.Glow(q.x, q.y, 28, cP[p], 0.4+0.2*math.Sin(float64(g.st)/6))
	}
	if q.gas < 99 {
		c.Box(q.x-7, q.y+9, 14, 2.4, 1.2, alpha(cInk, 0.7), alpha(cInk, 0.7), 0, cInk, 0)
		c.Box(q.x-6.4, q.y+9.5, 12.8*q.gas/100, 1.4, 0.7, cWhite, pal['c'], 0, cInk, 0)
	}
}

func (g *mazeGame) drawKhon(c *Canvas, i int) {
	e := &g.gh[i]
	if e.wait > 0 && g.state == 1 && e.wait > 60 {
		return
	}
	n := "khon"
	if g.st/9%2 == 0 {
		n = "khonb"
	}
	o := SprOp{Scale: 0.78, Flip: dirs[e.d][0] < 0}
	y := e.y + 3
	switch {
	case e.fly:
		o.Alpha = 0.55
		o.Ang = float64(g.st) / 4
	case e.wait > 0:
		o.Alpha = 0.5
	case e.dance > 0:
		o.Ang = math.Sin(float64(g.st)/5+float64(i)) * 0.35
		o.Flip = math.Sin(float64(g.st)/10+float64(i)) < 0
		y -= math.Abs(math.Sin(float64(g.st)/5)) * 4
		a := 0.5
		if e.dance < 80 && e.dance/8%2 == 0 {
			a = 0
		}
		c.Glow(e.x, e.y, 24, rgb(0x70d8ff), a)
		c.Spr("note", e.x+9*math.Sin(float64(g.st)/12+float64(i)), e.y-17, SprOp{Ang: math.Sin(float64(g.st)/9) * 0.3})
	default:
		o.Ang = math.Sin(float64(g.st)/7+float64(i)) * 0.07
	}
	c.Shade(e.x, e.y+7, 7, 2.8, 0.7)
	c.Spr(n+num(e.kind), e.x, y, o)
}

func mazeLabel(c *Canvas, x, y float64, t int) {
	c.Spr("maze0", x-1, y-1, SprOp{})
	tm := float64(t)
	for i := 0; i < 4; i++ {
		if o := float64(i)*14 + 34; o > math.Mod(tm*0.4, 60)+20 {
			c.Spr("sweet"+num(i%3), x+o, y+23, SprOp{Scale: 1.1})
		}
	}
	px := x + math.Mod(tm*0.4, 60) + 14
	c.Hero(0, px, y+31, HeroPose{Face: 1, Walk: tm/4 + 0.01, Scale: 0.72})
	c.Hero(1, x+20, y+57, HeroPose{Face: 1, Walk: tm/4 + 1, Scale: 0.72})
	n := "khon"
	if t/9%2 == 0 {
		n = "khonb"
	}
	c.Spr(n+"0", px-24, y+27, SprOp{Scale: 0.85, Ang: math.Sin(tm/7) * 0.08})
	c.Spr(n+"2", x+62, y+52+math.Sin(tm/6), SprOp{Scale: 0.95, Flip: true, Ang: math.Sin(tm/8) * 0.1})
}
