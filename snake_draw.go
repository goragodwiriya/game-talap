package main

import (
	"fmt"
	"math"
)

// raster ภาพที่คิดสีทีละจุด ใช้กับพื้นสนามผืนใหญ่ คืน alpha ต่ำกว่า 1 ได้
func raster(name string, w, h, res float64, f func(x, y float64) (F3, float64)) {
	defs[name] = &artDef{x1: w, y1: h, res: res, f: func(p *Paint) {
		for j := 0; j < p.h; j++ {
			for i := 0; i < p.w; i++ {
				c, a := f((float64(i)+0.5)/res, (float64(j)+0.5)/res)
				over(p.pix[(j*p.w+i)*4:], c, a)
			}
		}
	}}
}

func init() {
	// พื้นสนามสามแบบ หญ้า ทราย และลานกลางคืน
	for i, k := range [][4]uint32{{0x6fbf52, 0x5fae4a, 0xb4e070, 0x3f8c44}, {0xf0cc8c, 0xe4b878, 0xfff0c0, 0xb88450}, {0x3c5c8c, 0x345080, 0x6c9cc0, 0x203460}} {
		a, b, hi, lo := hx(k[0]), hx(k[1]), hx(k[2]), hx(k[3])
		raster(fmt.Sprint("snfloor", i), snW*snS, snH*snS, 3, func(x, y float64) (F3, float64) {
			c := a
			if (int(x/snS)+int(y/snS))%2 == 1 {
				c = b
			}
			n := vnoise(x*0.06, y*0.06)*0.7 + vnoise(x*0.5, y*0.5)*0.3
			c = c.mix(hi, clamp(n-0.55, 0, 1)*0.9)
			c = c.mix(lo, clamp(0.45-n, 0, 1)*0.8)
			if t := vnoise(x*1.4+40, y*0.7); t > 0.78 { // ใบหญ้ากับกรวดประปราย
				c = c.mix(hi, (t-0.78)*2)
			}
			e := math.Min(math.Min(x, snW*snS-x), math.Min(y, snH*snS-y))
			return c.mix(lo, 0.55*math.Pow(clamp(1-e/14, 0, 1), 2)), 1
		})
	}
	for id := 0; id < 2; id++ {
		m := mt(0x8a1a3c, 0xe8503f, 0xffb070, 6).Spec(0.7)
		if id == 1 {
			m = mt(0x3c1758, 0x8f4cc0, 0xe0b0ff, 6).Spec(0.7)
		}
		belly := mt(0xb06a20, 0xffc850, 0xfff4b0, 3).Spec(0.4)
		if id == 1 {
			belly = mt(0x2c8a6c, 0x6cdca0, 0xd8ffd8, 3).Spec(0.4)
		}
		def(fmt.Sprint("nseg", id), -10, -10, 10, 10, func(p *Paint) {
			p.Add(circ(0, 0, 7.6), m)
			p.Add(poly(0.6, 0, -4.4, 3.6, 0, 0, 4.4, -3.6, 0), belly)
		})
		def(fmt.Sprint("nsub", id), -9, -9, 9, 9, func(p *Paint) { p.Add(circ(0, 0, 6.9), m) })
		for f := 0; f < 2; f++ {
			name := []string{"nhead", "nmouth"}[f] + fmt.Sprint(id)
			f := f
			defRot(name, 15, func(p *Paint) {
				if f == 1 { // อ้าปาก
					p.Add(ell(0, -8.5, 5, 4.6, 0), mt(0x5c1028, 0xb02840, 0xe05868, 2))
				}
				for _, s := range []float64{-1, 1} { // เขากับครีบหงอน
					p.Add(join(0.6, limb(s*5, 3, s*9.6, 7.4, 1.9, 0.7), limb(s*4, 5, s*6.4, 11, 1.7, 0.6)), belly)
				}
				if f == 0 {
					p.Add(join(2, ell(0, 1, 8.4, 8, 0), ell(0, -6, 5.6, 5.4, 0)), m)
				} else {
					p.Add(join(2, ell(0, 2, 8.4, 7.4, 0), limb(-3.6, -4, -4.6, -10, 2.4, 1.4), limb(3.6, -4, 4.6, -10, 2.4, 1.4)), m)
				}
				p.Add(poly(0.7, 0, -3.4, 2.4, 3, 0, 9.4, -2.4, 3), belly)
				for _, s := range []float64{-1, 1} {
					p.Add(circ(s*5, -1.4, 2.9), mWhite)
					p.Add(circ(s*5.2, -2.3, 1.7), mInk)
					p.Add(circ(s*5.2-0.6, -3, 0.6), mGlassW)
					if f == 0 {
						p.Add(circ(s*1.9, -9.6, 0.7), mInk)
					}
				}
			})
		}
	}
	leaf := func(p *Paint) {
		p.Add(limb(0, -4, 0.6, -7.4, 0.8, 0.6), mWoodD)
		p.Add(ell(3, -7, 3, 1.4, -0.3), gLeaf)
	}
	def("fr0", -9, -10, 9, 9, func(p *Paint) { // มะม่วง
		p.Add(join(2, ell(-0.6, 0.6, 5.6, 6.2, 0.4), circ(2.4, 3, 3.2)), mt(0xc8741c, 0xffc83c, 0xfffa9c, 5).Spec(0.8))
		leaf(p)
	})
	def("fr1", -9, -10, 9, 9, func(p *Paint) { // ชมพู่
		p.Add(join(2.4, circ(0, 2.6, 5.4), circ(0, -2.4, 3)), mt(0x9c1838, 0xf04858, 0xffb0a0, 5).Spec(0.9))
		p.Add(ell(0, 7, 3, 1.2, 0), mt(0x5c8a2c, 0xa8cc4c, 0xf0ff9c, 1))
		leaf(p)
	})
	def("fr2", -9, -10, 9, 9, func(p *Paint) { // ส้ม
		p.Add(circ(0, 1, 6.2), mt(0xc0501c, 0xff9430, 0xffe08c, 6).Spec(0.7).Tex(0.12))
		leaf(p)
	})
	def("fr3", -10, -11, 10, 9, func(p *Paint) { // มะม่วงทอง
		p.Add(join(2, ell(-0.6, 0.6, 6.4, 7, 0.4), circ(2.8, 3.2, 3.6)), mGold.Spec(1))
		p.Add(circ(-2.4, -2, 1.3), mGlassW.A(0.8))
		leaf(p)
	})
	def("fr4", -6, -6, 6, 6, func(p *Paint) { // ลำไย
		p.Add(circ(0, 0, 3.6), mt(0x8a5a2c, 0xd8a860, 0xfff0c0, 3).Spec(0.7))
		p.Add(limb(0, -3, 0.6, -5, 0.5, 0.4), mWoodD)
	})
}

func (g *snakeGame) theme() int {
	if g.duel {
		return g.stage % 3
	}
	return g.stage / 3 % 3
}

func (g *snakeGame) Draw(c *Canvas) {
	c.Cam(0, 0)
	c.Rect(0, 0, W, snTop, rgb(0x2a2048))
	if g.shake > 0 {
		c.ShX, c.ShY = float64(g.st%3-1), float64(g.st/2%3-1)
	}
	c.Cam(0, -snTop)
	th := g.theme()
	c.Spr(fmt.Sprint("snfloor", th), 0, 0, SprOp{})
	at := func(x, y int) (float64, float64) { return (float64(x) + 0.5) * snS, (float64(y) + 0.5) * snS }
	for y := range g.g {
		for x, ch := range g.g[y] {
			if ch != '.' {
				fx, fy := at(x, y)
				c.Spr("boxsh", fx+2, fy+4, SprOp{Tint: alpha(cInk, 0.5), Scale: 0.95})
			}
		}
	}
	for y := range g.g {
		for x, ch := range g.g[y] {
			fx, fy := at(x, y)
			switch ch {
			case '#':
				c.Spr("rock"+num(int(hash2(x, y)*2.99)), fx, fy, SprOp{Scale: 0.98})
			case 'x':
				c.Spr("clay", fx, fy-1, SprOp{Scale: 0.92, Flip: (x+y)%2 == 1})
			}
		}
	}
	for _, f := range g.fr {
		x, y := at(f.x, f.y)
		k := math.Min(1, float64(f.t)/12)
		s := k * (1.02 + 0.06*math.Sin(float64(g.st)/12+float64(f.x)))
		c.Shade(x, y+6, 5*k, 2.2*k, 0.55)
		if f.kind == 3 {
			c.Glow(x, y, 22, cGold, 0.5+0.2*math.Sin(float64(g.st)/8))
		}
		if s > 0 {
			c.Spr("fr"+num(f.kind), x, y-1, SprOp{Scale: s})
		}
	}
	for _, b := range g.bug {
		x0, y0 := at(b.px, b.py)
		x1, y1 := at(b.x, b.y)
		k := math.Min(1, float64(b.t)/18)
		x, y := x0+(x1-x0)*k, y0+(y1-y0)*k
		c.Shade(x+1, y+3, 7, 6, 0.6)
		c.Spr("ant", x, y, SprOp{Rot: b.d, Ang: math.Sin(float64(g.st)/4) * 0.08, Scale: 0.86})
	}
	for p := 1; p >= 0; p-- {
		g.drawNaga(c, p)
	}
	for _, f := range g.fire {
		x, y := at(f.x, f.y)
		x, y = x+dirs[f.d][0]*8*float64(f.t%2), y+dirs[f.d][1]*8*float64(f.t%2)
		c.Glow(x, y, 26, rgb(0xff8a20), 0.8)
		c.Spr("puff", x, y, SprOp{Scale: 0.85 + 0.1*math.Sin(float64(g.st)), Ang: float64(f.t)})
	}
	g.fx.Draw(c)
	c.ShX, c.ShY = 0, 0
	c.Cam(0, 0)
	if th == 2 {
		c.Rect(0, snTop, W, H, alpha(rgb(0x182868), 0.12))
	}
	c.Glow(60, 40, 260, rgb(0xffeaa0), 0.10)
	c.Spr("vig", 0, 0, SprOp{Tint: rgb(0x140c30), Alpha: 0.8})
	c.Box(0, snTop-2, W, 2.6, 0, rgb(0x6c5a98), rgb(0x2c2050), 0, cInk, 0)
	for p := range g.pl {
		q := &g.pl[p]
		it := []hudItem{{icon: "i_star", txt: num(q.score)}, {icon: "nseg" + num(p), txt: num(len(q.b))}, {icon: "i_speed", txt: num(int(q.gas))}}
		if g.duel {
			it[0] = hudItem{icon: "gem1", txt: fmt.Sprintf("%d/%d", g.wins[p], snGoal)}
		}
		note := ""
		if q.out {
			note = T("รอด่านหน้า", "Back next stage")
		}
		hud(c, p, 1, it, note)
	}
	if g.duel {
		c.Text(fmt.Sprintf(T("ยกที่ %d", "Round %d"), g.stage+1), 240, 18, 11, cGold, alCenter)
	} else {
		c.Text(fmt.Sprintf(T("ด่าน %d   ผลไม้ %d/%d", "Stage %d   Fruit %d/%d"), g.stage+1, min(g.got, g.goal), g.goal), 240, 12, 9, cGold, alCenter)
		for k := 0; k < g.lives; k++ {
			c.Spr("i_heart", 240+(float64(k)-float64(g.lives-1)/2)*10, 21, SprOp{Scale: 0.55})
		}
	}
	switch g.state {
	case 0:
		if g.duel {
			banner(c, fmt.Sprintf(T("ยกที่ %d", "Round %d"), g.stage+1), T("ใครชนก่อนแพ้ พ่นไฟตัดหางอีกฝ่ายได้", "Crash and you lose. Your fire can cut the other's tail"))
		} else {
			banner(c, fmt.Sprintf(T("ด่าน %d", "Stage %d"), g.stage+1), fmt.Sprintf(T("กินผลไม้ให้ครบ %d ลูก อย่าชนกำแพง หิน หรือหาง", "Eat %d fruits. Mind the walls, rocks and tails"), g.goal))
		}
	case 2:
		s := T("ผ่านด่าน!", "Stage clear!")
		if g.duel {
			s = T("เสมอ", "Draw")
			if g.last >= 0 {
				s = whoWins(c, g.last)
			}
		}
		banner(c, s, "")
	case 3:
		banner(c, T("หมดหัวใจแล้ว", "Out of hearts"), "")
	}
}

// whoWins ข้อความประกาศผู้ชนะยก เรียกเครื่องว่าเครื่อง
func whoWins(c *Canvas, p int) string {
	if c.who != plDuo {
		if p == 1 {
			return T("เครื่องได้ยกนี้", "The computer takes the round")
		}
		return T("คุณได้ยกนี้!", "You take the round!")
	}
	return fmt.Sprintf(T("ผู้เล่น %d ชนะยกนี้!", "Player %d takes the round!"), p+1)
}

func (g *snakeGame) drawNaga(c *Canvas, p int) {
	q := &g.pl[p]
	if !g.live(p) || len(q.b) == 0 {
		return
	}
	al := 0.0
	if q.inv > 0 && q.inv/5%2 == 0 {
		al = 0.45
	}
	k := 1.0
	if q.per > 0 && !q.stall {
		k = clamp(float64(q.t)/float64(q.per), 0, 1)
	}
	n := len(q.b)
	pos := func(i int) (float64, float64) {
		a, b := q.b[min(i, n-1)], q.tail
		if i+1 < n {
			b = q.b[i+1]
		}
		return (float64(b[0]) + (float64(a[0])-float64(b[0]))*k + 0.5) * snS, (float64(b[1]) + (float64(a[1])-float64(b[1]))*k + 0.5) * snS
	}
	size := func(i int) float64 { // เรียวไปทางหาง
		return math.Min(1, 0.5+float64(n-1-i)*0.12) * (1 + 0.04*math.Sin(float64(g.st)/7-float64(i)))
	}
	for i := n - 1; i >= 0; i-- {
		x, y := pos(i)
		c.Shade(x+2, y+4, 8*size(i), 7*size(i), 0.45)
	}
	id := num(p)
	for i := n - 1; i > 0; i-- {
		x, y := pos(i)
		x1, y1 := pos(i - 1)
		c.Spr("nsub"+id, (x+x1)/2, (y+y1)/2, SprOp{Scale: (size(i) + size(i-1)) / 2, Alpha: al})
		c.Spr("nseg"+id, x, y, SprOp{Scale: size(i), Alpha: al})
	}
	x, y := pos(0)
	name := "nhead"
	if q.puff > 0 {
		name = "nmouth"
	}
	d := q.d
	if len(q.q) > 0 {
		d = q.q[0]
	}
	c.Spr(name+id, x, y, SprOp{Rot: d, Alpha: al, Scale: 0.95})
	if g.state == 0 || q.inv > 60 {
		c.Glow(x, y, 30, cP[p], 0.4+0.2*math.Sin(float64(g.st)/6))
	}
}

func snakeLabel(c *Canvas, x, y float64, t int) {
	c.Spr("snfloor0", x, y, SprOp{})
	c.Spr("rock1", x+74, y+46, SprOp{})
	for i, f := range [][2]float64{{70, 14}, {12, 45}} {
		c.Shade(x+f[0], y+f[1]+7, 5, 2, 0.6)
		c.Spr("fr"+num(i), x+f[0], y+f[1], SprOp{Scale: 1.1})
	}
	for id := 1; id >= 0; id-- {
		sn := num(id)
		at := func(i float64) (float64, float64) {
			a := float64(t)/26 - i*0.36 + float64(id)*math.Pi
			return x + 42 + math.Cos(a)*24, y + 28 + math.Sin(a)*15
		}
		for i := 6.0; i > 0; i-- {
			px, py := at(i)
			c.Spr("nseg"+sn, px, py, SprOp{Scale: 0.9 - i*0.07})
		}
		px, py := at(0)
		nx, ny := at(-0.2)
		c.Spr("nhead"+sn+"^0", px, py, SprOp{Ang: math.Atan2(ny-py, nx-px) + math.Pi/2, Scale: 0.9})
	}
}
