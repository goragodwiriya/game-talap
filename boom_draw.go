package main

import (
	"fmt"
	"image/color"
	"math"
)

// ---------- วาดเกมประทัด ----------

var boomIcons = map[byte]string{'b': "i_bomb", 'r': "i_range", 's': "i_speed", 'h': "i_shield"}

func (g *boomGame) Draw(c *Canvas) {
	tm := float64(g.st)
	c.Cam(0, 0)
	c.Spr("fair", 0, 0, SprOp{})
	cols := []color.RGBA{rgb(0xff5a50), rgb(0xffd050), rgb(0x70e070), rgb(0x60b8ff), rgb(0xff90c8)}
	for s := 0.0; s < 4; s++ { // สายไฟงานวัดห้อยเป็นช่วง
		x0 := s * 120
		px, py := x0, 32.0
		for i := 1.0; i <= 12; i++ {
			u := i / 12
			x, y := x0+u*120, 32+math.Sin(u*math.Pi)*8
			c.Line(px, py, x, y, 0.8, rgb(0x181030))
			px, py = x, y
			if int(i)%2 == 0 {
				k := int(s*6+i/2) % 5
				a := 0.45
				if (g.st/20+k)%3 == 0 {
					a = 0.95
				}
				c.Glow(x, y+3, 14, cols[k], a)
				c.Disc(x, y+3, 2.3, cols[k])
				c.Disc(x-0.6, y+2.3, 0.8, alpha(cWhite, 0.9))
			}
		}
	}
	if g.shake > 0 {
		c.ShX, c.ShY = float64(g.st%3-1), float64(g.st/2%3-1)
	}
	c.Cam(-bmX, -bmY)
	c.Box(-5, -5, bmW*bmS+10, bmH*bmS+12, 6, rgb(0x6c4030), rgb(0x3c2028), 1.5, rgb(0xe0a050), 0)
	for y := 0; y < bmH; y += 2 {
		for x := 0; x < bmW; x += 2 {
			c.Clip(0, 0, bmW*bmS, bmH*bmS, func() { c.Spr("boomtile", float64(x)*bmS, float64(y)*bmS, SprOp{}) })
		}
	}
	for i := 0.0; i < 4; i++ { // แสงโคมตกบนพื้น
		c.Glow(40+i*88, 60+math.Mod(i*83, 120), 90, cols[int(i)], 0.13)
	}
	for y := 0; y < bmH; y++ { // เงาของกำแพงกับลัง
		for x := 0; x < bmW; x++ {
			if ch := g.g[y][x]; ch == '@' || ch == '#' {
				c.Spr("boxsh", float64(x)*bmS+12, float64(y)*bmS+14, SprOp{Tint: alpha(cInk, 0.55), Scale: 1.18})
			}
		}
	}
	for y := 0; y < bmH; y++ {
		for x := 0; x < bmW; x++ {
			fx, fy := float64(x)*bmS+10, float64(y)*bmS+10
			switch g.g[y][x] {
			case '@':
				c.Spr("pillar", fx, fy, SprOp{})
			case '#':
				c.Spr("clay", fx, fy-1, SprOp{Scale: 1.12, Flip: (x+y)%2 == 1})
			default:
				if ic := boomIcons[g.item[y][x]]; ic != "" {
					c.ItemIcon(ic, fx, fy, g.t)
				}
			}
		}
		for _, k := range g.cr {
			if k.y == y {
				g.drawCracker(c, k)
			}
		}
		for i := range g.pl {
			if b := &g.pl[i]; !(i == 1 && g.alone) && int(math.Floor(b.y/bmS)) == y {
				g.drawPlayer(c, i, b)
			}
		}
	}
	for y := range g.flame {
		for x := range g.flame[y] {
			f := g.flame[y][x]
			if f == 0 {
				continue
			}
			mx, my := (float64(x)+0.5)*bmS, (float64(y)+0.5)*bmS
			r := math.Min(1, 0.45+float64(f)*0.05)
			al := math.Min(1, 0.15+float64(f)*0.12)
			c.Glow(mx, my, 34, rgb(0xff7a20), 0.6*al)
			for _, d := range dirs[1:3] { // เปลวเชื่อมไปขวากับล่าง
				ax, ay := x+int(d[0]), y+int(d[1])
				if ax < bmW && ay < bmH && g.flame[ay][ax] > 0 {
					c.Spr("puff", mx+d[0]*10, my+d[1]*10, SprOp{Alpha: al, Scale: r * 0.86, Ang: tm/7 + float64(x)})
				}
			}
			c.Spr("puff", mx, my, SprOp{Alpha: al, Scale: r * (1.05 + 0.08*math.Sin(tm/2+float64(x+y))), Ang: tm/9 + float64(x*2+y)})
		}
	}
	g.fx.Draw(c)
	c.ShX, c.ShY = 0, 0
	c.Cam(0, 0)
	c.Spr("vig", 0, 0, SprOp{Tint: rgb(0x140c30)})
	g.sides(c)
	left := max(0, (bmSudden-g.t+59)/60)
	col := cWhite
	s := fmt.Sprintf("%d:%02d", left/60, left%60)
	if left == 0 {
		s = T("กำแพงกำลังบีบ!", "Walls closing in!")
		if g.t/10%2 == 0 {
			col = pal['r']
		}
	}
	c.Panel(170, 2, 140, 28, rgb(0x3c2f68), cGold)
	c.Text(fmt.Sprintf(T("ยกที่ %d", "Round %d"), g.round+1), 240, 13, 9.5, cGold, alCenter)
	c.Text(s, 240, 26, 12, col, alCenter)
	switch g.state {
	case 0:
		s := T("คนสุดท้ายที่ยืนอยู่ได้แต้ม ครบ 3 แต้มชนะ", "Last one standing scores. First to 3 wins")
		if g.mode == 2 {
			s = T("ช่วยกันไล่แมลงให้หมด ชนะ 3 ยกก่อน", "Team up and clear out the bugs. First to 3 rounds")
		}
		banner(c, fmt.Sprintf(T("ยกที่ %d", "Round %d"), g.round+1), s)
	case 2:
		s := T("เสมอ ไม่มีใครได้แต้ม", "Draw, nobody scores")
		switch {
		case g.mode == 2 && g.last == 0:
			s = T("ทีมเราชนะยกนี้!", "Your team takes the round!")
		case g.last == 0 || g.last == 1 && g.mode != 2:
			s = fmt.Sprintf(T("ผู้เล่น %d ชนะยกนี้!", "Player %d takes the round!"), g.last+1)
		case g.last > 1:
			s = T("แมลงชนะยกนี้", "The bugs take the round")
		}
		banner(c, s, "")
	}
}

func (g *boomGame) drawCracker(c *Canvas, k cracker) {
	x, y := (float64(k.x)+0.5)*bmS, (float64(k.y)+0.5)*bmS
	sp := 7.0
	if k.t < 40 {
		sp = 2.4
	}
	s := 1 + 0.07*math.Sin(float64(k.t)/sp)
	c.Shade(x, y+7, 8, 3, 0.7)
	if k.t < 40 {
		c.Glow(x, y, 24, rgb(0xff5030), 0.3+0.3*math.Sin(float64(k.t)/2.4))
	}
	c.Spr("i_bomb", x, y-1, SprOp{Scale: 1.05, SX: 2 - s, SY: s, Flash: k.t < 24 && k.t/3%2 == 0})
	fx, fy := x+5.6, y-11
	c.Glow(fx, fy, 9+3*math.Sin(float64(k.t)*1.3), rgb(0xffc040), 0.95)
	for i := 0.0; i < 5; i++ {
		a := i*1.257 + float64(k.t)*0.7
		c.Line(fx, fy, fx+math.Cos(a)*3.6, fy+math.Sin(a)*3.6, 0.7, rgb(0xfff0a0))
	}
}

func (g *boomGame) drawPlayer(c *Canvas, i int, b *bomber) {
	if !b.alive || (b.inv > 0 && b.inv/4%2 == 0) {
		return
	}
	up := 0.0
	if b.hop > 0 {
		up = math.Sin(float64(b.hop)/18*math.Pi) * 16
	}
	c.Shade(b.x, b.y+7.5, 8, 2.8, 0.7)
	if i > 1 {
		g.drawBug(c, i, b.x, b.y+7.5-up, b.d == 3, 1)
	} else {
		ps := HeroPose{Face: []float64{0, 1, 0, -1}[b.d], Up: b.d == 0, Air: up > 0, Blink: g.t/6%30 == i*7, Scale: 0.74}
		if b.walk != 0 {
			ps.Walk = b.walk * 2.2
		}
		c.Hero(i, b.x, b.y+8-up, ps)
		if b.hopCD > 0 && b.hop == 0 {
			c.Box(b.x-7, b.y+10, 14, 2.4, 1.2, alpha(cInk, 0.7), alpha(cInk, 0.7), 0, cInk, 0)
			c.Box(b.x-6.4, b.y+10.5, 12.8*(1-float64(b.hopCD)/bmHopCD), 1.4, 0.7, cWhite, pal['c'], 0, cInk, 0)
		}
	}
	if b.shield > 0 {
		c.Bubble(b.x, b.y-1-up, 13, g.t)
	}
}

func (g *boomGame) drawBug(c *Canvas, i int, x, y float64, flip bool, a float64) {
	if i%2 == 0 {
		c.Spr("hopper", x, y, SprOp{Flip: flip, Scale: 0.88, Alpha: a})
		return
	}
	n := "fly"
	if g.st/4%2 == 0 {
		n = "fly2"
	}
	c.Spr(n, x, y-7, SprOp{Flip: flip, Scale: 0.88, Alpha: a})
}

// sides กล่องสถานะข้างสนาม คนซ้าย 1 ขวา 2 ถัดลงมาเป็นบอต
func (g *boomGame) sides(c *Canvas) {
	for i := range g.pl {
		b := &g.pl[i]
		if i == 1 && g.alone {
			continue
		}
		x, y := 5.0, 48.0
		if i%2 == 1 {
			x = 417
		}
		if i > 1 {
			y = 158
		}
		if g.mode == 2 && i%2 == 1 && i < 2 {
			x, y = 5, 158
		}
		if g.mode == 2 && i == 2 {
			x, y = 417, 48
		}
		edge := rgb(0x8a7cc0)
		if i < 2 {
			edge = cP[i]
		}
		c.Box(x, y+2, 58, 104, 9, alpha(cInk, 0.6), alpha(cInk, 0.6), 0, cInk, 6)
		c.Box(x, y, 58, 104, 9, alpha(rgb(0x44366e), 0.94), alpha(rgb(0x1e163a), 0.94), 1.4, edge, 0)
		c.Glow(x+29, y+18, 26, edge, 0.35)
		if i < 2 {
			c.Hero(i, x+29, y+31, HeroPose{KO: !b.alive, Scale: 0.95})
			if i == 1 && c.who == plCPU {
				c.cpuTag(x+29, y+1)
			}
		} else {
			a := 1.0
			if !b.alive {
				a = 0.35
			}
			g.drawBug(c, i, x+29, y+28, i%2 == 1, a)
		}
		w := g.wins[i]
		if g.mode == 2 {
			w = g.wins[i/2*2]
		}
		for k := 0; k < bmGoal; k++ {
			n := "gem0"
			if k < w {
				n = "gem1"
			}
			c.Spr(n, x+17+float64(k)*12, y+42, SprOp{})
		}
		for k, v := range []struct {
			ic string
			n  int
		}{{"i_bomb", b.cap}, {"i_range", b.rng}, {"i_speed", b.speed + 1}} {
			yy := y + 60 + float64(k)*16
			c.Spr(v.ic, x+18, yy, SprOp{Scale: 0.92})
			c.Text(num(v.n), x+39, yy+4, 12, cWhite, alCenter)
		}
	}
}

func boomLabel(c *Canvas, x, y float64, t int) {
	for i := 0; i < 6; i++ {
		c.Spr("boomtile", x+float64(i%3)*40, y+float64(i/3)*40-8, SprOp{})
	}
	c.Glow(x+42, y+28, 60, rgb(0xffb060), 0.3)
	for _, p := range [][2]float64{{70, 9}, {70, 47}, {11, 47}} {
		c.Shade(x+p[0]+1, y+p[1]+5, 11, 8, 0.7)
		c.Spr("clay", x+p[0], y+p[1], SprOp{Scale: 1.05})
	}
	c.Hero(0, x+13, y+27, HeroPose{Face: 1, Walk: float64(t)/5 + 0.01, Scale: 0.66})
	c.Hero(1, x+72, y+38, HeroPose{Face: -1, Walk: float64(t)/5 + 1, Scale: 0.66})
	f := t % 90
	if f > 60 {
		r := math.Min(1, float64(90-f)*0.06)
		c.Glow(x+42, y+28, 50, rgb(0xff7a20), 0.8*r)
		for i, d := range [][2]float64{{-15, 0}, {15, 0}, {0, -15}, {0, 14}, {0, 0}} {
			c.Spr("puff", x+42+d[0], y+28+d[1], SprOp{Scale: r * 0.95, Ang: float64(t)/9 + float64(i)})
		}
	} else {
		c.Shade(x+42, y+36, 8, 3, 0.7)
		c.Spr("i_bomb", x+42, y+28, SprOp{Scale: 1.1 + 0.05*math.Sin(float64(t)/5), Flash: f > 40 && f/4%2 == 0})
		c.Glow(x+48, y+17, 10, rgb(0xffc040), 0.9)
	}
}
