package main

import (
	"fmt"
	"math"
)

// ---------- วาดเกมบั้งไฟ ----------

func init() {
	for i, k := range [][4]uint32{{0x0c0f30, 0x2c2470, 0x8c3c98, 0x3c80c0}, {0x07182c, 0x0f4058, 0x2c9088, 0x70c070}, {0x1c0a28, 0x501c50, 0xc84c58, 0xf0a050}} {
		a, b, d, e := hx(k[0]), hx(k[1]), hx(k[2]), hx(k[3])
		o := float64(i * 50)
		raster(fmt.Sprint("space", i), W, H, 2.5, func(x, y float64) (F3, float64) {
			n := vnoise(x*0.008+o, y*0.011)*0.55 + vnoise(x*0.02+o, y*0.026)*0.3 + vnoise(x*0.055, y*0.06+o)*0.15
			m := vnoise(x*0.012, y*0.012+o+9)*0.6 + vnoise(x*0.035+o, y*0.04)*0.4
			c := a.mix(b, clamp(n*1.8-0.45, 0, 1))
			c = c.mix(d, 0.75*math.Pow(clamp(n*2-0.95, 0, 1), 1.3))
			c = c.mix(e, 0.5*math.Pow(clamp(m*2-1.05, 0, 1), 1.4))
			// ดาวเล็กๆ กระจาย
			for s, sz := range []float64{9, 17} {
				gx, gy := math.Floor(x/sz), math.Floor(y/sz)
				h := hash2(int(gx)+i*97+s*31, int(gy)+7)
				if h > 0.62 {
					px, py := (gx+0.2+0.6*hash2(int(gx), int(gy)+i+50))*sz, (gy+0.2+0.6*hash2(int(gx)+60, int(gy)+i))*sz
					r := 0.35 + 0.55*(h-0.62)/0.38
					v := clamp((r-math.Hypot(x-px, y-py))*2.5+0.5, 0, 1)
					c = c.mix(F3{1, 0.98, 0.9}, v*(0.5+0.5*h))
				}
			}
			return c, 1
		})
	}
	for id := 0; id < 2; id++ {
		m := mTeam[id]
		m.puff = 5
		trim := mGold
		def("bang"+num(id), -17, -11, 14, 11, func(p *Paint) { // บั้งไฟไม้ไผ่ หันไปทางขวา
			p.Add(limb(-5, 0, -15.5, 0, 0.9, 0.7), mt(0x8a6a3a, 0xe2c27c, 0xfff0bd, 0.8)) // หางไม้ไผ่
			for _, s := range []float64{-1, 1} {
				p.Add(poly(0.8, -7.4, s*2, -11.4, s*8.6, -5, s*7.6, -0.6, s*3.4), trim)
			}
			p.Add(join(1.5, box(-1.8, 0, 7, 4.7, 2.6), ell(5, 0, 7, 4.3, 0)), m)
			p.Add(both(ell(5, 0, 7, 4.3, 0), box(12, 0, 4.6, 6, 0)), trim)
			for _, x := range []float64{-6.4, -2.4} {
				p.Add(box(x, 0, 0.9, 4.8, 0.5), trim)
			}
			p.Add(circ(2.4, 0, 3.5), mt(0x18406c, 0x58b0e8, 0xe0fbff, 3).Spec(1))
		})
	}
	for v := 0; v < 3; v++ {
		v := v
		def("moonrock"+num(v), -23, -23, 23, 23, func(p *Paint) {
			ms := []Mat{mt(0x3c3458, 0x8c80a4, 0xe8dcf0, 12), mt(0x5a3438, 0xb07868, 0xffd8b0, 12), mt(0x2c4460, 0x6c98b0, 0xd8f8f8, 12)}
			var ss []S
			for i := 0; i < 6; i++ {
				a := float64(i)*1.05 + hash2(i, v)*0.6
				r := 7 + hash2(i, v+9)*3
				ss = append(ss, circ(math.Cos(a)*r, math.Sin(a)*r, 11+hash2(i, v+20)*3))
			}
			p.Add(rough(join(4, ss...), 0.9, 0.3), ms[v].Tex(0.3))
			for i := 0; i < 6; i++ { // หลุม
				x, y, r := (hash2(i, v+30)-0.5)*24, (hash2(i, v+40)-0.5)*24, 1.8+hash2(i, v+50)*2.8
				p.Add(circ(x+0.5, y+0.6, r+0.5), Mat{lo: ms[v].hi, mid: ms[v].hi, hi: ms[v].hi, a: 0.5})
				p.Add(circ(x, y, r), Mat{lo: ms[v].lo, mid: ms[v].lo, hi: ms[v].mid, a: 0.8})
			}
		})
	}
	basket := func(p *Paint, k float64) { // ยานกระติ๊บข้าวเหนียว
		str := mt(0x8a5a2c, 0xe0b068, 0xfff0b8, 3*k).Tex(0.15)
		p.Add(ell(0, 5*k, 17*k, 4.6*k, 0), mt(0x3c2c5c, 0x7c68a8, 0xd0c0f0, 3*k).Spec(0.7))
		for i := -3.0; i <= 3; i++ {
			p.Add(circ(i*4.6*k, (6.6-abs(i)*0.5)*k, 1.1*k), mt(0xffe070, 0xfff8b0, 0xffffff, 0))
		}
		p.Add(join(1*k, box(0, -1*k, 9*k, 6*k, 3*k), ell(0, 3.4*k, 10*k, 3.4*k, 0)), str)
		for y := -5.0; y < 5; y += 2.6 {
			for x := -8.0; x < 8; x += 3.2 {
				p.Add(limb((x)*k, y*k, (x+2.4)*k, (y+1.5)*k, 0.42*k, 0.3*k), mt(0xb07838, 0xb88040, 0xc89050, 0).A(0.7))
			}
		}
		p.Add(join(1*k, box(0, -7*k, 9.8*k, 2.2*k, 1.4*k), ell(0, -9*k, 7*k, 2.4*k, 0)), mt(0x9c4c2c, 0xe88848, 0xffd890, 2*k).Spec(0.3))
		p.Add(cut(ell(0, -10.4*k, 3*k, 3*k, 0), ell(0, -10*k, 1.8*k, 1.8*k, 0)), str)
		for _, s := range []float64{-1, 1} { // ตาดุมองออกมา
			p.Add(ell(s*3.6*k, -0.6*k, 2.5*k, 2.8*k, 0), mInk)
			p.Add(circ(s*3.6*k, -0.2*k, 1.6*k), mt(0xc03020, 0xff7040, 0xffe080, 0))
			p.Add(circ(s*3.4*k, -0.8*k, 0.55*k), mGlassW)
			p.Add(limb(s*6*k, -4*k, s*1.6*k, -2.8*k, 0.8*k, 0.8*k), mInk)
		}
	}
	def("ufo", -19, -15, 19, 12, func(p *Paint) { basket(p, 1) })
	def("mother", -48, -36, 48, 30, func(p *Paint) { basket(p, 2.6) })
	def("sunstar", -28, -28, 28, 28, func(p *Paint) {
		p.Add(rough(circ(0, 0, rkCore-1), 0.8, 0.4), mt(0xd0501c, 0xffa838, 0xfff8a8, 16).Tex(0.4))
		for _, s := range []float64{-1, 1} {
			p.Add(ell(s*7, -1, 2.2, 3.2, 0), mInk)
			p.Add(circ(s*7-0.7, -2.2, 0.9), mGlassW)
			p.Add(ell(s*12, 4, 2.6, 1.6, 0), mt(0xff7048, 0xff8050, 0xff9060, 0).A(0.8))
		}
		p.Add(both(ell(0, 4, 3.4, 3.4, 0), box(0, 7, 5, 3, 0)), mt(0x8a2440, 0xa92f4c, 0xc9506a, 0))
	})
	def("i_triple", -9, -9, 9, 9, func(p *Paint) {
		for _, a := range []float64{-0.6, 0, 0.6} {
			c, s := math.Cos(a), math.Sin(a)
			p.Add(limb(-5+c, s*2, -5+c*10, s*9, 0.5, 1.9), mGold.Spec(1))
		}
	})
}

// around วาดซ้ำฝั่งตรงข้ามถ้าของคาบขอบจอ
func around(x, y, r float64, f func(x, y float64)) {
	for _, dx := range []float64{-W, 0, W} {
		for _, dy := range []float64{-H, 0, H} {
			if X, Y := x+dx, y+dy; X > -r && X < W+r && Y > -r && Y < H+r {
				f(X, Y)
			}
		}
	}
}

func (g *rocketGame) Draw(c *Canvas) {
	c.Cam(0, 0)
	th := g.wave / 4 % 3
	c.Spr(fmt.Sprint("space", th), 0, 0, SprOp{})
	tm := float64(g.st)
	for i := 0; i < 16; i++ { // ดาวกะพริบ
		a := 0.35 + 0.35*math.Sin(tm/20+float64(i)*2.1)
		x, y := hash2(i, 5)*W, hash2(i, 6)*H
		c.Glow(x, y, 6, rgb(0xd0e4ff), a)
		c.Disc(x, y, 0.8, cWhite)
	}
	if g.shake > 0 {
		c.ShX, c.ShY = float64(g.st%3-1), float64(g.st/2%3-1)
	}
	if g.duel {
		c.Glow(W/2, H/2, 90, rgb(0xff9030), 0.55+0.06*math.Sin(tm/12))
		for i := 0.0; i < 12; i++ {
			a := i*math.Pi/6 + tm/120
			l := 33 + 3*math.Sin(tm/9+i*2)
			c.Line(W/2+math.Cos(a)*27, H/2+math.Sin(a)*27, W/2+math.Cos(a)*l, H/2+math.Sin(a)*l, 2.6, rgb(0xffc850))
		}
		c.Spr("sunstar", W/2, H/2, SprOp{})
	}
	for _, r := range g.rock {
		s := rkSize[r.size] / 20.5
		around(r.x, r.y, 26, func(x, y float64) {
			c.Shade(x+3, y+4, rkSize[r.size], rkSize[r.size], 0.45)
			c.Spr("moonrock"+num(r.look), x, y, SprOp{Ang: r.a, Scale: s})
		})
	}
	for _, i := range g.it {
		ic := map[byte]string{'t': "i_triple", 's': "i_shield", 'h': "i_heart"}[i.kind]
		if i.t < 720 || i.t/6%2 == 0 {
			around(i.x, i.y, 14, func(x, y float64) { c.ItemIcon(ic, x, y, i.t) })
		}
	}
	for _, e := range g.foe {
		o := SprOp{Flash: e.flash > 0}
		n, r := "ufo", 20.0
		switch e.kind {
		case 'm':
			n = "moth"
			o.Ang = math.Atan2(e.vy, e.vx)
			o.SY = 1 - 0.3*math.Abs(math.Sin(float64(e.t)/3))
		case 'B':
			n, r = "mother", 52
			o.Ang = math.Sin(float64(e.t)/50) * 0.08
			c.Glow(e.x, e.y+20, 70, rgb(0x90a0ff), 0.45)
		default:
			o.Ang = math.Sin(float64(e.t)/20) * 0.12
		}
		around(e.x, e.y, r, func(x, y float64) {
			if e.kind == 'u' {
				c.Glow(x, y+8, 22, rgb(0x90ffd0), 0.4+0.2*math.Sin(float64(e.t)/7))
			}
			c.Spr(n, x, y, o)
		})
	}
	for _, s := range g.sh {
		around(s.x, s.y, 10, func(x, y float64) {
			if s.own < 0 {
				c.Glow(x, y, 11, rgb(0xff5030), 0.8)
				c.Spr("shotE", x, y, SprOp{Scale: 1})
				return
			}
			c.Glow(x, y, 11, cP[s.own], 0.8)
			c.Spr("shot"+num(s.own), x, y, SprOp{Ang: math.Atan2(s.vy, s.vx), Scale: 0.8})
		})
	}
	for p := range g.pl {
		g.drawShip(c, p)
	}
	g.fx.Draw(c)
	c.ShX, c.ShY = 0, 0
	c.Spr("vig", 0, 0, SprOp{Tint: rgb(0x0c0820)})
	for p := range g.pl {
		q := &g.pl[p]
		it := []hudItem{{icon: "i_heart", txt: num(q.lives)}, {icon: "i_shield", txt: num(int(q.fuel))}, {icon: "i_star", txt: num(q.score)}}
		note := ""
		if g.duel {
			it = []hudItem{{icon: "i_star", txt: fmt.Sprintf("%d/%d", q.kills, rkGoal)}, {icon: "i_shield", txt: num(int(q.fuel))}}
		} else if q.out {
			note = T("หมดชีวิต", "Out of lives")
			if g.pl[1-p].lives > 1 {
				note = T("กด A ยืมชีวิตเพื่อน", "Press A to borrow a life")
			}
		}
		hud(c, p, 1.05, it, note)
	}
	if !g.duel {
		c.Text(fmt.Sprintf(T("รอบ %d/%d", "Wave %d/%d"), g.wave+1, rkWaves), 240, 16, 11, cGold, alCenter)
		for _, e := range g.foe {
			if e.kind == 'B' {
				meter(c, 150, 24, 180, 7, float64(e.hp)/float64(e.mx), rgb(0xff6058), rgb(0xffb050))
			}
		}
	}
	switch g.state {
	case 0:
		if g.duel {
			banner(c, T("ดวลบั้งไฟ", "Rocket duel"), fmt.Sprintf(T("ยิงโดนครบ %d ครั้งก่อนชนะ ระวังดวงอาทิตย์ดูด", "First to %d hits wins. Mind the pull of the sun"), rkGoal))
		} else {
			banner(c, fmt.Sprintf(T("รอบ %d", "Wave %d"), g.wave+1), T("ซ้ายขวาหมุน ขึ้นจุดไฟขับ A ยิง B เกราะ", "Left/right turn, up thrusts, A fires, B shields"))
		}
	case 2:
		banner(c, T("เก็บกวาดหมดแล้ว!", "All clear!"), "")
	case 3:
		if g.duel {
			banner(c, whoWins(c, g.win), "")
		} else {
			s := ""
			if g.retry > 0 {
				s = fmt.Sprintf(T("ลองรอบนี้ใหม่ได้อีก %d ครั้ง", "%d retries left"), g.retry)
			}
			banner(c, T("บั้งไฟดับหมดแล้ว", "Both rockets are out"), s)
		}
	}
}

func (g *rocketGame) drawShip(c *Canvas, p int) {
	q := &g.pl[p]
	if !g.up(p) {
		return
	}
	al := 0.0
	if q.inv > 0 && q.inv/5%2 == 0 {
		al = 0.45
	}
	cs, sn := math.Cos(q.a), math.Sin(q.a)
	around(q.x, q.y, 18, func(x, y float64) {
		if q.burn {
			f := 1 + 0.25*math.Sin(float64(g.st)*1.3)
			bx, by := x-cs*13, y-sn*13
			c.Glow(bx, by, 22, rgb(0xff8020), 0.9)
			c.Line(x-cs*9, y-sn*9, x-cs*(14+7*f), y-sn*(14+7*f), 6, rgb(0xff8a28))
			c.Line(x-cs*9, y-sn*9, x-cs*(12+4*f), y-sn*(12+4*f), 3.2, rgb(0xfff0a0))
		}
		c.Glow(x, y, 20, cP[p], 0.28)
		c.Spr("bang"+num(p), x, y, SprOp{Ang: q.a, Alpha: al})
		c.Hero(p, x+cs*2.4, y+sn*2.4+4.4, HeroPose{Head: true, Scale: 0.36, Alpha: al, Face: sgn(math.Round(cs * 2))})
		if q.guard {
			c.Bubble(x, y, 15, g.st)
		} else if q.inv > 0 {
			c.Glow(x, y, 26, pal['c'], 0.3)
		}
	})
	if g.state == 0 {
		c.Glow(q.x, q.y, 34, cP[p], 0.4+0.25*math.Sin(float64(g.st)/6))
	}
}

func rocketLabel(c *Canvas, x, y float64, t int) {
	c.Spr("space0", x-60, y-40, SprOp{})
	tm := float64(t)
	c.Spr("moonrock0", x+68, y+13, SprOp{Ang: tm / 60, Scale: 0.62})
	c.Spr("moonrock1", x+14, y+48, SprOp{Ang: -tm / 50, Scale: 0.45})
	c.Spr("ufo", x+66+math.Sin(tm/22)*4, y+43, SprOp{Scale: 0.85, Ang: math.Sin(tm/15) * 0.12})
	for p, q := range [][3]float64{{26, 16, 0.15}, {38, 38, -0.35}} {
		px, py, a := x+q[0]+math.Sin(tm/16+float64(p))*2, y+q[1], q[2]+math.Sin(tm/25+float64(p))*0.1
		cs, sn := math.Cos(a), math.Sin(a)
		c.Glow(px-cs*12, py-sn*12, 16, rgb(0xff8020), 0.9)
		c.Line(px-cs*9, py-sn*9, px-cs*(17+2*math.Sin(tm)), py-sn*17, 5, rgb(0xffa030))
		c.Spr("bang"+num(p), px, py, SprOp{Ang: a})
		c.Hero(p, px+cs*2.4, py+sn*2.4+4.4, HeroPose{Head: true, Scale: 0.36, Face: 1})
		s := 16 + math.Mod(tm*1.6, 26)
		c.Glow(px+cs*s, py+sn*s, 8, cP[p], 0.8)
		c.Spr("shot"+num(p), px+cs*s, py+sn*s, SprOp{Ang: a, Scale: 0.7})
	}
}
