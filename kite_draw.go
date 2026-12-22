package main

import (
	"fmt"
	"math"
)

// ---------- วาดเกมว่าว ----------

func (g *kiteGame) Draw(c *Canvas) {
	id := 5 + min(g.stage, 2)
	th := useTheme(id)
	tm := float64(g.st + g.stage*999 + g.t)
	st := float64(g.st)
	c.Back(func() {
		c.Sky(th, tm*0.6, tm*3)
		c.Layer(id, "far", tm*0.12, 262, 1)
		c.Glow(W/2, 250, 280, rgb(th.haze), 0.16)
		c.Layer(id, "mid", tm*0.42, 262, 1)
		c.Layer(id, "near", tm*1.1, 262, 1)
		c.Rays(th, tm)
	})
	if g.shake > 0 {
		c.ShX, c.ShY = float64(g.st%3-1), float64(g.st/2%3-1)
	}
	if g.str > 0 {
		a, b := &g.pl[0], &g.pl[1]
		an := math.Atan2(b.y-a.y, b.x-a.x)
		l := math.Hypot(b.x-a.x, b.y-a.y)
		c.stamp(c.glow, (a.x+b.x)/2, (a.y+b.y)/2, l/2+12, 13+2*math.Sin(st/3), an, alpha(rgb(0xff90e0), 0.9), true)
		c.Line(a.x, a.y, b.x, b.y, 3.4, rgb(0x90e8ff))
		c.Line(a.x, a.y, b.x, b.y, 1.6, cWhite)
		for k := 0; k < 5; k++ {
			t := math.Mod(st/24+float64(k)/5, 1)
			x, y := a.x+(b.x-a.x)*t, a.y+(b.y-a.y)*t
			c.Glow(x, y, 9, cGold, 1)
			c.Disc(x, y, 1.6, cWhite)
		}
	}
	for i := range g.en {
		e := &g.en[i]
		n := map[byte]string{'m': "fly", 'd': "dragonfly", 't': "moth", 'b': "beetle", 'L': "lamp1"}[e.kind]
		o := SprOp{Flip: true, Flash: e.flash > 0}
		y := e.y
		switch e.kind {
		case 'm':
			if e.t/3%2 == 0 {
				n = "fly2"
			}
		case 'd':
			o.SY = 0.82 + 0.18*math.Sin(float64(e.t)*0.9)
		case 't':
			o.SY = 0.72 + 0.28*math.Sin(float64(e.t)/4)
		case 'L':
			o.Flip = false
			o.Ang = math.Sin(float64(e.t)/20) * 0.08
			c.Glow(e.x, e.y, 34, rgb(0xffa040), 0.7)
			y -= 9
		}
		c.Spr(n, e.x, y, o)
	}
	if b := g.boss; b != nil && (b.dying == 0 || b.dying/3%2 == 0) {
		bt := float64(b.t)
		if b.dying == 0 {
			c.Glow(b.x, b.y, 74, rgb(0xff5070), 0.22+0.06*math.Sin(bt/12))
		}
		switch b.kind {
		case 0:
			c.Spr("queen", b.x, b.y, SprOp{Flash: b.flash > 0, Ang: math.Sin(bt/20) * 0.05, SY: 1 + 0.015*math.Sin(bt/3)})
		case 1:
			for k := len(b.trail)/12*12 - 12; k >= 12; k -= 12 {
				c.Spr("grubseg", b.trail[k][0], b.trail[k][1], SprOp{Flash: b.flash > 0, Ang: math.Sin(bt/9+float64(k)) * 0.1})
			}
			c.Spr("grubhead", b.x, b.y, SprOp{Flash: b.flash > 0})
		case 2:
			j := 0.0
			if b.rush > 0 && b.rush < 55 {
				j = float64(b.t%3-1) * 2
				a := 0.22 + 0.16*math.Sin(bt/2)
				c.Box(0, b.y-16, b.x-30, 32, 4, alpha(rgb(0xff4050), a), alpha(rgb(0xff4050), a), 0, cInk, 6)
			}
			c.Spr("king", b.x+j, b.y, SprOp{Flash: b.flash > 0})
		}
	}
	for _, it := range g.it {
		c.ItemIcon(it.icon, it.x, it.y, g.st)
	}
	for p := range g.pl {
		q := &g.pl[p]
		if !g.up(p) || (q.inv > 0 && q.inv/4%2 == 0) {
			continue
		}
		px, py := q.x-13, q.y
		for k := 1; k < 11; k++ { // หางว่าวพลิ้ว
			t := float64(k)
			tx, ty := q.x-13-t*4, q.y+math.Sin(st/6-t*0.8)*t*0.8-q.tilt*t*5
			c.Line(px, py, tx, ty, 2.4-t*0.12, cP[p])
			if k%3 == 0 {
				c.Spr("tail0", tx, ty, SprOp{Ang: math.Sin(st/6-t) * 0.4, Scale: 0.8})
			}
			px, py = tx, ty
		}
		if th.night {
			c.Glow(q.x, q.y, 34, cP[p], 0.35)
		}
		c.Spr("kite"+num(p), q.x, q.y, SprOp{Ang: q.tilt})
		c.Hero(p, q.x-1, q.y+8, HeroPose{Face: 1, Air: true, Scale: 0.62})
		if q.shield > 0 {
			c.Bubble(q.x, q.y, 20, g.st)
		}
	}
	for _, s := range g.sh {
		if s.own >= 0 {
			c.Glow(s.x, s.y, 9, cP[s.own], 0.8)
			c.Spr("shot"+num(s.own), s.x, s.y, SprOp{Ang: math.Atan2(s.vy, s.vx)})
			continue
		}
		k := 1.0
		if s.big {
			k = 1.6
		}
		c.Glow(s.x, s.y, 9*k, rgb(0xff5030), 0.7)
		c.Disc(s.x, s.y, 4.3*k, rgb(0x5c1028))
		c.Spr("shotE", s.x, s.y, SprOp{Scale: k})
	}
	g.fx.Draw(c)
	c.ShX, c.ShY = 0, 0
	c.Spr("vig", 0, 0, SprOp{Tint: rgb(0x140c30)})
	for p := range g.pl {
		q := &g.pl[p]
		note := ""
		if q.out {
			note = T("หมดชีวิต", "Out of lives")
			if !g.race && g.pl[1-p].lives > 1 {
				note = T("กด A ยืมชีวิตเพื่อน", "Press A to borrow a life")
			}
		}
		hud(c, p, 1.1, []hudItem{{icon: "i_heart", txt: num(q.lives)}, {icon: "i_star", txt: num(q.score)}}, note)
	}
	c.Spr("i_string", 183, 13, SprOp{Scale: 0.95})
	meter(c, 193, 8, 104, 9, g.gauge/100, rgb(0xff90d0), rgb(0x70e0ff))
	if b := g.boss; b != nil {
		nm := []string{T("ราชินียุง", "Mosquito Queen"), T("หนอนแก้วยักษ์", "Giant Caterpillar"), T("ด้วงเหล็ก", "Iron Beetle")}[b.kind]
		c.Text(nm, 240, 33, 11, cGold, alCenter)
		meter(c, 120, 38, 240, 9, float64(b.hp)/float64(b.mx), rgb(0xff6058), rgb(0xffb050))
	}
	switch g.state {
	case 0:
		nm := []string{T("ทุ่งลมว่าว", "Kite Wind Fields"), T("ชายทะเลยามเย็น", "Evening Shore"), T("คืนพายุแมลง", "Night of the Swarm")}[g.stage]
		banner(c, fmt.Sprintf(T("ด่าน %d  %s", "Stage %d  %s"), g.stage+1, nm), T("กด B ค้างเพื่อขึงสายป่านคมระหว่างว่าวสองตัว", "Hold B to stretch a cutting string between both kites"))
	case 2:
		banner(c, T("ผ่านด่าน!", "Stage clear!"), "")
	case 3:
		banner(c, T("ว่าวขาดหมดแล้ว", "Both kites are down"), "")
	}
	if g.st == 30 && g.stage < 2 {
		prewarm(bgNames(id + 1)...)
	}
}

func kiteLabel(c *Canvas, x, y float64, t int) {
	labelSky(c, 6, x, y, float64(t)*0.1)
	c.Box(x-4, y+46, 100, 20, 2, rgb(0x9c5a8c), rgb(0x4c3474), 0, cInk, 0)
	d := math.Sin(float64(t)/18) * 2
	ax, ay, bx, by := x+24, y+15+d, x+32, y+39-d
	c.stamp(c.glow, (ax+bx)/2, (ay+by)/2, 18, 7, math.Atan2(by-ay, bx-ax), alpha(rgb(0xff90e0), 0.9), true)
	c.Line(ax, ay, bx, by, 1.6, cWhite)
	for p, q := range [][2]float64{{ax, ay}, {bx, by}} {
		px, py := q[0]-8, q[1]
		for k := 1.0; k < 7; k++ {
			tx, ty := q[0]-8-k*3, q[1]+math.Sin(float64(t)/6-k*0.8)*k*0.6
			c.Line(px, py, tx, ty, 1.6, cP[p])
			px, py = tx, ty
		}
		c.Spr("kite"+num(p), q[0], q[1], SprOp{Scale: 0.68})
		c.Hero(p, q[0], q[1]+6, HeroPose{Face: 1, Air: true, Scale: 0.44})
	}
	c.Spr("dragonfly", x+70, y+14-d, SprOp{Flip: true, Scale: 0.8})
	c.Spr("beetle", x+68, y+34+d, SprOp{Flip: true, Scale: 0.8})
	s := ax + 16 + float64(t%18)*1.2
	c.Glow(s, ay, 7, cP[0], 0.8)
	c.Spr("shot0", s, ay, SprOp{Scale: 0.7})
}
