package main

import (
	"fmt"
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------- วาดเกมกระโดด ----------

type hopView struct {
	w, x, y float64 // ความกว้างที่เห็น กับมุมซ้ายบนของกล้อง
	lv      int     // ด่านที่ตั้งกล้องไว้ +1
}

const hopNear = 330.0 // ซูมใกล้สุด เห็นกว้างเท่านี้

// look เล็งกล้องให้เห็นผู้เล่นทุกคน อยู่ใกล้กันก็ซูมเข้า ห่างกันก็ถอยออก
// ขอบซ้ายขวาไม่เกินกล้องของกติกา (g.cam) จึงไม่มีใครหลุดจอโดยไม่เห็น
func (g *hopGame) look() {
	x0, x1, y0, y1 := 1e9, -1e9, 1e9, -1e9
	for p := range g.pl {
		q := &g.pl[p]
		if q.out || q.dead > 0 || q.x < g.cam-14 || q.x > g.cam+W+14 {
			continue
		}
		x0, x1 = math.Min(x0, q.x), math.Max(x1, q.x)
		y0, y1 = math.Min(y0, math.Min(q.y, 240)), math.Max(y1, math.Min(q.y, 240))
	}
	v := &g.view
	if x0 > x1 {
		x0, x1, y0, y1 = g.cam+W/2, g.cam+W/2, 200, 200
	}
	w := clamp(math.Max(x1-x0+170, (y1-y0+100)*W/H), hopNear, W)
	snap := v.lv != g.lv+1
	if snap {
		v.w, v.lv = w, g.lv+1
	}
	v.w += (w - v.w) * 0.04
	h := v.w * H / W
	tx := clamp((x0+x1)/2-v.w/2+12, g.cam, g.cam+W-v.w)
	ty := clamp((y0+y1)/2-h*0.62, -hpTop, hpH*hpS-h)
	if snap {
		v.x, v.y = tx, ty
	}
	v.x += (tx - v.x) * 0.14
	v.y += (ty - v.y) * 0.07
	// กล้องตามไม่ทันก็ต้องไม่ตัดใครออกจากภาพ
	v.w = math.Min(W, math.Max(v.w, x1-x0+56))
	h = v.w * H / W
	v.x = clamp(v.x, x1+28-v.w, x0-28)
	v.x = clamp(v.x, g.cam, g.cam+W-v.w)
	v.y = clamp(v.y, -hpTop, hpH*hpS-h)
}

var soilCut = map[int]*Art{}

// soilTile ช่องหนึ่งของเนื้อดิน ตัดจากลายใหญ่ 6x6 ช่อง
func soilTile(id, x, y int) *Art {
	k := id*36 + (y%6)*6 + x%6
	a := soilCut[k]
	if a == nil {
		s := getArt(fmt.Sprintf("soil%d", id))
		n := int(hpS * s.res)
		u, w := x%6*n, y%6*n
		a = &Art{s.im.SubImage(image.Rect(u, w, u+n, w+n)).(*ebiten.Image), s.res, 0, 0}
		soilCut[k] = a
	}
	return a
}

func (g *hopGame) Draw(c *Canvas) {
	id := hopLevels[g.lv].th
	th := useTheme(id)
	t := float64(g.t)
	g.look()
	v := g.view
	z := W / v.w
	gy := (14*hpS - v.y) * z
	c.Back(func() {
		c.Sky(th, v.x, t)
		c.Layer(id, "far", v.x*0.12, gy-10*z, z*0.9)
		c.Glow(W/2, gy+10, 300, rgb(th.haze), 0.14)
		c.Layer(id, "mid", v.x*0.3, gy+2*z, z)
		c.Glow(W/2, gy+10, 260, rgb(th.haze), 0.10)
		c.Layer(id, "near", v.x*0.58, gy+6*z, z)
		c.Rays(th, t)
	})
	if g.shake > 0 {
		c.ShY = float64(g.st%3-1) * 1.5
	}
	c.CX, c.CY, c.Z = v.x, v.y, z
	g.world(c, id, th, t)
	c.ShY = 0
	c.Cam(0, 0)
	g.front(c, id, th, t)
	g.hud(c)
	if next := g.lv + 1; g.t == 30 && next < len(hopLevels) { // เตรียมฉากด่านถัดไปไว้ก่อน
		id := hopLevels[next].th
		prewarm(append(bgNames(id), fmt.Sprintf("soil%d", id))...)
	}
}

func (g *hopGame) world(c *Canvas, id int, th *theme, t float64) {
	v := g.view
	x0, x1 := max(0, int(v.x/hpS)-3), min(g.w-1, int((v.x+v.w)/hpS)+3)
	ink := alpha(cInk, 1)
	if id == 4 {
		ink = rgb(0x4c3c88)
	}
	// พุ่มไม้ดอกไม้หลังพื้น
	for x := x0; x <= x1; x++ {
		for y := 1; y < hpH; y++ {
			if g.tile(x, y) != '#' || g.tile(x, y-1) != '.' && g.tile(x, y-1) != 'o' {
				continue
			}
			fx, fy := float64(x)*hpS, float64(y)*hpS
			sw := math.Sin(t/40+float64(x)) * 0.05
			switch h := int(hash2(x, y) * 100); {
			case h < 13:
				c.Spr(fmt.Sprintf("bush%d", id), fx+8, fy+2, SprOp{SY: 1 + sw*0.4})
			case h < 26:
				if id == 2 {
					c.Glow(fx+5, fy-7, 20+sw*30, rgb(0x50d8ff), 0.55)
				}
				c.Spr(fmt.Sprintf("decoA%d", id), fx+5, fy+1, SprOp{Ang: sw})
			case h < 38:
				if id == 2 {
					c.Glow(fx+9, fy-7, 20+sw*30, rgb(0xe080ff), 0.5)
				}
				c.Spr(fmt.Sprintf("decoB%d", id), fx+9, fy+1, SprOp{Ang: sw})
			}
		}
	}
	// น้ำ
	for x := x0; x <= x1; x++ {
		if g.tile(x, hpH-1) != '#' {
			fx := float64(x) * hpS
			for j := 0.0; j < 8; j++ {
				xx := fx + j*2
				w := math.Sin(t/22+xx*0.11)*1.1 + math.Sin(t/37-xx*0.05)*0.8
				y := 14.6*hpS + w
				for q := 0.0; q < 6; q++ {
					c.Rect(xx, y+q*5, 2.05, 5, alpha(tone(rgb(th.water), 1-q*0.08), 0.88))
				}
				c.Rect(xx, y, 2.05, 1.3, rgb(th.waterTop))
				w2 := math.Sin(t/26+xx*0.13+2) * 1.1
				c.Rect(xx, y+5+w2, 2.05, 0.7, alpha(rgb(th.waterTop), 0.45))
			}
		}
	}
	// ดิน วาดทีละชั้นทั้งจอ การ์ดจอจะได้ไม่ต้องสลับงานไปมา
	each := func(f func(x, y, yy int, fx, fy float64)) {
		for y := max(0, int(v.y/hpS)-1); y <= hpH; y++ {
			for x := x0; x <= x1; x++ {
				if yy := min(y, hpH-1); g.tile(x, yy) == '#' {
					f(x, y, yy, float64(x)*hpS, float64(y)*hpS)
				}
			}
		}
	}
	each(func(x, y, yy int, fx, fy float64) { c.Art(soilTile(id, x, y), fx, fy, SprOp{SX: 1.012, SY: 1.012}) })
	each(func(x, y, yy int, fx, fy float64) {
		d := 0
		for d < 6 && y-d-1 >= 0 && g.tile(x, min(y-d-1, hpH-1)) == '#' {
			d++
		}
		if d == 6 {
			c.Rect(fx, fy, 16, 16, alpha(ink, 0.45))
			return
		}
		for j := 0.0; j < 8; j++ { // ยิ่งลึกยิ่งมืด
			c.Rect(fx, fy+j*2, 16, 2, alpha(ink, 0.45*clamp((float64(d)+j/8)/6, 0, 1)))
		}
	})
	each(func(x, y, yy int, fx, fy float64) {
		if x > 0 && g.tile(x-1, yy) != '#' {
			c.Spr("edge", fx, fy, SprOp{Tint: ink})
		}
		if x < g.w-1 && g.tile(x+1, yy) != '#' {
			c.Spr("edge", fx+16, fy, SprOp{Flip: true, Tint: ink})
		}
	})
	for y := 0; y < hpH; y++ {
		for x := x0; x <= x1; x++ {
			if g.tile(x, y) == '#' && g.tile(x, y-1) != '#' {
				c.Spr(fmt.Sprintf("grass%d_%d", id, int(hash2(x, y+9)*4)%4), float64(x)*hpS, float64(y)*hpS, SprOp{})
			}
		}
	}
	for y := 0; y < hpH; y++ {
		for x := x0; x <= x1; x++ {
			fx, fy := float64(x)*hpS, float64(y)*hpS
			switch g.tile(x, y) {
			case '=':
				n := "plankM"
				if g.tile(x-1, y) != '=' {
					n = "plankL"
				} else if g.tile(x+1, y) != '=' {
					n = "plankR"
				}
				c.Spr(n, fx, fy, SprOp{})
			case 'c':
				j := 0.0
				if g.crumb[[2]int{x, y}] > 0 {
					j = math.Sin(t*1.9) * 1.1
				}
				c.Spr("rotten", fx+j, fy, SprOp{})
			case 'X':
				c.Spr("crate", fx, fy, SprOp{})
			case '^':
				c.Spr("thorn", fx, fy, SprOp{})
			case 'D':
				c.Spr("drum", fx, fy, SprOp{})
			case 'o':
				a := t/18 + float64(x*3+y)
				firefly(c, fx+8+math.Cos(a)*2, fy+8+math.Sin(a*1.3)*2.5, t, a)
			case '*':
				s := 1 + math.Sin(t/9)*0.06
				c.Glow(fx+8, fy+8, 20, rgb(0xff5a68), 0.5)
				c.Spr("heart", fx+8, fy+8+math.Sin(t/14)*2, SprOp{Scale: s})
			case 'C':
				c.Spr("post", fx+6, fy+16, SprOp{})
				n := "lamp0"
				if g.lit[x] {
					n = "lamp1"
					c.Glow(fx+20, fy-6, 56+math.Sin(t/7)*2, rgb(0xff9a40), 0.6)
				}
				c.Spr(n, fx+20, fy-15.5, SprOp{Ang: math.Sin(t/30) * 0.07})
			case 'G':
				c.Glow(fx+8, fy-14, 60, rgb(0xffd070), 0.35+0.1*math.Sin(t/20))
				c.Spr("gate", fx+8, fy+16, SprOp{})
				an := math.Sin(t/40) * 0.04
				if g.first >= 0 {
					an = math.Sin(t/5) * 0.3
				}
				c.Spr("bell", fx+8, fy-13, SprOp{Ang: an})
			}
		}
	}
	for _, r := range g.rafts {
		x, y := r.at(g.t)
		c.Shade(x+24, y+11, 20, 3, 0.4)
		c.Spr("raft", x, y, SprOp{})
	}
	for i := range g.en {
		e := &g.en[i]
		if e.dead || e.x < v.x-40 || e.x > v.x+v.w+40 {
			continue
		}
		et := float64(e.t)
		switch e.kind {
		case 's':
			c.Shade(e.x, e.y+0.6, 9, 2, 0.6)
			s := 1 + math.Sin(et/9)*0.05
			c.Spr("snail", e.x, e.y, SprOp{Flip: e.vx < 0, SX: s, SY: 2 - s})
		case 'h':
			n := "hopper"
			if e.vy != 0 {
				n = "hopper2"
			} else {
				c.Shade(e.x, e.y+0.6, 9, 2, 0.6)
			}
			q := g.nearest(e.x)
			c.Spr(n, e.x, e.y, SprOp{Flip: q != nil && q.x < e.x, SY: 1 + math.Sin(et/14)*0.03})
		case 'f':
			n := "fly"
			if e.t/3%2 == 1 {
				n = "fly2"
			}
			c.Spr(n, e.x, e.y-6, SprOp{Flip: e.vx < 0})
		}
	}
	for p := 1; p >= 0; p-- {
		q := &g.pl[p]
		if q.out || q.dead > 0 || (q.inv > 0 && q.inv/4%2 == 0) {
			continue
		}
		air := !q.ground && !q.done
		y := q.y
		if q.done {
			y -= abs(math.Sin(t/7+float64(p)*1.5)) * 9
			air = true
		}
		ps := HeroPose{Face: q.face, Air: air, Vy: q.vy, Dash: q.dash > 0, Scale: 0.95, Blink: g.t/6%30 == p*7}
		if q.ground && q.vx != 0 {
			ps.Walk = q.walk*2.2 + 0.01
		}
		if q.squash > 0 {
			ps.SY = 1 - 0.18*float64(q.squash)/8
		}
		if q.ground {
			c.Shade(q.x, q.y+0.6, 10, 2.2, 0.65)
		}
		if th.night {
			c.Glow(q.x, y-11, 34, rgb(0xffe0a0), 0.22)
		}
		if q.dash > 0 {
			for k := 3.0; k > 0; k-- {
				c.Spr("hero"+num(p), q.x-q.face*k*8, y-11, SprOp{Flip: q.face < 0, Alpha: 0.3 / k, Scale: 0.95})
			}
		}
		c.Hero(p, q.x, y, ps)
	}
	g.fx.Draw(c)
}

func firefly(c *Canvas, x, y, t, a float64) {
	c.Glow(x, y, 13+math.Sin(a*2)*1.5, rgb(0xffcc4c), 0.8)
	c.Spr("firefly", x, y, SprOp{})
	fl := 0.6 + 0.4*abs(math.Sin(t/2+a))
	c.Spr("wing", x, y-1, SprOp{Ang: -0.5, SX: fl})
	c.Spr("wing", x, y-1, SprOp{Ang: 0.5, SX: -fl})
}

// front ใบไม้ปลิว ละอองแสง ใบไม้ใหญ่ใกล้กล้อง
func (g *hopGame) front(c *Canvas, id int, th *theme, t float64) {
	leaf := []string{"leaf0", "leaf0", "", "leaf1", "leaf2"}[id]
	for i := 0; i < 28; i++ {
		l := [4]float64{hash2(i, 1), hash2(i, 2), hash2(i, 3), hash2(i, 4)}
		x := math.Mod(l[0]*600+t*(0.18+l[2]*0.3)-g.view.x*(1.3+l[3]*0.6)+900000, W+60) - 30
		y := math.Mod(l[1]*330+t*(0.15+l[3]*0.18)-g.view.y+3000, H+44) - 22
		if i%3 == 0 || leaf == "" {
			tw := 0.5 + 0.5*math.Sin(t/18+l[2]*20)
			c.Glow(x, y, 3.4+l[2]*3, rgb(th.light), 0.25+0.45*tw)
			continue
		}
		s := 0.9 + l[2]*0.7
		c.Spr(leaf, x+math.Sin(t/30+l[2]*9)*9, y, SprOp{Ang: t/40 + l[3]*6, SX: s, SY: s * math.Cos(t/25+l[0]*9)})
	}
	if id != 4 {
		fr := []string{"frond0", "frond0", "frond1", "frond2"}[id]
		sw := math.Sin(t/70) * 0.03
		x := -math.Mod(g.view.x*0.05, 20)
		c.Spr(fr, x-20, -18, SprOp{Ang: -0.18 + sw, Scale: 1.2})
		c.Spr(fr, W+24+x*0.5, -20, SprOp{Flip: true, Ang: 0.12 - sw, Scale: 1.08})
	}
	c.Spr("vig", 0, 0, SprOp{Tint: rgb(0x140c30)})
}

func (g *hopGame) hud(c *Canvas) {
	for p := range g.pl {
		q := &g.pl[p]
		it := []hudItem{{icon: "heart", n: q.hp, m: max(3, q.hp)}, {icon: "firefly2", txt: num(q.flies)}}
		note := ""
		if g.race {
			it = []hudItem{{icon: "firefly2", txt: num(q.flies)}, {icon: "i_star", txt: num(g.pts(p))}}
		} else if q.out {
			note = fmt.Sprintf(T("รอโคม หรือเก็บอีก %d", "Lantern or %d more"), 20-g.since)
		}
		hud(c, p, 1.3, it, note)
		if !q.out && q.x < g.cam-6 {
			c.Text(fmt.Sprintf(T("< ผู้เล่น %d", "< Player %d"), p+1), 8, 60+float64(p)*14, 11, cP[p], alLeft)
		}
	}
	c.Text(tt(hopLevels[g.lv].name), 240, 17, 11, cGold, alCenter)
	if !g.race {
		c.Text(fmt.Sprintf(T("เริ่มใหม่ได้ %d", "Continues %d"), max(0, g.conts)), 240, 29, 8.5, cWhite, alCenter)
	}
	if g.first >= 0 && g.state == 1 {
		c.Text(fmt.Sprintf(T("รออีกคน %d", "Waiting %d"), g.bell/60+1), 240, 60, 15, cWhite, alCenter)
	}
	switch g.state {
	case 0:
		s := T("ไปตีระฆังที่ปลายทางด้วยกัน", "Reach the bell at the end together")
		if g.race {
			s = T("เก็บหิ่งห้อยให้มากกว่า พุ่งชนเพื่อแย่งได้", "Grab more fireflies. Dash into your rival to steal some")
		}
		banner(c, fmt.Sprintf(T("ด่าน %d  %s", "Level %d  %s"), g.lv+1, tt(hopLevels[g.lv].name)), s)
	case 2:
		banner(c, T("ผ่านด่าน!", "Level clear!"), fmt.Sprintf(T("เงาะ %d คะแนน   มังคุด %d คะแนน", "Rambutan %d   Mangosteen %d"), g.pts(0), g.pts(1)))
	case 3:
		banner(c, T("หมดแรงทั้งคู่", "Both worn out"), "")
	}
}

func hopLabel(c *Canvas, x, y float64, t int) {
	tm := float64(t)
	labelSky(c, 0, x, y, tm*0.12)
	for i := 0; i < 6; i++ {
		c.Art(soilTile(0, i, 0), x+float64(i)*16-4, y+44, SprOp{SX: 1.02})
		c.Spr("grass0_"+num(i%4), x+float64(i)*16-4, y+44, SprOp{})
	}
	c.Spr("plankL", x+50, y+31, SprOp{})
	c.Spr("plankR", x+66, y+31, SprOp{})
	j := abs(math.Sin(tm/16)) * 13
	c.Hero(1, x+14, y+45, HeroPose{Face: 1, Walk: tm/5 + 0.01, Scale: 0.66})
	c.Hero(0, x+36, y+45-j, HeroPose{Face: 1, Air: j > 2, Vy: math.Cos(tm/16) * -3, Scale: 0.66})
	c.Spr("snail", x+66, y+31, SprOp{Flip: true, Scale: 0.72})
	for i := 0.0; i < 3; i++ {
		firefly(c, x+30+i*10, y+13-math.Sin(i*1.5)*3, tm, tm/18+i)
	}
}

// labelSky ฉากย่อบนตลับ
func labelSky(c *Canvas, id int, x, y, off float64) {
	th := &themes[id]
	for i := 0; i < 3; i++ {
		c.Box(x, y+float64(i)*14, 84, 15, 0, rgb(th.sky[i]), rgb(th.sky[i+1]), 0, cInk, 0)
	}
	c.Rect(x, y+42, 84, 14, rgb(th.sky[3]))
	c.Glow(x+60, y+18, 40, rgb(th.sunCol), 0.6)
	c.Disc(x+60, y+18, 5, cWhite)
	c.Spr("cloud1", x+20-math.Mod(off, 10), y+14, SprOp{Scale: 0.34, Tint: rgb(th.cloud)})
	c.Box(x-10, y+34, 60, 40, 20, rgb(0x9ccfa8), rgb(0x6cb87c), 0, cInk, 0)
	c.Box(x+34, y+38, 70, 40, 20, rgb(0x7cc487), rgb(0x5cae6c), 0, cInk, 0)
}
