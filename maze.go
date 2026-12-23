package main

import (
	"fmt"
	"math"
)

// ---------- เขาวงกตผีตาโขน ----------
// เก็บลูกชุบให้หมดเขาวงกต เก็บกลองไว้ตีตอนคับขัน ผีจะหยุดมาเต้น

const (
	mzW, mzH  = 30, 15
	mzS       = 16.0
	mzStages  = 8
	mzRounds  = 3 // โหมดแข่งเล่นกี่เขาวงกต
	mzDance   = 300
	mzDrumRad = 130.0
)

type mzMap [mzH][mzW]byte // # กำแพง . ลูกชุบ D กลอง ' ' ว่าง

// mzBuild ขุดเขาวงกตครึ่งซ้ายแบบไม่มีทางตัน แล้วสะท้อนไปครึ่งขวา
// ใช้เมล็ดคงที่ต่อด่าน ด่านเดียวกันจึงหน้าตาเหมือนเดิมทุกครั้ง
func mzBuild(n int) (m mzMap) {
	r := RNG{s: uint64(n)*7919 + 12345}
	for y := range m {
		for x := range m[y] {
			m[y][x] = '#'
		}
	}
	const cw, ch = 7, 7
	at := func(x, y int) *byte { return &m[y*2+1][x*2+1] }
	*at(0, 0) = '.'
	st := [][2]int{{0, 0}}
	for len(st) > 0 {
		c := st[len(st)-1]
		var op []int
		for d, v := range dirs {
			x, y := c[0]+int(v[0]), c[1]+int(v[1])
			if x >= 0 && y >= 0 && x < cw && y < ch && *at(x, y) == '#' {
				op = append(op, d)
			}
		}
		if len(op) == 0 {
			st = st[:len(st)-1]
			continue
		}
		v := dirs[op[r.N(len(op))]]
		dx, dy := int(v[0]), int(v[1])
		m[c[1]*2+1+dy][c[0]*2+1+dx] = '.'
		*at(c[0]+dx, c[1]+dy) = '.'
		st = append(st, [2]int{c[0] + dx, c[1] + dy})
	}
	mirror := func() {
		for y := range m {
			for x := 0; x < mzW/2; x++ {
				m[y][mzW-1-x] = m[y][x]
			}
		}
	}
	// ทางเชื่อมสองครึ่ง และอุโมงค์ข้างจอ
	m[7][14], m[7][0] = '.', '.'
	m[1+2*r.N(3)][14], m[13-2*r.N(3)][14] = '.', '.'
	mirror()
	for y := 0; y < ch; y++ { // เจาะทางตันให้เป็นวง
		for x := 0; x < cw; x++ {
			ways := 0
			var op [][2]int
			for _, v := range dirs {
				px, py := x*2+1+int(v[0]), y*2+1+int(v[1])
				if m[py][px] != '#' {
					ways++
				} else if qx, qy := px+int(v[0]), py+int(v[1]); qx > 0 && qy > 0 && qx < 14 && qy < mzH-1 {
					op = append(op, [2]int{px, py})
				}
			}
			if (ways < 2 || ways == 2 && r.N(4) == 0) && len(op) > 0 {
				o := op[r.N(len(op))]
				m[o[1]][o[0]] = '.'
				mirror()
			}
		}
	}
	m[1][1], m[13][1] = 'D', 'D'
	m[7][0] = ' '
	mirror()
	return
}

type walker struct {
	x, y float64
	d    int
	mov  bool
}

func (w *walker) cell() (int, int) {
	return int(math.Mod(math.Floor(w.x/mzS)+mzW, mzW)), int(w.y / mzS)
}

// lane เดินตามแนวทางเดิน พอถึงกลางช่องจึงถามทิศใหม่จาก turn (คืน -1 คือหยุด)
func (w *walker) lane(sp float64, turn func(x, y int) int) {
	cx, cy := (math.Floor(w.x/mzS)+0.5)*mzS, (math.Floor(w.y/mzS)+0.5)*mzS
	v := dirs[w.d]
	to := (cx-w.x)*v[0] + (cy-w.y)*v[1]
	w.mov = true
	if to >= 0 && to <= sp {
		w.x, w.y = cx, cy
		sp -= to
		x, y := w.cell()
		d := turn(x, y)
		if d < 0 {
			w.mov = false
			return
		}
		w.d = d
		v = dirs[d]
	}
	w.x, w.y = w.x+v[0]*sp, w.y+v[1]*sp
	if w.x < 0 {
		w.x += W
	} else if w.x >= W {
		w.x -= W
	}
}

type mzPl struct {
	walker
	want, hold int
	lives      int
	dead, inv  int
	out        bool
	stun       int
	gas        float64
	drums      int
	candy      int
	score      int
	combo      int
	beat       int // เพิ่งตีกลอง ใช้ตอนวาด
}

type mzGhost struct {
	walker
	kind  int
	wait  int // รอออกจากกลางสนาม
	dance int
	fly   bool // โดนส่งกลับ ลอยกลับบ้าน
	turns int
}

type mazeGame struct {
	race   bool
	alone  bool
	stage  int
	m      mzMap
	left   int
	pl     [2]mzPl
	gh     []mzGhost
	gift   [3]int // x y เวลาที่เหลือของขนมพิเศษ
	state  int
	st, t  int
	retry  int
	r      RNG
	fx     Parts
	shake  int
	done   *Result
	wave   [3]float64 // วงคลื่นกลอง x y รัศมี ใช้เฉพาะวาด
	waveP  int
	waveOn int
}

func newMaze(mode int, seed uint64) Game {
	g := &mazeGame{race: mode == 1, retry: 2, r: RNG{s: seed | 1}}
	g.fx.r = RNG{s: seed ^ 5}
	n := mzStages
	if g.race {
		n = mzRounds
	}
	g.stage = startLevel(n)
	for p := range g.pl {
		g.pl[p].lives = 3
	}
	g.load()
	return g
}

func (g *mazeGame) Alone() {
	g.alone = true
	g.pl[0].lives, g.pl[1].lives, g.pl[1].out = 5, 0, true
	g.load()
}

func (g *mazeGame) mapNo() int {
	if g.race {
		return g.stage*2 + 1
	}
	return g.stage
}

func (g *mazeGame) load() {
	g.m = mzBuild(g.mapNo())
	g.left = 0
	for y := range g.m {
		for x := range g.m[y] {
			if g.m[y][x] == '.' {
				g.left++
			}
		}
	}
	g.state, g.st, g.t, g.gift = 0, 0, 0, [3]int{}
	n := min(5, 3+g.stage/3)
	if g.alone {
		n--
	}
	g.gh = nil
	for i := 0; i < n; i++ {
		e := mzGhost{kind: i % 5, wait: 30 + i*110}
		e.x, e.y, e.d = (14.5+float64(i%2))*mzS, 7.5*mzS, 3-2*(i%2)
		g.gh = append(g.gh, e)
	}
	for p := range g.pl {
		q := &g.pl[p]
		q.drums = max(q.drums, 1)
		if !q.out {
			g.place(p)
		}
	}
}

func (g *mazeGame) place(p int) {
	q := &g.pl[p]
	q.x, q.y, q.d = 1.5*mzS, 11.5*mzS, 0
	if p == 1 {
		q.x = W - 1.5*mzS
	}
	q.want, q.hold, q.dead, q.inv, q.stun, q.gas, q.combo = -1, 0, 0, 130, 0, 100, 0
}

func (g *mazeGame) open(x, y int) bool {
	return y >= 0 && y < mzH && g.m[y][(x+mzW)%mzW] != '#'
}

func (g *mazeGame) up(p int) bool { return g.pl[p].dead == 0 && !g.pl[p].out }

func (g *mazeGame) Step(in [2]Pad) {
	g.st++
	g.fx.Step()
	if g.shake > 0 {
		g.shake--
	}
	if g.waveOn > 0 {
		g.waveOn--
		g.wave[2] += 6
	}
	for p := range g.pl { // กดทิศรอไว้ได้
		q := &g.pl[p]
		if q.hold > 0 {
			q.hold--
		}
		if d := padDir(in[p], q.want); d >= 0 {
			q.want, q.hold = d, 26
		} else if q.hold == 0 {
			q.want = -1
		}
	}
	switch g.state {
	case 0:
		if g.st > 90 {
			g.state, g.st = 1, 0
			play("go")
		}
		return
	case 2:
		if g.st > 140 {
			last := mzStages
			if g.race {
				last = mzRounds
			}
			if g.stage+1 >= last {
				g.finish()
				return
			}
			g.stage++
			prewarm(fmt.Sprint("maze", min(g.mapNo()+1, mzStages-1)))
			for p := range g.pl {
				if q := &g.pl[p]; q.out && !(g.alone && p == 1) {
					q.out, q.lives = false, 1
				}
			}
			g.load()
		}
		return
	case 3:
		if g.st > 120 {
			if g.retry > 0 { // เล่นด่านเดิมต่อ ลูกชุบที่เก็บแล้วไม่ต้องเก็บใหม่
				g.retry--
				for p := range g.pl {
					if q := &g.pl[p]; !(g.alone && p == 1) {
						q.out, q.lives, q.drums = false, 3, max(q.drums, 1)
						g.place(p)
					}
				}
				for i := range g.gh {
					g.gh[i].fly = true
				}
				g.state, g.st = 0, 40
				return
			}
			g.finish()
		}
		return
	}
	g.t++
	for p := range g.pl {
		g.stepP(p, in[p])
	}
	g.stepGhosts()
	if g.gift[2] > 0 {
		g.gift[2]--
	} else if g.t%1100 == 700 { // ขนมพิเศษโผล่กลางเขาวงกต
		for try := 0; try < 60; try++ {
			x, y := 6+g.r.N(18), 1+g.r.N(13)
			if g.open(x, y) {
				g.gift = [3]int{x, y, 600}
				break
			}
		}
	}
	if g.left == 0 {
		g.state, g.st = 2, 0
		play("clear")
	} else if g.pl[0].out && g.pl[1].out {
		g.state, g.st = 3, 0
	}
}

func (g *mazeGame) stepP(p int, in Pad) {
	q := &g.pl[p]
	if q.out {
		if in.Hit[kA] && g.pl[1-p].lives > 1 && !g.race && !g.alone {
			g.pl[1-p].lives--
			q.out, q.lives = false, 1
			g.place(p)
			play("revive")
		}
		return
	}
	if q.dead > 0 {
		if q.dead--; q.dead == 0 {
			if !g.race {
				if q.lives--; q.lives <= 0 {
					q.out = true
					return
				}
			}
			g.place(p)
			play("revive")
		}
		return
	}
	if q.inv > 0 {
		q.inv--
	}
	if q.beat > 0 {
		q.beat--
	}
	if q.stun > 0 {
		q.stun--
		q.mov = false
		return
	}
	sp := 1.3
	if in.Held[kA] && q.gas > 0 && q.mov { // วิ่ง
		sp = 1.95
		q.gas = max(0, q.gas-0.75)
		if g.t%5 == 0 {
			g.fx.Burst(q.x, q.y+5, 1, 0.4, "wl")
		}
	} else if !in.Held[kA] {
		q.gas = min(100, q.gas+0.2)
	}
	if q.want >= 0 && (q.want+2)%4 == q.d { // กลับหลังหันได้ทันที
		q.d = q.want
	}
	q.lane(sp, func(x, y int) int {
		if q.want >= 0 && g.open(x+int(dirs[q.want][0]), y+int(dirs[q.want][1])) {
			return q.want
		}
		if g.open(x+int(dirs[q.d][0]), y+int(dirs[q.d][1])) {
			return q.d
		}
		return -1
	})
	x, y := q.cell()
	near := abs((float64(x)+0.5)*mzS-q.x)+abs((float64(y)+0.5)*mzS-q.y) < 7
	if near {
		switch g.m[y][x] {
		case '.':
			g.m[y][x] = ' '
			g.left--
			q.candy++
			q.score += 2
			play("move")
			g.fx.Burst(q.x, q.y, 2, 0.6, "ymc")
		case 'D':
			if q.drums < 3 {
				g.m[y][x] = ' '
				q.drums++
				play("power")
				g.fx.Pop(q.x, q.y-12, T("ได้กลอง", "Drum!"), cP[p])
			}
		}
		if g.gift[2] > 0 && g.gift[0] == x && g.gift[1] == y {
			g.gift[2] = 0
			q.score += 50
			q.candy += 10
			q.gas = 100
			play("life")
			g.fx.Burst(q.x, q.y, 16, 1.6, "yowm")
			g.fx.Pop(q.x, q.y-12, "+50", cP[p])
		}
	}
	if in.Hit[kB] {
		if q.drums > 0 {
			g.drum(p)
		} else {
			play("clink")
		}
	}
}

// drum ตีกลอง ผีในวงหยุดมาเต้น ตอนแข่งกันอีกฝ่ายก็เผลอเต้นด้วย
func (g *mazeGame) drum(p int) {
	q := &g.pl[p]
	q.drums--
	q.combo, q.beat = 0, 30
	g.wave, g.waveP, g.waveOn = [3]float64{q.x, q.y, 6}, p, 22
	g.shake = 6
	play("drum")
	play("boom")
	for i := range g.gh {
		if e := &g.gh[i]; !e.fly && math.Hypot(e.x-q.x, e.y-q.y) < mzDrumRad {
			e.dance = mzDance - g.stage*14
		}
	}
	if o := &g.pl[1-p]; g.race && g.up(1-p) && o.inv == 0 && math.Hypot(o.x-q.x, o.y-q.y) < mzDrumRad {
		o.stun = 80
	}
}

// field ระยะเดินจากจุดหนึ่งไปทุกช่อง
func (g *mazeGame) field(x, y int) (f [mzH][mzW]int) {
	for i := range f {
		for j := range f[i] {
			f[i][j] = 999
		}
	}
	x = (x + mzW) % mzW
	y = max(0, min(mzH-1, y))
	f[y][x] = 0
	q := [][2]int{{x, y}}
	for len(q) > 0 {
		c := q[0]
		q = q[1:]
		for _, d := range dirs {
			nx, ny := (c[0]+int(d[0])+mzW)%mzW, c[1]+int(d[1])
			if g.open(nx, ny) && f[ny][nx] == 999 {
				f[ny][nx] = f[c[1]][c[0]] + 1
				q = append(q, [2]int{nx, ny})
			}
		}
	}
	return
}

func (g *mazeGame) stepGhosts() {
	calm := g.t%1500 < 330 // ช่วงที่ผีแยกย้าย ให้คนหายใจ
	for i := range g.gh {
		e := &g.gh[i]
		if e.wait > 0 {
			e.wait--
			continue
		}
		sp := 1.02 + 0.035*float64(g.stage)
		if g.alone {
			sp -= 0.06
		}
		if g.left < 26 { // ใกล้หมดแล้วผีเร่งขึ้น
			sp += 0.1
		}
		switch {
		case e.fly:
			dx, dy := 15*mzS-e.x, 7.5*mzS-e.y
			d := math.Hypot(dx, dy)
			if d < 3 {
				e.x, e.y, e.fly, e.dance, e.wait = 14.5*mzS, 7.5*mzS, false, 0, 100
				continue
			}
			e.x, e.y = e.x+dx/d*2.6, e.y+dy/d*2.6
			continue
		case e.dance > 0:
			e.dance--
			sp = 0
		}
		if sp > 0 {
			e.lane(sp, func(x, y int) int { return g.chase(e, x, y, calm) })
		}
		for p := range g.pl {
			q := &g.pl[p]
			if !g.up(p) || math.Hypot(q.x-e.x, q.y-e.y) > 11 {
				continue
			}
			if e.dance > 0 {
				e.fly, e.dance = true, 0
				q.combo++
				pt := 20 * q.combo
				q.score += pt
				play("stomp")
				g.fx.Burst(e.x, e.y, 18, 2, "yomcw")
				g.fx.Pop(e.x, e.y-10, fmt.Sprint("+", pt), cP[p])
			} else if q.inv == 0 {
				g.caught(p)
			}
		}
	}
}

func (g *mazeGame) caught(p int) {
	q := &g.pl[p]
	q.dead = 80
	g.shake = 10
	play("hurt")
	g.fx.Burst(q.x, q.y, 26, 2.2, [2]string{"rRoy", "pPmw"}[p])
	if g.race {
		n := min(q.candy, 8)
		q.candy -= n
		if n > 0 {
			g.fx.Pop(q.x, q.y-12, fmt.Sprint("-", n), pal['r'])
		}
	}
}

// chase ผีแต่ละตัวเลือกทางต่างกัน
func (g *mazeGame) chase(e *mzGhost, x, y int, calm bool) int {
	e.turns++
	var op []int
	for d, v := range dirs {
		if (d+2)%4 != e.d && g.open(x+int(v[0]), y+int(v[1])) {
			op = append(op, d)
		}
	}
	if len(op) == 0 {
		return (e.d + 2) % 4
	}
	if len(op) == 1 {
		return op[0]
	}
	var q *mzPl
	bd := 1e9
	for p := range g.pl {
		if k := &g.pl[p]; g.up(p) {
			d := math.Hypot(k.x-e.x, k.y-e.y)
			if e.kind == 2 { // ตัวนี้ชอบตามคนที่เก็บได้มากกว่า
				d = -float64(k.candy)
			}
			if d < bd {
				q, bd = k, d
			}
		}
	}
	if q == nil || calm || e.kind == 3 && g.r.N(2) == 0 || g.r.N(9) == 0 {
		return op[g.r.N(len(op))]
	}
	tx, ty := q.cell()
	switch e.kind {
	case 1: // ดักหน้า
		for k := 0; k < 4 && g.open(tx+int(dirs[q.d][0]), ty+int(dirs[q.d][1])); k++ {
			tx, ty = (tx+int(dirs[q.d][0])+mzW)%mzW, ty+int(dirs[q.d][1])
		}
	case 4: // เฝ้ากลองที่ใกล้คน
		b := 999
		for _, c := range [][2]int{{1, 1}, {1, 13}, {mzW - 2, 1}, {mzW - 2, 13}} {
			if v := abs1(c[0]-tx) + abs1(c[1]-ty); g.m[c[1]][c[0]] == 'D' && v < b && v > 3 {
				b = v
			}
		}
	}
	f := g.field(tx, ty)
	best, bv := op[0], 1<<20
	for _, d := range op {
		if v := f[y+int(dirs[d][1])][(x+int(dirs[d][0])+mzW)%mzW]; v < bv {
			best, bv = d, v
		}
	}
	return best
}

func (g *mazeGame) finish() {
	a, b := &g.pl[0], &g.pl[1]
	r := &Result{Win: 2, Lines: [][3]string{{T("ลูกชุบ", "Sweets"), fmt.Sprint(a.candy), fmt.Sprint(b.candy)}}}
	if g.race {
		r.Win = 3
		if a.candy > b.candy {
			r.Win = 0
		} else if b.candy > a.candy {
			r.Win = 1
		}
	} else {
		if g.state == 3 {
			r.Win = -1
		}
		r.BestID, r.Score = "maze", a.score+b.score
		r.Lines = append(r.Lines, [3]string{T("คะแนน", "Score"), fmt.Sprint(a.score), fmt.Sprint(b.score)})
	}
	g.done = r
}

func (g *mazeGame) Done() *Result { return g.done }

func (g *mazeGame) Bot(b *cpu) Pad { return g.think(b, 1) }

func (g *mazeGame) think(b *cpu, p int) Pad {
	return b.lag([]int{14, 7, 3}[b.skill], func() (h [kCount]bool) {
		q := &g.pl[p]
		if g.state != 1 || !g.up(p) {
			return
		}
		// ผีไปถึงแต่ละช่องเร็วแค่ไหน
		var risk [mzH][mzW]int
		for y := range risk {
			for x := range risk[y] {
				risk[y][x] = 999
			}
		}
		px, py := q.cell()
		near := 999
		for i := range g.gh {
			e := &g.gh[i]
			if e.fly || e.dance > 60 || e.wait > 60 {
				continue
			}
			x, y := e.cell()
			f := g.field(x, y)
			near = min(near, f[py][px])
			for y := range risk {
				for x := range risk[y] {
					risk[y][x] = min(risk[y][x], f[y][x])
				}
			}
		}
		type nd struct{ x, y, n, first int }
		var seen [mzH][mzW]bool
		seen[py][px] = true
		qu := []nd{{px, py, 0, -1}}
		dir := -1
		for len(qu) > 0 && dir < 0 {
			c := qu[0]
			qu = qu[1:]
			if c.first >= 0 {
				ch := g.m[c.y][c.x]
				goal := ch == '.' || ch == 'D' && q.drums < 3 || g.gift[2] > 60 && g.gift[0] == c.x && g.gift[1] == c.y
				for i := range g.gh {
					e := &g.gh[i]
					if x, y := e.cell(); e.dance > c.n*12+20 && x == c.x && y == c.y {
						goal = true
					}
				}
				if goal {
					dir = c.first
					break
				}
			}
			for d, v := range dirs {
				x, y := (c.x+int(v[0])+mzW)%mzW, c.y+int(v[1])
				if !g.open(x, y) || seen[y][x] || risk[y][x] <= c.n+3-b.skill/2 && q.inv < 40 {
					continue
				}
				seen[y][x] = true
				f := c.first
				if f < 0 {
					f = d
				}
				qu = append(qu, nd{x, y, c.n + 1, f})
			}
		}
		if dir < 0 { // ไม่มีทางปลอดภัย ไปทางที่ห่างผีสุด
			bv := -1
			for d, v := range dirs {
				x, y := (px+int(v[0])+mzW)%mzW, py+int(v[1])
				if g.open(x, y) && risk[y][x] > bv {
					dir, bv = d, risk[y][x]
				}
			}
		}
		if dir >= 0 {
			h[dirKey[dir]] = true
		}
		h[kB] = near <= 3 && q.drums > 0 && q.inv == 0 && b.r.N(3) <= b.skill
		h[kA] = near < 6 && q.gas > 10 || g.race && b.skill == 2 && q.gas > 60
		return
	})
}
