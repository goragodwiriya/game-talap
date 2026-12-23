package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
)

// HeroPose ท่าของตัวเอก x,y ที่ส่งให้ Hero คือกึ่งกลางเท้า
type HeroPose struct {
	Face  float64 // -1 ซ้าย 1 ขวา 0 หันหน้าตรง
	Up    bool    // หันหลัง
	Walk  float64 // มุมก้าว 0 = ยืน
	Air   bool
	Blink bool
	Alpha float64
	SY    float64 // ยุบตัว
	Vy    float64
	KO    bool
	Dash  bool
	Scale float64 // 0 = 0.72
	Head  bool    // เฉพาะหัว ไม่มีมือเท้า
}

// Hero วาดเงาะ (0) หรือมังคุด (1) จากชิ้นส่วน ตัว ตา มือ เท้า
func (c *Canvas) Hero(id int, x, y float64, p HeroPose) {
	k := p.Scale
	if k == 0 {
		k = 0.72
	}
	n := string(rune('0' + id))
	face := p.Face
	flip := face < 0
	dir := 1.0
	if flip {
		dir = -1
	}
	sx, sy, lean, bob := 1.0, 1.0, 0.0, 0.0
	f1, f2, l1, l2, h1 := -3.6, 3.6, 0.0, 0.0, 0.0
	switch {
	case p.Air:
		f1, f2, l1, l2, h1 = -4, 3, -0.5, 1.5, 4
		q := clamp(-p.Vy/5, -1, 1)
		sx, sy, lean = 1-abs(q)*0.06, 1+abs(q)*0.09, 0.06
	case p.Walk != 0:
		s, cs := math.Sin(p.Walk), math.Cos(p.Walk)
		f1, f2 = s*5, -s*5
		l1, l2 = math.Max(0, cs)*3, math.Max(0, -cs)*3
		lean, bob, h1 = 0.10*abs(face), -abs(s)*1.4, s*2.5
	}
	if p.SY != 0 {
		sx, sy = 2-p.SY, p.SY
	}
	if p.Dash {
		sx, sy, lean = 1.14, 0.9, 0.2
	}
	if p.KO {
		lean = 0.35
	}
	by := y + (-11.6*sy+bob)*k
	op := func(o SprOp) SprOp {
		o.Flip, o.Scale, o.Alpha = flip, k, p.Alpha
		return o
	}
	limbs := !p.Head
	if limbs {
		c.Spr("foot"+n, x+f2*dir*k, y-(1.8+l2)*k, op(SprOp{}))
		c.Spr("hand"+n, x-9.2*dir*k, by+(3+h1)*k, op(SprOp{}))
	}
	body := "hero"
	if p.Up {
		body = "back"
	}
	c.Spr(body+n, x, by, op(SprOp{Ang: lean * dir, SX: sx, SY: sy}))
	if !p.Up {
		e := "eyes"
		if p.Blink {
			e = "blink"
		}
		if p.KO {
			e = "ko"
		}
		o := 0.9
		if face != 0 {
			o = 1.9
		}
		c.Spr(e, x+o*dir*k, by+0.9*k, op(SprOp{Ang: lean * dir, SY: sy}))
	}
	if limbs {
		c.Spr("foot"+n, x+f1*dir*k, y-(1.8+l1)*k, op(SprOp{}))
		c.Spr("hand"+n, x+9.4*dir*k, by+(3-h1)*k, op(SprOp{}))
	}
}

// ItemIcon ของช่วยในลูกแก้วลอยขึ้นลง
func (c *Canvas) ItemIcon(icon string, x, y float64, t int) {
	a := float64(t) / 16
	d := math.Sin(a) * 1.2
	c.Shade(x, y+9, 7, 2.4, 0.5)
	c.Glow(x, y+d, 17+math.Sin(a*2)*1.5, cGold, 0.5)
	s := 0.86 + 0.03*math.Sin(a*1.7)
	c.Spr("orb", x, y+d, SprOp{Scale: s})
	c.Spr(icon, x, y+d, SprOp{Scale: 0.95})
}

// Bubble เกราะป้องกันตัว
func (c *Canvas) Bubble(x, y, r float64, t int) {
	a := float64(t) / 12
	c.Glow(x, y, r*1.7, pal['c'], 0.5+0.12*math.Sin(a))
	c.Box(x-r, y-r, r*2, r*2, r, alpha(pal['c'], 0.10), alpha(pal['b'], 0.28), 1, alpha(rgb(0xe0fbff), 0.85), 0)
	for k := 0.0; k < 3; k++ {
		c.Disc(x+math.Cos(a+k*2.1)*r, y+math.Sin(a+k*2.1)*r, 1.1, cWhite)
	}
	c.Disc(x-r*0.45, y-r*0.5, r*0.14, alpha(cWhite, 0.9))
}

// ---------- แถบสถานะ ----------

type hudItem struct {
	icon string
	txt  string
	n, m int // ถ้า m > 0 วาดไอคอน m ดวง สว่าง n ดวง
}

// hud แถบมุมจอของผู้เล่น note คือข้อความแทนไอคอน
func hud(c *Canvas, p int, k float64, items []hudItem, note string) {
	if p == 1 && c.who == plSolo {
		return
	}
	cx, cy, cz, shx, shy := c.CX, c.CY, c.Z, c.ShX, c.ShY
	c.Cam(0, 0)
	c.ShX, c.ShY = 0, 0
	size := 9.5 * k
	w := 23 * k
	if note != "" {
		w += c.TextW(note, size*0.86) + 8*k
		items = nil
	}
	for _, it := range items {
		if it.m > 0 {
			w += float64(it.m)*9*k + 4*k
		} else {
			w += 12*k + c.TextW(it.txt, size) + 6*k
		}
	}
	h := 18 * k
	x, y := 5.0, 4.0
	if p == 1 {
		x = W - 5 - w
	}
	c.Box(x, y+1.5, w, h, h/2, alpha(cInk, 0.5), alpha(cInk, 0.5), 0, cInk, 4)
	edge := cP[p]
	c.Box(x, y, w, h, h/2, alpha(rgb(0x3c2f68), 0.86), alpha(rgb(0x1c1438), 0.86), 1.1*k, edge, 0)
	c.Hero(p, x+10.5*k, y+h/2+7.2*k, HeroPose{Scale: 0.62 * k, Head: true})
	if p == 1 && c.who == plCPU {
		c.cpuTag(x+w-14, y+h+6)
	}
	tx := x + 21*k
	if note != "" {
		c.Text(note, tx, y+h/2+3.2*k, size*0.86, cWhite, alLeft)
	}
	for _, it := range items {
		if it.m > 0 {
			for i := 0; i < it.m; i++ {
				o := SprOp{Scale: 0.62 * k}
				if i >= it.n {
					o.Tint = color.RGBA{70, 60, 90, 255}
				}
				c.Spr(it.icon, tx+4.5*k+float64(i)*9*k, y+h/2, o)
			}
			tx += float64(it.m)*9*k + 4*k
			continue
		}
		c.Spr(it.icon, tx+5*k, y+h/2, SprOp{Scale: 0.68 * k})
		c.Text(it.txt, tx+12*k, y+h/2+3.5*k, size, cWhite, alLeft)
		tx += 12*k + c.TextW(it.txt, size) + 6*k
	}
	c.CX, c.CY, c.Z, c.ShX, c.ShY = cx, cy, cz, shx, shy
}

// cpuTag ป้ายบอกว่าคนนี้เครื่องเล่น
func (c *Canvas) cpuTag(x, y float64) {
	c.Box(x-15, y-4.5, 30, 10, 5, rgb(0x4a3c74), rgb(0x2a2050), 0.8, cP[1], 0)
	c.Text(T("เครื่อง", "CPU"), x, y+3, 7.5, cWhite, alCenter)
}

func num(n int) string { return fmt.Sprint(n) }

// ---------- ไอคอนแอป ----------

// into วาดภาพอื่นย่อลงในผืนนี้
func (p *Paint) into(name string, x, y, k float64) {
	q := *p
	q.ox, q.oy, q.res, q.wrap = (p.ox-x)/k, (p.oy-y)/k, p.res*k, 0
	defs[name].f(&q)
}

func iconArt(px int) *image.RGBA {
	p := newPaint(0, 0, 64, 64, float64(px)/64)
	p.Add(box(32, 32, 29, 30, 9), mt(0x8a3c18, 0xf0a030, 0xffe890, 7).Spec(0.5))
	p.Add(box(32, 58, 17, 5, 1.6), mt(0x2a1c3c, 0x4a3a64, 0x6c5c88, 2))
	for i := 0.0; i < 5; i++ {
		p.Add(box(20.5+i*5.8, 59, 1.9, 3.6, 0.6), mGold)
	}
	for i := 0.0; i < 3; i++ {
		p.Add(box(24+i*8, 7.6, 2.6, 1, 0.9), mt(0x8a3c18, 0xa85420, 0xc87030, 0))
	}
	p.Add(box(32, 31, 24.5, 20, 5), mt(0x3a2050, 0x4c2c68, 0x6c4488, 0))
	scr := box(32, 31, 22.6, 18, 4)
	p.Add(scr, mt(0xfff0b8, 0x9cd0f4, 0x3f74d8, 0))
	p.Add(both(scr, circ(44, 21, 6)), mt(0xfff0a0, 0xfffbe0, 0xffffff, 0))
	p.Add(both(scr, box(32, 52, 40, 9, 0)), mt(0x3c9a48, 0x7ccb4e, 0xdcf57a, 2))
	for i, x := range []float64{21.5, 42.5} {
		n := string(rune('0' + i))
		k := 0.92
		for _, o := range []float64{-4, 4} {
			p.into("foot"+n, x+o*k, 44, k)
		}
		p.into("hero"+n, x, 34.4, k)
		p.into("eyes", x+0.8, 35.4, k)
	}
	return p.image()
}

func appIcon() []image.Image {
	var out []image.Image
	for _, k := range []int{32, 64, 128, 256} {
		out = append(out, iconArt(k))
	}
	return out
}
