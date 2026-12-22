package main

import (
	"fmt"
	"image/color"
	"math"
)

// ---------- ประทัดป่วนงานวัด ----------

const (
	bmW, bmH = 17, 11
	bmS      = 20.0
	bmX      = 70.0
	bmY      = 46.0
	bmFuse   = 150
	bmFlame  = 26
	bmGoal   = 3
	bmSudden = 4500 // 75 วินาทีแล้วกำแพงเริ่มบีบ
	bmHopCD  = 200
)

type bomber struct {
	x, y   float64
	d      int
	alive  bool
	bot    bool
	speed  int
	cap    int
	rng    int
	shield int
	inv    int
	walk   float64
	hop    int // เฟรมที่ลอยอยู่
	hopCD  int
	fx, fy float64
	tx, ty float64
	wait   int
	goal   [2]int
	hasG   bool
	panic  int
}

type cracker struct {
	x, y int
	own  int
	t    int
	rng  int
}

type boomGame struct {
	mode  int // 0 ดวล 1 ดวลมีบอต 2 จับคู่สู้บอต
	g     [bmH][bmW]byte
	item  [bmH][bmW]byte // ของที่ซ่อนหรือวางอยู่ 0 ไม่มี
	flame [bmH][bmW]int
	cr    []cracker
	pl    []bomber
	wins  [5]int
	round int
	state int
	st, t int
	last  int
	spi   int
	order [][2]int
	r     RNG
	fx    Parts
	shake int
	done  *Result
}

func newBoom(mode int, seed uint64) Game {
	g := &boomGame{mode: mode, r: RNG{s: seed | 1}}
	g.fx.r = RNG{s: seed ^ 3}
	// ลำดับกำแพงบีบเป็นก้นหอยจากขอบนอก
	x0, y0, x1, y1 := 1, 1, bmW-2, bmH-2
	for x0 <= x1 && y0 <= y1 {
		for x := x0; x <= x1; x++ {
			g.order = append(g.order, [2]int{x, y0})
		}
		for y := y0 + 1; y <= y1; y++ {
			g.order = append(g.order, [2]int{x1, y})
		}
		for x := x1 - 1; x >= x0 && y1 > y0; x-- {
			g.order = append(g.order, [2]int{x, y1})
		}
		for y := y1 - 1; y > y0 && x1 > x0; y-- {
			g.order = append(g.order, [2]int{x0, y})
		}
		x0, y0, x1, y1 = x0+1, y0+1, x1-1, y1-1
	}
	g.load()
	return g
}

func (g *boomGame) load() {
	g.cr, g.t, g.st, g.state, g.spi = nil, 0, 0, 0, 0
	g.flame = [bmH][bmW]int{}
	g.item = [bmH][bmW]byte{}
	corners := [4][2]int{{1, 1}, {bmW - 2, bmH - 2}, {bmW - 2, 1}, {1, bmH - 2}}
	n := 2
	if g.mode > 0 {
		n = 4
	}
	if g.mode == 2 { // ทีมคนอยู่ฝั่งซ้าย แมลงอยู่ฝั่งขวา
		corners = [4][2]int{{1, 1}, {1, bmH - 2}, {bmW - 2, 1}, {bmW - 2, bmH - 2}}
	}
	g.pl = nil
	for i := 0; i < n; i++ {
		c := corners[i]
		g.pl = append(g.pl, bomber{x: (float64(c[0]) + 0.5) * bmS, y: (float64(c[1]) + 0.5) * bmS, d: 2, alive: true, bot: i > 1, cap: 1, rng: 2, wait: 60})
	}
	for y := range g.g {
		for x := range g.g[y] {
			ch := byte('.')
			if x == 0 || y == 0 || x == bmW-1 || y == bmH-1 || (x%2 == 0 && y%2 == 0) {
				ch = '@'
			} else {
				near := false
				for _, c := range corners { // เว้นมุมเกิดทั้งสี่ให้เดินออกได้
					if abs1(c[0]-x)+abs1(c[1]-y) < 3 {
						near = true
					}
				}
				if !near && g.r.N(100) < 68 {
					ch = '#'
					switch v := g.r.N(100); {
					case v < 13:
						g.item[y][x] = 'b'
					case v < 26:
						g.item[y][x] = 'r'
					case v < 35:
						g.item[y][x] = 's'
					case v < 40:
						g.item[y][x] = 'h'
					}
				}
			}
			g.g[y][x] = ch
		}
	}
}

func (g *boomGame) crackerAt(x, y int) *cracker {
	for i := range g.cr {
		if g.cr[i].x == x && g.cr[i].y == y {
			return &g.cr[i]
		}
	}
	return nil
}

func (g *boomGame) wall(x, y int) bool {
	return x < 0 || y < 0 || x >= bmW || y >= bmH || g.g[y][x] != '.'
}

func (b *bomber) cell() (int, int) { return int(b.x / bmS), int(b.y / bmS) }

func (g *boomGame) solidFor(b *bomber) func(int, int) bool {
	return func(x, y int) bool {
		if g.wall(x, y) {
			return true
		}
		if g.crackerAt(x, y) == nil {
			return false
		}
		// ยืนทับประทัดที่เพิ่งวางอยู่ ยังเดินออกได้
		cx, cy := (float64(x)+0.5)*bmS, (float64(y)+0.5)*bmS
		return !(abs(b.x-cx) < bmS/2+8 && abs(b.y-cy) < bmS/2+8)
	}
}

func (g *boomGame) Step(in [2]Pad) {
	g.st++
	g.fx.Step()
	if g.shake > 0 {
		g.shake--
	}
	switch g.state {
	case 0:
		if g.st > 75 {
			g.state, g.st = 1, 0
			play("go")
		}
		return
	case 2:
		if g.st > 120 {
			for i := range g.pl {
				if g.wins[i] >= bmGoal {
					g.finish(i)
					return
				}
			}
			if g.round >= 8 { // เสมอกันไปเรื่อยๆ ก็ตัดสินจากแต้มที่มี
				g.finishLead()
				return
			}
			g.round++
			g.load()
		}
		return
	}
	g.t++
	for i := range g.pl {
		b := &g.pl[i]
		if !b.alive {
			continue
		}
		var p Pad
		if b.bot {
			p = g.think(i)
		} else {
			p = in[i]
		}
		g.stepB(i, p)
	}
	g.stepCrackers()
	if g.t >= bmSudden && g.t%12 == 0 && g.spi < len(g.order) {
		c := g.order[g.spi]
		g.spi++
		if g.spi == 1 {
			play("warn")
		}
		x, y := c[0], c[1]
		if g.g[y][x] != '@' {
			g.g[y][x] = '@'
			g.item[y][x] = 0
			for i := len(g.cr) - 1; i >= 0; i-- {
				if g.cr[i].x == x && g.cr[i].y == y {
					g.cr = append(g.cr[:i], g.cr[i+1:]...)
				}
			}
			g.fx.Burst((float64(x)+0.5)*bmS, (float64(y)+0.5)*bmS, 6, 1.2, "lgw")
			play("clink")
		}
	}
	for i := range g.pl { // โดนกำแพงทับ รวมถึงคนที่กระโดดแล้วลงมาเจอกำแพงพอดี
		b := &g.pl[i]
		if x, y := b.cell(); b.alive && b.hop == 0 && g.g[y][x] == '@' {
			b.shield, b.inv = 0, 0
			g.kill(i)
		}
	}
	g.judge()
}

func (g *boomGame) judge() {
	hum, bots, lastI := 0, 0, -1
	for i, b := range g.pl {
		if b.alive {
			lastI = i
			if b.bot {
				bots++
			} else {
				hum++
			}
		}
	}
	over := false
	w := -1
	switch g.mode {
	case 2:
		if hum == 0 {
			over, w = true, 2 // ช่อง 2 นับแต้มทีมแมลง
			if bots == 0 {
				w = -1
			}
		} else if bots == 0 {
			over, w = true, 0
		}
	default:
		if hum+bots <= 1 {
			over = true
			if hum+bots == 1 {
				w = lastI
			}
		}
	}
	if !over || (hum+bots > 0 && g.burning()) {
		return
	}
	g.last = w
	if w >= 0 {
		g.wins[w]++
	}
	g.state, g.st = 2, 0
	if w == 0 || w == 1 {
		play("clear")
	} else {
		play("over")
	}
}

// burning รอให้ไฟที่ลุกอยู่ดับก่อนตัดสิน เผื่อคนสุดท้ายโดนด้วยจะได้เสมอ
func (g *boomGame) burning() bool {
	for y := range g.flame {
		for x := range g.flame[y] {
			if g.flame[y][x] > 0 {
				return true
			}
		}
	}
	return false
}

func (g *boomGame) finishLead() {
	best, tie := 0, false
	for i := 1; i < len(g.wins); i++ {
		if g.wins[i] > g.wins[best] {
			best, tie = i, false
		} else if g.wins[i] == g.wins[best] {
			tie = true
		}
	}
	g.finish(best)
	if tie {
		g.done.Win = 3
	}
}

func (g *boomGame) finish(i int) {
	r := &Result{Win: i}
	switch {
	case g.mode == 2:
		r.Win = 2
		if i == 2 {
			r.Win = -1
		}
		r.Lines = [][3]string{{T("ชนะกี่ยก (ทีมเรา : แมลง)", "Rounds (us : bugs)"), fmt.Sprint(g.wins[0]), fmt.Sprint(g.wins[2])}}
	default:
		if i > 1 {
			r.Win = -1
		}
		r.Lines = [][3]string{{T("ชนะกี่ยก", "Rounds won"), fmt.Sprint(g.wins[0]), fmt.Sprint(g.wins[1])}}
	}
	g.done = r
}

func (g *boomGame) Done() *Result { return g.done }

func (g *boomGame) stepB(i int, in Pad) {
	b := &g.pl[i]
	if b.hopCD > 0 {
		b.hopCD--
	}
	if b.inv > 0 {
		b.inv--
	}
	if b.hop > 0 {
		b.hop--
		k := 1 - float64(b.hop)/18
		b.x, b.y = b.fx+(b.tx-b.fx)*k, b.fy+(b.ty-b.fy)*k
		return
	}
	if d := padDir(in, b.d); d >= 0 {
		b.d = d
		if gridMove(&b.x, &b.y, d, 1.15+0.2*float64(b.speed), 8, bmS, g.solidFor(b)) {
			b.walk += 0.14
		}
	} else {
		b.walk = 0
	}
	cx, cy := b.cell()
	if in.Hit[kA] && g.crackerAt(cx, cy) == nil && !g.wall(cx, cy) {
		n := 0
		for _, c := range g.cr {
			if c.own == i {
				n++
			}
		}
		if n < b.cap {
			g.cr = append(g.cr, cracker{cx, cy, i, bmFuse, b.rng})
			play("place")
		}
	}
	if in.Hit[kB] && b.hopCD == 0 {
		dx, dy := int(dirs[b.d][0]), int(dirs[b.d][1])
		for _, n := range []int{2, 1} { // กระโดดข้ามหนึ่งช่อง ถ้าไกลไม่ได้ก็ใกล้
			tx, ty := cx+dx*n, cy+dy*n
			if !g.wall(tx, ty) && g.crackerAt(tx, ty) == nil {
				b.fx, b.fy, b.tx, b.ty = b.x, b.y, (float64(tx)+0.5)*bmS, (float64(ty)+0.5)*bmS
				b.hop, b.hopCD = 18, bmHopCD
				play("jump")
				break
			}
		}
	}
	if it := g.item[cy][cx]; it != 0 && g.g[cy][cx] == '.' {
		g.item[cy][cx] = 0
		msg := ""
		switch it {
		case 'b':
			b.cap = min(b.cap+1, 6)
			msg = T("ประทัด +1", "Crackers +1")
		case 'r':
			b.rng = min(b.rng+1, 8)
			msg = T("แรงขึ้น", "Bigger blast")
		case 's':
			b.speed = min(b.speed+1, 4)
			msg = T("เร็วขึ้น", "Faster")
		case 'h':
			b.shield = 1
			msg = T("เกราะ", "Shield")
		}
		if !b.bot {
			play("power")
			g.fx.Pop(b.x, b.y-12, msg, cP[i])
		}
	}
	if g.flame[cy][cx] > 4 {
		g.kill(i)
	}
}

func (g *boomGame) kill(i int) {
	b := &g.pl[i]
	if !b.alive || b.inv > 0 || b.hop > 0 {
		return
	}
	if b.shield > 0 {
		b.shield, b.inv = 0, 70
		play("clink")
		return
	}
	b.alive = false
	play("hurt")
	cols := "ywN"
	if i < 2 {
		cols = [2]string{"rRwy", "pPwm"}[i]
	}
	g.fx.Burst(b.x, b.y, 26, 2, cols)
}

func (g *boomGame) explode(i int) {
	c := g.cr[i]
	g.cr = append(g.cr[:i], g.cr[i+1:]...)
	play("boom")
	g.shake = 8
	g.burn(c.x, c.y)
	for _, d := range dirs {
		for n := 1; n <= c.rng; n++ {
			x, y := c.x+int(d[0])*n, c.y+int(d[1])*n
			if x < 0 || y < 0 || x >= bmW || y >= bmH || g.g[y][x] == '@' {
				break
			}
			if g.g[y][x] == '#' {
				g.g[y][x] = '.'
				g.flame[y][x] = 4 // ลังแตกแล้วของข้างในยังอยู่
				g.fx.Burst((float64(x)+0.5)*bmS, (float64(y)+0.5)*bmS, 8, 1.4, "nNso")
				break
			}
			g.burn(x, y)
			if o := g.crackerAt(x, y); o != nil && o.t > 3 {
				o.t = 3
			}
		}
	}
}

func (g *boomGame) burn(x, y int) {
	g.flame[y][x] = bmFlame
	if g.item[y][x] != 0 {
		g.item[y][x] = 0
	}
	g.fx.Burst((float64(x)+0.5)*bmS, (float64(y)+0.5)*bmS, 3, 1.2, "yorw")
}

func (g *boomGame) stepCrackers() {
	for y := range g.flame {
		for x := range g.flame[y] {
			if g.flame[y][x] > 0 {
				g.flame[y][x]--
			}
		}
	}
	for i := range g.cr {
		g.cr[i].t--
	}
	for i := 0; i < len(g.cr); i++ {
		if g.cr[i].t <= 0 {
			g.explode(i)
			i = -1
		}
	}
}

// ---------- บอต ----------

// danger อีกกี่เฟรมไฟจะมาถึงแต่ละช่อง 9999 คือปลอดภัย
func (g *boomGame) danger(extra *cracker) [bmH][bmW]int {
	var d [bmH][bmW]int
	for y := range d {
		for x := range d[y] {
			d[y][x] = 9999
			if g.flame[y][x] > 0 {
				d[y][x] = 0
			}
		}
	}
	cs := append([]cracker{}, g.cr...)
	if extra != nil {
		cs = append(cs, *extra)
	}
	for pass := 0; pass < 2; pass++ { // รอบสองเผื่อระเบิดต่อกัน
		for i := range cs {
			c := &cs[i]
			c.t = min(c.t, d[c.y][c.x])
			d[c.y][c.x] = c.t
			for _, v := range dirs {
				for n := 1; n <= c.rng; n++ {
					x, y := c.x+int(v[0])*n, c.y+int(v[1])*n
					if g.wall(x, y) {
						break
					}
					d[y][x] = min(d[y][x], c.t)
				}
			}
		}
	}
	if g.t > bmSudden-200 {
		for k := g.spi; k < g.spi+12 && k < len(g.order); k++ {
			c := g.order[k]
			d[c[1]][c[0]] = min(d[c[1]][c[0]], (k-g.spi)*12+max(0, bmSudden-g.t))
		}
	}
	return d
}

// route หาก้าวแรกไปยังช่องที่ want ยอมรับ โดยไม่เดินผ่านไฟ
func (g *boomGame) route(b *bomber, d *[bmH][bmW]int, limit int, want func(x, y, n int) bool) (int, bool) {
	sx, sy := b.cell()
	type nd struct{ x, y, first, n int }
	seen := map[[2]int]bool{{sx, sy}: true}
	q := []nd{{sx, sy, -1, 0}}
	per := bmS / (1.15 + 0.2*float64(b.speed))
	for len(q) > 0 {
		c := q[0]
		q = q[1:]
		if want(c.x, c.y, c.n) {
			return c.first, true
		}
		if c.n >= limit {
			continue
		}
		o := g.r.N(4)
		for k := 0; k < 4; k++ {
			i := (k + o) % 4
			x, y := c.x+int(dirs[i][0]), c.y+int(dirs[i][1])
			if g.wall(x, y) || g.crackerAt(x, y) != nil || seen[[2]int{x, y}] {
				continue
			}
			at := int(float64(c.n+1) * per)
			if v := d[y][x]; v < 9999 && at > v-14 && at < v+bmFlame+10 {
				continue
			}
			seen[[2]int{x, y}] = true
			f := c.first
			if f < 0 {
				f = i
			}
			q = append(q, nd{x, y, f, c.n + 1})
		}
	}
	return -1, false
}

func (g *boomGame) think(i int) (p Pad) {
	b := &g.pl[i]
	if b.hop > 0 {
		return
	}
	hold := func(d int) {
		p.Held[[4]int{kUp, kRight, kDown, kLeft}[d]] = true
	}
	cx, cy := b.cell()
	d := g.danger(nil)
	sp := 1.15 + 0.2*float64(b.speed)
	if b.hasG { // เดินให้ถึงกลางช่องเป้าหมายก่อนค่อยคิดใหม่
		gx, gy := (float64(b.goal[0])+0.5)*bmS, (float64(b.goal[1])+0.5)*bmS
		blocked := g.wall(b.goal[0], b.goal[1])
		if v := d[b.goal[1]][b.goal[0]]; v < 16 && d[cy][cx] > 60 {
			blocked = true
		}
		if !blocked && (abs(b.x-gx) > sp || abs(b.y-gy) > sp) {
			b.panic++
			if b.panic < 50 {
				if abs(b.x-gx) > sp {
					hold(2 - int(sgn(gx-b.x)))
				} else {
					hold(1 + int(sgn(gy-b.y)))
				}
				return
			}
		}
		b.hasG, b.panic = false, 0
	}
	step := func(dir int) {
		b.goal = [2]int{cx + int(dirs[dir][0]), cy + int(dirs[dir][1])}
		b.hasG = true
		hold(dir)
	}
	if d[cy][cx] < 9999 {
		if dir, ok := g.route(b, &d, 9, func(x, y, n int) bool { return d[y][x] == 9999 }); ok && dir >= 0 {
			step(dir)
		} else if b.hopCD == 0 && d[cy][cx] < 40 {
			b.d = g.r.N(4)
			p.Hit[kB] = true
		}
		return
	}
	if b.wait > 0 {
		b.wait--
		return
	}
	n := 0
	for _, c := range g.cr {
		if c.own == i {
			n++
		}
	}
	foe := func(x, y int) bool {
		for j := range g.pl {
			o := &g.pl[j]
			if j == i || !o.alive || (g.mode == 2 && o.bot) {
				continue
			}
			if ox, oy := o.cell(); (ox == x && abs1(oy-y) <= b.rng-1) || (oy == y && abs1(ox-x) <= b.rng-1) {
				return true
			}
		}
		return false
	}
	crate := func(x, y int) bool {
		for _, v := range dirs {
			ax, ay := x+int(v[0]), y+int(v[1])
			if ax > 0 && ay > 0 && ax < bmW && ay < bmH && g.g[ay][ax] == '#' {
				return true
			}
		}
		return false
	}
	if n < b.cap && (crate(cx, cy) || foe(cx, cy)) && g.r.N(3) == 0 {
		ex := cracker{cx, cy, i, bmFuse, b.rng}
		dd := g.danger(&ex)
		if _, ok := g.route(b, &dd, 7, func(x, y, n int) bool { return dd[y][x] == 9999 }); ok {
			p.Hit[kA] = true
			b.wait = 2
			return
		}
	}
	safe := func(x, y int) bool { return d[y][x] == 9999 }
	if dir, ok := g.route(b, &d, 12, func(x, y, n int) bool {
		return n > 0 && safe(x, y) && (g.item[y][x] != 0 || (n < 7 && crate(x, y)) || foe(x, y))
	}); ok {
		step(dir)
		if g.r.N(4) == 0 {
			b.wait = 8 + g.r.N(22)
		}
		return
	}
	if dir, ok := g.route(b, &d, 3, func(x, y, n int) bool { return n > 0 && safe(x, y) && g.r.N(3) == 0 }); ok {
		step(dir)
	}
	b.wait = 12 + g.r.N(20)
	return
}

// ---------- วาด ----------

func (g *boomGame) Draw(c *Canvas) {
	c.Rect(-4, -4, W+8, H+8, rgb(0x1a1430))
	for i := 0.0; i < 12; i++ { // สายไฟงานวัด
		x := i*44 + 4
		y := 34 + math.Sin(i*math.Pi/2+0.8)*3
		c.Rect(x-22, y-3, 44, 1, rgb(0x3b3350))
		col := []string{"r", "y", "e", "b", "m"}[int(i)%5]
		if (g.st/20+int(i))%3 == 0 {
			c.Disc(x, y, 5, alpha(pal[col[0]], 0.3))
		}
		c.Disc(x, y, 2, pal[col[0]])
	}
	if g.shake > 0 {
		c.ShX, c.ShY = float64(g.st%3-1), float64(g.st/2%3-1)
	}
	c.Cam(-bmX, -bmY)
	c.Rect(-4, -4, bmW*bmS+8, bmH*bmS+8, cInk)
	for y := 0; y < bmH; y++ {
		for x := 0; x < bmW; x++ {
			fx, fy := float64(x)*bmS, float64(y)*bmS
			fl := uint32(0xc99a6b)
			if (x+y)%2 == 0 {
				fl = 0xc08f61
			}
			c.Rect(fx, fy, bmS, bmS, rgb(fl))
			switch g.g[y][x] {
			case '@':
				c.Rect(fx, fy, bmS, bmS, cInk)
				c.Rect(fx+1, fy+1, 18, 18, rgb(0x6b5f94))
				c.Rect(fx+1, fy+1, 18, 5, rgb(0x9588bf))
				c.Rect(fx+1, fy+1, 18, 1, rgb(0xb9aee0))
				c.Rect(fx+1, fy+15, 18, 4, rgb(0x4d4370))
				c.Rect(fx+8, fy+9, 4, 4, rgb(0x857ab0))
				c.Rect(fx+9, fy+10, 2, 2, cGold)
			case '#':
				c.Rect(fx+2, fy+15, 17, 4, alpha(cInk, 0.35))
				c.Spr("clay", fx+10, fy+9, SprOp{})
			default:
				ic := map[byte]string{'b': "i_bomb", 'r': "i_range", 's': "i_speed", 'h': "i_shield"}[g.item[y][x]]
				if ic != "" {
					c.ItemIcon(ic, fx+10, fy+10, g.t)
				}
			}
		}
	}
	for _, k := range g.cr {
		x, y := (float64(k.x)+0.5)*bmS, (float64(k.y)+0.5)*bmS
		s := 0.0
		if k.t/8%2 == 0 || k.t < 40 && k.t/3%2 == 0 {
			s = 0.9
		}
		c.Rect(x-7, y+5, 13, 3, alpha(cInk, 0.35))
		c.Spr("i_bomb", x+1, y-1, SprOp{SY: s, Flash: k.t < 24 && k.t/3%2 == 0})
		c.Rect(x+4+float64(k.t%3), y-9, 2, 2, []color.RGBA{cGold, cWhite, pal['o']}[k.t%3])
	}
	for y := range g.flame {
		for x := range g.flame[y] {
			f := g.flame[y][x]
			if f == 0 {
				continue
			}
			mx, my := (float64(x)+0.5)*bmS, (float64(y)+0.5)*bmS
			r := math.Min(10, float64(f)*0.7)
			for _, d := range dirs {
				ax, ay := x+int(d[0]), y+int(d[1])
				if ax >= 0 && ay >= 0 && ax < bmW && ay < bmH && g.flame[ay][ax] > 0 {
					c.Rect(mx-r*0.7+math.Min(0, d[0]*10), my-r*0.7+math.Min(0, d[1]*10), r*1.4+abs(d[0])*10, r*1.4+abs(d[1])*10, pal['o'])
				}
			}
			c.Disc(mx, my, r, pal['r'])
			c.Disc(mx, my, r*0.8, pal['o'])
			c.Disc(mx, my, r*0.55, pal['y'])
			c.Disc(mx, my, r*0.3, cWhite)
		}
	}
	for i := range g.pl {
		b := &g.pl[i]
		if !b.alive || (b.inv > 0 && b.inv/4%2 == 0) {
			continue
		}
		up := 0.0
		if b.hop > 0 {
			up = math.Sin(float64(b.hop)/18*math.Pi) * 16
		}
		c.Rect(b.x-6, b.y+6, 12, 3, alpha(cInk, 0.35))
		if b.bot {
			n := []string{"hopper", "fly"}[i%2]
			if g.t/8%2 == 0 {
				n = []string{"hopper", "fly2"}[i%2]
			}
			c.Spr(n, b.x, b.y-up, SprOp{Flip: b.d == 3})
		} else {
			f := 0.0
			if b.d == 1 {
				f = 1
			} else if b.d == 3 {
				f = -1
			}
			c.Hero(i, b.x, b.y+8-up, HeroPose{Face: f, Up: b.d == 0, Walk: int(b.walk*2) % 4, Air: up > 0})
			if b.hopCD > 0 && b.hop == 0 {
				c.Rect(b.x-6, b.y+10, 12*(1-float64(b.hopCD)/bmHopCD), 1, cWhite)
			}
		}
		if b.shield > 0 {
			for k := 0; k < 10; k++ {
				a := float64(k)*math.Pi/5 + float64(g.t)/12
				c.Rect(b.x+math.Cos(a)*12, b.y-2-up+math.Sin(a)*12, 2, 2, pal['c'])
			}
		}
	}
	g.fx.Draw(c)
	c.Cam(0, 0)
	c.ShX, c.ShY = 0, 0
	for i := range g.pl {
		b := &g.pl[i]
		// กล่องสถานะข้างสนาม คนซ้าย 1 ขวา 2 ถัดลงมาเป็นบอต
		x, y := 5.0, 52.0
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
			x, y = 417, 52
		}
		edge := rgb(0x5a4d80)
		if i < 2 {
			edge = cP[i]
		}
		c.Panel(x, y, 58, 98, rgb(0x2a2438), edge)
		if i < 2 {
			c.Hero(i, x+29, y+24, HeroPose{KO: !b.alive})
		} else {
			c.Spr([]string{"hopper", "fly"}[i%2], x+29, y+16, SprOp{Alpha: map[bool]float64{true: 1, false: 0.35}[b.alive]})
		}
		w := g.wins[i]
		if g.mode == 2 {
			w = g.wins[i/2*2]
		}
		for k := 0; k < bmGoal; k++ {
			col := rgb(0x4a4066)
			if k < w {
				col = cGold
			}
			c.Disc(x+17+float64(k)*12, y+36, 4, col)
		}
		for k, v := range []struct {
			ic string
			n  int
		}{{"i_bomb", b.cap}, {"i_range", b.rng}, {"i_speed", b.speed + 1}} {
			c.Spr(v.ic, x+18, y+52+float64(k)*16, SprOp{})
			c.Text(fmt.Sprint(v.n), x+38, y+56+float64(k)*16, 11, cWhite, alCenter)
		}
	}
	left := max(0, (bmSudden-g.t+59)/60)
	col := cWhite
	s := fmt.Sprintf("%d:%02d", left/60, left%60)
	if left == 0 {
		s = T("กำแพงกำลังบีบ!", "Walls closing in!")
		if g.t/10%2 == 0 {
			col = pal['r']
		}
	}
	c.Text(fmt.Sprintf(T("ยกที่ %d", "Round %d"), g.round+1), 240, 12, 10, cGold, alCenter)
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

func boomLabel(c *Canvas, x, y float64, t int) {
	for j := 0; j < 3; j++ {
		for i := 0; i < 5; i++ {
			fl := uint32(0xc99a6b)
			if (i+j)%2 == 0 {
				fl = 0xc08f61
			}
			w := 20.0
			if i == 4 {
				w = 4
			}
			h := 20.0
			if j == 2 {
				h = 16
			}
			c.Rect(x+float64(i)*20, y+float64(j)*20, w, h, rgb(fl))
		}
	}
	c.Spr("clay", x+70, y+10, SprOp{})
	c.Spr("clay", x+70, y+46, SprOp{})
	c.Spr("clay", x+10, y+46, SprOp{})
	f := t % 90
	if f > 60 {
		r := math.Min(9, float64(90-f)*0.6)
		for _, d := range [][2]float64{{0, 0}, {-16, 0}, {16, 0}, {0, -16}, {0, 14}} {
			c.Disc(x+42+d[0], y+28+d[1], r, pal['o'])
			c.Disc(x+42+d[0], y+28+d[1], r*0.6, pal['y'])
		}
	} else {
		c.Spr("i_bomb", x+42, y+28, SprOp{Flash: f > 40 && f/4%2 == 0})
	}
	c.Hero(0, x+12, y+22, HeroPose{Face: 1, Walk: t / 8 % 4})
	c.Hero(1, x+72, y+36, HeroPose{Face: -1, Walk: t / 8 % 4})
}
