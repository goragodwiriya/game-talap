package main

import (
	"fmt"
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
	alone bool
	soft  bool // เครื่องระดับง่าย ไม่ไล่วางประทัดใส่คน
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

// Alone เล่นคนเดียวกับแมลงสองตัว
func (g *boomGame) WithCPU(skill int) { g.soft = skill == 0 }

func (g *boomGame) Alone() {
	g.alone = true
	g.load()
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
	g.pl[1].alive = !g.alone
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
			if j == i || !o.alive || (g.mode == 2 && o.bot == b.bot) || g.soft && !o.bot {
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
	mateNear := g.mode == 2 && !b.bot && g.pl[1-i].alive // เครื่องที่เป็นเพื่อน ไม่วางใกล้คน
	if mateNear {
		ox, oy := g.pl[1-i].cell()
		mateNear = abs1(ox-cx)+abs1(oy-cy) <= b.rng
	}
	if n < b.cap && !mateNear && (crate(cx, cy) || foe(cx, cy)) && g.r.N(3) == 0 {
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
