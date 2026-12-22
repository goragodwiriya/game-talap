package main

import (
	"fmt"
	"image/color"
	"math"
)

// ---------- วาดเกมรถถัง ----------

type tkFloor struct {
	lo, mid, hi  uint32 // หญ้า
	patch, blade Mat
	sand         Mat
	water, deep  Mat
	mud          Mat
	light        uint32
	night        bool
}

var tkFloors = []tkFloor{
	{0x4c8a44, 0x5c9c4c, 0x74b458, mt(0x4c8a44, 0x549448, 0x5c9c4c, 0), mt(0x3c7c40, 0x8cc85c, 0xd4f088, 0.8), mt(0xc09058, 0xe8c888, 0xfff0c0, 3), mt(0x3c9cd8, 0x50b4e4, 0x78d0f0, 0), mt(0x1c5ca8, 0x2c78c4, 0x3c90d4, 0), mt(0x6a4430, 0x86583c, 0xa0704c, 2), 0xfff0b0, false},
	{0x2c7460, 0x3c8a6c, 0x54a47c, mt(0x2c7460, 0x348064, 0x3c8a6c, 0), mt(0x24685c, 0x64b88c, 0xb4ecb0, 0.8), mt(0xa89868, 0xdcd098, 0xfff8d0, 3), mt(0x2c9c9c, 0x44b8b0, 0x74d8c8, 0), mt(0x146470, 0x1c8084, 0x2c9894, 0), mt(0x544838, 0x706048, 0x8c785c, 2), 0xd0ffe0, false},
	{0xb0803c, 0xc4944c, 0xdcb060, mt(0xa87838, 0xb88844, 0xc4944c, 0), mt(0x8c7430, 0xd0bc58, 0xfff0a0, 0.8), mt(0xc88c50, 0xf0cc88, 0xfff4c8, 3), mt(0x3c9cc8, 0x58b8d4, 0x88d8e4, 0), mt(0x1c6098, 0x3080b0, 0x4498c0, 0), mt(0x7c4c30, 0x98643c, 0xb47c50, 2), 0xffd890, false},
	{0x1c4458, 0x265668, 0x3a7080, mt(0x1a3e54, 0x204c60, 0x265668, 0), mt(0x1c3860, 0x4c80a0, 0x94ccd4, 0.8), mt(0x4c5480, 0x7c84ac, 0xb8c0dc, 3), mt(0x2c4ca0, 0x3c64b8, 0x5c88d4, 0), mt(0x101c5c, 0x1c3078, 0x284490, 0), mt(0x2c2848, 0x40385c, 0x585074, 2), 0x90b0ff, true},
}

// tileField ระยะถึงขอบของกลุ่มช่องที่ in เป็นจริง ในกลุ่มเป็นลบ
func tileField(in func(x, y int) bool, s float64) S {
	return S{func(x, y float64) float64 {
		cx, cy := int(math.Floor(x/s)), int(math.Floor(y/s))
		me := in(cx, cy)
		d := s * 1.5
		for j := -2; j <= 2; j++ {
			for i := -2; i <= 2; i++ {
				if in(cx+i, cy+j) == me {
					continue
				}
				dx := math.Max(math.Max(float64(cx+i)*s-x, x-float64(cx+i+1)*s), 0)
				dy := math.Max(math.Max(float64(cy+j)*s-y, y-float64(cy+j+1)*s), 0)
				d = math.Min(d, math.Hypot(dx, dy))
			}
		}
		if me {
			return -d
		}
		return d
	}, 0, 0, tkW * tkS, tkH * tkS}
}

func (a S) grow(r float64) S {
	f := a.f
	a.f = func(x, y float64) float64 { return f(x, y) - r }
	return a
}

// ground ลงทะเบียนพื้นสนามทั้งผืนของด่านหนึ่ง วาดครั้งเดียว
func tankGround(key string, g [tkH][tkW]byte, fl *tkFloor, seed uint64) *artDef {
	is := func(b byte) func(x, y int) bool {
		return func(x, y int) bool {
			x, y = max(0, min(tkW-1, x)), max(0, min(tkH-1, y))
			return g[y][x] == b
		}
	}
	return &artDef{x0: 0, y0: 0, x1: tkW * tkS, y1: tkH * tkS, res: 4, f: func(p *Paint) {
		r := RNG{s: seed + 11}
		wd, ht := tkW*tkS, tkH*tkS
		p.Add(box(wd/2, ht/2, wd, ht, 0), Mat{lo: hx(fl.lo), mid: hx(fl.mid), hi: hx(fl.hi), tex: 0.22})
		for i := 0; i < 40; i++ {
			m := fl.patch.A(0.5)
			if i%2 == 0 {
				m = Mat{lo: hx(fl.hi), mid: hx(fl.hi), hi: hx(fl.hi), a: 0.22}
			}
			p.Add(rough(ell(r.F()*wd, r.F()*ht, 10+r.F()*26, 7+r.F()*14, r.F()*3), 5, 0.1), m)
		}
		for i := 0; i < 900; i++ { // กอหญ้า
			x, y := r.F()*wd, r.F()*ht
			l := 1.6 + r.F()*2.2
			p.Add(limb(x, y, x+r.F()*1.6-0.8, y-l, 0.5, 0.18), fl.blade.A(0.75))
		}
		for i := 0; i < 60; i++ { // ดอกไม้กับกรวด
			x, y := r.F()*wd, r.F()*ht
			if i%3 == 0 {
				p.Add(ell(x, y, 1.6+r.F(), 1.1, r.F()), mt(0x5c5870, 0xa8a4b8, 0xe8e4f0, 1.1))
				continue
			}
			m := []Mat{mt(0xd8b0c8, 0xffe0f0, 0xffffff, 0.8), mt(0xd89030, 0xffd860, 0xffffb0, 0.8)}[i%2]
			for k := 0.0; k < 5; k++ {
				p.Add(circ(x+math.Cos(k*1.257)*1.2, y+math.Sin(k*1.257)*1.2, 0.8), m)
			}
			p.Add(circ(x, y, 0.6), mGold)
		}
		mud := tileField(is(','), tkS)
		p.Add(rough(mud.grow(1.6), 1.6, 0.35), fl.mud.Tex(0.5))
		p.Add(rough(mud.grow(-2.6), 1.4, 0.5), Mat{lo: fl.mud.lo, mid: fl.mud.lo.mix(fl.mud.mid, 0.6), hi: fl.mud.mid, tex: 0.4, a: 0.8})
		w := tileField(is('~'), tkS)
		p.Add(rough(w.grow(2.6), 1.2, 0.3), fl.sand.Tex(0.25))
		p.Add(rough(w.grow(-0.8), 0.9, 0.3), mt(0xffffff, 0xf0feff, 0xffffff, 0).A(0.9))
		p.Add(rough(w.grow(-1.8), 0.9, 0.3), Mat{lo: fl.water.lo, mid: fl.water.mid, hi: fl.water.hi})
		p.Add(rough(w.grow(-5), 1.6, 0.25), Mat{lo: fl.deep.lo, mid: fl.deep.mid, hi: fl.deep.hi, a: 0.75})
	}}
}

var (
	tkLive    string
	tkBoard   *artDef
	tkNext    string
	tkNextDef *artDef
)

// parse แปลงข้อความด่านเป็นกระดานเต็ม ใช้วาดพื้นล่วงหน้า
func tankBoard(stage int, duel bool) (string, *artDef) {
	key := fmt.Sprint(duel, stage)
	t := tankGame{duel: duel, stage: stage}
	t.load()
	return key, tankGround(key, t.g, &tkFloors[stage%len(tkFloors)], uint64(stage))
}

func tankWarm(stage int) {
	tkNext, tkNextDef = tankBoard(stage, false)
	go tkNextDef.build()
}

func (g *tankGame) board() *Art {
	key := fmt.Sprint(g.duel, g.stage)
	if tkLive != key {
		if tkBoard != nil {
			tkBoard.free()
		}
		if tkNext == key {
			tkBoard = tkNextDef
		} else {
			_, tkBoard = tankBoard(g.stage, g.duel)
		}
		tkLive = key
		if !g.duel { // เตรียมพื้นด่านถัดไปในเบื้องหลัง
			tankWarm(g.stage + 1)
		}
	}
	return tkBoard.get()
}

func (g *tankGame) Draw(c *Canvas) {
	fl := &tkFloors[g.stage%len(tkFloors)]
	ground := g.board()
	c.Box(0, 0, W, tkTop+4, 0, rgb(0x2c2050), rgb(0x140e28), 0, cInk, 0)
	if g.shake > 0 {
		c.ShX, c.ShY = float64(g.t%3-1)*2, float64(g.t/2%3-1)
	}
	c.Cam(0, -tkTop)
	c.Art(ground, -4, -1, SprOp{SX: 1 + 8.0/W, SY: 1 + 4.0/(tkH*tkS)}) // เผื่อขอบไว้ตอนจอสั่น
	tm := float64(g.t)
	solid := func(x, y int) bool { ch := g.at(x, y); return ch == '#' || ch == '@' }
	for y := 0; y < tkH; y++ { // เงาทอดกับระลอกน้ำอยู่ใต้ทุกอย่าง
		for x := 0; x < tkW; x++ {
			fx, fy := float64(x)*tkS, float64(y)*tkS
			switch g.g[y][x] {
			case '#', '@':
				if !solid(x, y+1) || !solid(x+1, y+1) || !solid(x+1, y) {
					c.Spr("boxsh", fx+10.5, fy+11.5, SprOp{Tint: alpha(cInk, 0.55)})
				}
			case '~':
				a := 0.5 + 0.5*math.Sin(tm/28+float64(x*5+y*3))
				o := math.Mod(tm/9+float64(x*5+y*3), 16)
				c.Line(fx+o-3, fy+5, fx+o+2, fy+5, 1, alpha(cWhite, 0.45*a))
				c.Line(fx+12-o*0.6, fy+11, fx+16-o*0.6, fy+11, 1, alpha(cWhite, 0.35*(1-a)))
			}
		}
	}
	for y := 0; y < tkH; y++ {
		for x := 0; x < tkW; x++ {
			mx, my := float64(x)*tkS+8, float64(y)*tkS+8
			switch g.g[y][x] {
			case '#':
				n := "clay"
				if g.hp[y][x] < tkClayHP {
					n = "clay2"
				}
				c.Spr(n, mx, my, SprOp{Flip: (x+y)%2 == 1})
			case '@':
				c.Spr("rock"+num((x*5+y*3)%3), mx, my, SprOp{Flip: x%2 == 1})
			}
		}
	}
	for _, m := range g.mi {
		c.Shade(m.x, m.y+4, 8, 3, 0.5)
		c.Glow(m.x, m.y, 12, cP[m.own], 0.35+0.2*math.Sin(tm/8))
		c.Spr("i_mine", m.x, m.y, SprOp{Scale: 0.9, Flash: m.t < 35 && m.t/5%2 == 0})
		c.Disc(m.x, m.y, 1.6, cP[m.own])
	}
	if !g.duel {
		bx, by := 15*tkS, 8*tkS
		c.Shade(bx, by+15, 18, 5, 0.8)
		if g.base > 0 {
			c.Glow(bx, by, 40, cGold, 0.22+0.05*math.Sin(tm/20))
			s := 1 + 0.012*math.Sin(tm/18)
			c.Spr("durian", bx, by+17-17, SprOp{Scale: 0.98, SX: 2 - s, SY: s, Flash: g.blinkB > 0 && g.blinkB/5%2 == 1})
		} else {
			c.Spr("smash", bx, by, SprOp{})
		}
	}
	for i := range g.en {
		e := &g.en[i]
		if e.born > 0 {
			r := 4 + float64(e.born%15)*0.8
			c.Shade(e.x, e.y, 9, 7, 0.9)
			c.Glow(e.x, e.y, r*2, rgb(0xc080ff), 0.8)
			continue
		}
		c.Shade(e.x+1, e.y+3, 9, 7, 0.55)
		if e.drop {
			c.Glow(e.x, e.y, 17, cGold, 0.55+0.3*math.Sin(tm/6))
		}
		nm := []string{"ant", "cricket", "rhino", "spitter"}[e.kind-2]
		wob := 0.0
		if g.freeze == 0 {
			wob = math.Sin(float64(e.anim)/3) * 0.7
		}
		c.Spr(nm, e.x+dirs[(e.d+1)%4][0]*wob, e.y+dirs[(e.d+1)%4][1]*wob, SprOp{Rot: e.d, Ang: wob * 0.06, Scale: 0.96, Flash: e.flash > 0 || (g.freeze > 0 && g.freeze < 90 && g.t/6%2 == 0)})
		if g.freeze > 0 {
			c.Box(e.x-9, e.y-9, 18, 18, 4, alpha(pal['c'], 0.35), alpha(pal['b'], 0.45), 1, alpha(cWhite, 0.8), 0)
		}
		if e.drop {
			c.Box(e.x-10, e.y-10, 20, 20, 5, color.RGBA{}, color.RGBA{}, 1.2, alpha(cGold, 0.5+0.5*math.Sin(tm/6)), 0)
		}
	}
	for p := range g.pl {
		t := &g.pl[p]
		if t.dead > 0 || t.out {
			continue
		}
		c.Shade(t.x+1.5, t.y+3, 10, 9, 0.65)
		if fl.night {
			d := dirs[t.d]
			c.Glow(t.x+d[0]*26, t.y+d[1]*26, 32, rgb(0xffe8b0), 0.32)
		}
		nm := "tank"
		if t.anim/4%2 == 1 {
			nm = "tankb"
		}
		c.Spr(fmt.Sprintf("%s@%d", nm, p), t.x, t.y, SprOp{Rot: t.d, Scale: 0.98})
		c.Hero(p, t.x, t.y+0.8+11.6*0.4, HeroPose{Head: true, Scale: 0.4, Up: t.d == 0, Face: []float64{0, 1, 0, -1}[t.d], Blink: g.t/6%30 == p*7})
		for k := 0; k < t.level-1; k++ { // ดาวบอกระดับปืน
			c.Spr("i_star", t.x-3+float64(k)*6, t.y-11, SprOp{Scale: 0.42})
		}
		if t.shield > 0 && (t.shield > 90 || t.shield/6%2 == 0) {
			c.Bubble(t.x, t.y, 12.5, g.t)
		}
	}
	for _, s := range g.sh {
		cl := pal['o']
		if s.own >= 0 {
			cl = cP[s.own]
		}
		n := math.Hypot(s.vx, s.vy) + 0.001
		for k := 3.0; k > 0; k-- {
			c.Glow(s.x-s.vx/n*k*4, s.y-s.vy/n*k*4, 6-k, cl, 0.5)
		}
		c.Glow(s.x, s.y, 11, cl, 0.8)
		if s.own >= 0 {
			c.Spr("shot"+num(s.own), s.x, s.y, SprOp{Ang: math.Atan2(s.vy, s.vx), Scale: 0.9})
		} else {
			c.Spr("shotE", s.x, s.y, SprOp{Scale: 0.85})
		}
	}
	for y := 0; y < tkH; y++ {
		for x := 0; x < tkW; x++ {
			if g.g[y][x] == '%' {
				mx, my := float64(x)*tkS+8, float64(y)*tkS+8
				c.Spr("foliage"+num((x*2+y)%3), mx, my, SprOp{Alpha: 0.95, Ang: math.Sin(tm/50+float64(x+y)) * 0.05, Flip: y%2 == 1})
			}
		}
	}
	for _, it := range g.it {
		if it.t < 150 && it.t/8%2 == 0 {
			continue
		}
		ic := it.icon
		if ic == "durianfix" {
			ic = "i_fix"
		}
		c.ItemIcon(ic, it.x, it.y, g.t)
	}
	g.fx.Draw(c)
	c.ShX, c.ShY = 0, 0
	c.Cam(0, 0)
	c.Box(0, tkTop, W, 7, 0, alpha(cInk, 0.45), color.RGBA{}, 0, cInk, 0)
	if fl.night {
		c.Rect(0, tkTop, W, H, alpha(rgb(0x182868), 0.12))
	}
	c.Glow(60, 40, 260, rgb(fl.light), 0.13)
	c.Spr("vig", 0, 0, SprOp{Tint: rgb(0x140c30), Alpha: 0.8})
	for p := range g.pl {
		it := []hudItem{{icon: "i_heart", txt: num(g.lives[p])}, {icon: "i_mine", txt: num(g.pl[p].mines)}, {icon: "i_star", txt: num(g.score[p])}}
		note := ""
		if g.duel {
			it = []hudItem{{icon: "i_star", txt: fmt.Sprintf("%d/%d", g.kills[p], tkDuelGoal)}, {icon: "i_mine", txt: num(g.pl[p].mines)}}
		} else if g.pl[p].out {
			note = T("หมดชีวิต", "Out of lives")
			if g.lives[1-p] > 1 {
				note = T("กด A ยืมชีวิตเพื่อน", "Press A to borrow a life")
			}
		}
		hud(c, p, 1, it, note)
	}
	if !g.duel {
		c.Text(fmt.Sprintf(T("ด่าน %d   แมลง %d", "Stage %d   Bugs %d"), g.stage+1, len(g.queue)+len(g.en)), 240, 12, 9, cGold, alCenter)
		for k := 0; k < tkBase; k++ {
			o := SprOp{Scale: 0.55}
			if k >= g.base {
				o.Tint = color.RGBA{70, 60, 90, 255}
			}
			c.Spr("i_heart", 220+float64(k)*10, 19.5, o)
		}
	}
	switch g.state {
	case 0:
		if g.duel {
			banner(c, T("ดวลรถถัง", "Tank duel"), fmt.Sprintf(T("ใครยิงโดนครบ %d ครั้งก่อนชนะ", "First to %d hits wins"), tkDuelGoal))
		} else {
			banner(c, fmt.Sprintf(T("ด่าน %d", "Stage %d"), g.stage+1), T("ปกป้องราชาทุเรียน แล้วปราบแมลงให้หมด", "Guard the Durian King and clear out the bugs"))
		}
	case 2:
		banner(c, T("ผ่านด่าน!", "Stage clear!"), "")
	case 3:
		if g.win < 0 {
			s := T("รถถังพังหมดแล้ว", "Both tanks are gone")
			if g.base <= 0 {
				s = T("ราชาทุเรียนแตกแล้ว", "The Durian King has fallen")
			}
			sub := ""
			if g.retry > 0 {
				sub = fmt.Sprintf(T("ลองด่านนี้ใหม่ได้อีก %d ครั้ง", "%d retries left for this stage"), g.retry)
			}
			banner(c, s, sub)
		}
	}
}

func tankLabel(c *Canvas, x, y float64, t int) {
	fl := tkFloors[0]
	c.Box(x, y, 84, 56, 0, rgb(fl.hi), rgb(fl.lo), 0, cInk, 0)
	for i := 0; i < 26; i++ {
		px, py := x+hash2(i, 1)*84, y+hash2(i, 2)*56
		c.Line(px, py, px+1, py-3, 0.9, alpha(rgb(0xc8f088), 0.6))
	}
	c.Spr("durian", x+66, y+42, SprOp{Scale: 0.62})
	for _, p := range [][2]float64{{8, 49}, {24, 49}, {44, 7}, {60, 7}, {76, 7}} {
		c.Shade(x+p[0]+1, y+p[1]+3, 10, 8, 0.6)
		c.Spr("clay", x+p[0], y+p[1], SprOp{})
	}
	c.Shade(x+18, y+27, 11, 8, 0.6)
	c.Spr("tank@0", x+17, y+24, SprOp{Rot: 1, Scale: 1.1})
	c.Hero(0, x+17, y+25+11.6*0.46, HeroPose{Head: true, Scale: 0.46, Face: 1})
	c.Shade(x+42, y+49, 11, 8, 0.6)
	c.Spr("tank@1", x+42, y+46, SprOp{Scale: 1.1})
	c.Hero(1, x+42, y+47+11.6*0.46, HeroPose{Head: true, Scale: 0.46, Up: true})
	k := float64(t % 46)
	if k < 36 {
		c.Glow(x+30+k, y+24, 9, cP[0], 0.8)
		c.Spr("shot0", x+30+k, y+24, SprOp{})
	}
	c.Shade(x+72, y+26, 9, 7, 0.6)
	c.Spr("rhino", x+72, y+24, SprOp{Rot: 3, Flash: k > 36})
}
