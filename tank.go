package main

import (
	"fmt"
	"image/color"
	"math"
	"strings"
)

// ---------- เดินบนตาราง ใช้ร่วมกันระหว่างเกมรถถังกับเกมประทัด ----------

var dirs = [4][2]float64{{0, -1}, {1, 0}, {0, 1}, {-1, 0}} // ขึ้น ขวา ลง ซ้าย

func boxFree(x, y, half, ts float64, solid func(int, int) bool) bool {
	h := half - 0.01
	for _, o := range [4][2]float64{{-h, -h}, {h, -h}, {-h, h}, {h, h}} {
		if solid(int(math.Floor((x+o[0])/ts)), int(math.Floor((y+o[1])/ts))) {
			return false
		}
	}
	return true
}

// gridMove เดินไปทาง d ถ้าชนมุมจะช่วยเลื่อนเข้าช่องให้เอง
func gridMove(x, y *float64, d int, sp, half, ts float64, solid func(int, int) bool) bool {
	dx, dy := dirs[d][0], dirs[d][1]
	if boxFree(*x+dx*sp, *y+dy*sp, half, ts, solid) {
		*x += dx * sp
		*y += dy * sp
		return true
	}
	tx, ty := math.Floor(*x/ts), math.Floor(*y/ts)
	cx, cy := (tx+0.5)*ts, (ty+0.5)*ts
	if solid(int(tx+dx), int(ty+dy)) {
		// ชิดกำแพงให้พอดี
		if dx != 0 && (cx-*x)*dx > 0 && boxFree(*x+dx*0.5, *y, half, ts, solid) {
			*x += dx * 0.5
		}
		if dy != 0 && (cy-*y)*dy > 0 && boxFree(*x, *y+dy*0.5, half, ts, solid) {
			*y += dy * 0.5
		}
		return false
	}
	if dx != 0 && *y != cy {
		*y = approach(*y, cy, sp)
		return true
	}
	if dy != 0 && *x != cx {
		*x = approach(*x, cx, sp)
		return true
	}
	return false
}

// padDir ปุ่มที่เพิ่งกดชนะปุ่มที่ค้างอยู่ เลี้ยวจึงไวแม้นิ้วยังไม่ปล่อยปุ่มเก่า
func padDir(p Pad, last int) int {
	order := [4]int{kUp, kRight, kDown, kLeft}
	for i, k := range order {
		if p.Hit[k] {
			return i
		}
	}
	if last >= 0 && p.Held[order[last]] {
		return last
	}
	for i, k := range order {
		if p.Held[k] {
			return i
		}
	}
	return -1
}

// ---------- รถถังพิทักษ์สวน ----------

const (
	tkW, tkH = 30, 15
	tkS      = 16.0
	tkTop    = 26.0
)

const (
	tkDuelGoal = 5
	tkClayHP   = 2
	tkBase     = 5
)

type tank struct {
	x, y   float64
	d      int
	kind   int // 0,1 ผู้เล่น  2.. ศัตรู
	hp     int
	level  int
	shield int
	cool   int
	dead   int // นับถอยหลังเกิดใหม่
	out    bool
	mines  int
	think  int
	anim   int
	flash  int
	born   int
	drop   bool
}

type shell struct {
	x, y, vx, vy float64
	own          int // 0,1 หรือ -1 ศัตรู
	pow          int
}

type mine struct {
	x, y float64
	own  int
	t    int
}

type item struct {
	x, y float64
	icon string
	t    int
}

type tankGame struct {
	duel   bool
	stage  int
	g      [tkH][tkW]byte
	hp     [tkH][tkW]int
	pl     [2]tank
	lives  [2]int
	score  [2]int
	kills  [2]int
	en     []tank
	sh     []shell
	mi     []mine
	it     []item
	spawns [][2]int
	starts [2][2]int
	queue  []int
	next   int
	base   int
	freeze int
	flow   [tkH][tkW]int
	state  int // 0 แนะนำด่าน 1 เล่น 2 ผ่านด่าน 3 จบ
	st     int
	t      int
	shake  int
	r      RNG
	fx     Parts
	win    int
	done   *Result
	retry  int
	blinkB int
}

var tkMaps = []string{
	`s......#.......
...##..#..%%...
...##.....%%.##
.......##......
.%%....##...#..
.%%.@.......#..
....@..#.......
s.....,#...p...
......,#.......
....@..#.......
.%%.@.......#..
.%%....##...#..
...##..##.%%.##
...##.....%%...
s......#.......`,
	`s...%%%....#..s
.##.%%%.##.#...
.##......#...@@
......#..#.....
~~~~..#....##..
~~~~..####.....
......#........
s.@@.......p...
..@@...........
......#........
~~~~..####.....
~~~~..#....##..
......#..#.....
.##......#.#.@@
s##.%%%.##.#...`,
	`s.....@....%%%%
.####.@.##.%%%%
.#..#....#.....
.#..#.%%.#..#..
.#....%%.#..#..
.####......##..
......##.......
s.%%..##...p...
..%%..##.......
......##.......
.####......##..
.#....%%.#..#..
.#..#.%%.#..#..
.####....#.....
s.....@.##.%%%%`,
	`s..,,,,,...#...
.@.,,,,,.@.#.@.
...##.##...#...
.@.#...#.@...@.
...#.@.#...##..
.@.#...#.@.....
...##.##.......
s..,,,,,...p...
...,,,,,.......
...##.##.......
.@.#...#.@.....
...#.@.#...##..
.@.#...#.@...@.
...##.##...#...
s@.,,,,,.@.#.@.`,
	`s....~~~~......
.##..~~~~..##..
.##........##.s
....#..#.......
%%..#..#..~~~..
%%..#..#..~~~..
....#..#.......
s..@@......p...
...@@..........
....#..#.......
%%..#..#..~~~..
%%..#..#..~~~..
....#..#.......
.##........##..
s##..~~~~..##..`,
	`s.#.#.#.#.#.#.#
..#.#.#.#.#.#.#
%%%%%%%%%%.....
%%%%%%%%%%.@@..
..@.......#....
..@.##.##.#....
....##.##......
s..........p...
....##.##......
..@.##.##......
..@.......#....
%%%%%%%%%%.@@..
%%%%%%%%%%.....
..#.#.#.#.#.#.#
s.#.#.#.#.#.#.#`,
	`s......~~......
.@@.##.~~.##.@.
.@..#.....#..@.
....#.###.#....
.##....#....#..
.#..~~.#.~~.#..
....~~...~~....
s@..,,,....p...
.@..,,,........
....~~...~~....
.#..~~.#.~~.#..
.##....#....#..
....#.###.#....
.@..#.....#..@.
s@@.##.~~.##.@.`,
	`s..##..s...##..
...##..@@..##..
@@.....@@.....@
...%%%....%%%..
##.%%%.##.%%%..
##.....##......
....@@.........
s...@@..,,.p...
....@@..,,.....
....@@.........
##.....##......
##.%%%.##.%%%..
...%%%....%%%..
@@.....@@.....@
s..##..s...##..`,
}

var tkDuelMaps = []string{
	`...............
.##..%%%..##..~
.#...%%%...#..~
....#....#.....
.##.#.@@.#.###.
....#....#.....
...........%%..
.p.@..##...%%.@
...........%%..
....#....#.....
.##.#.@@.#.###.
....#....#.....
.#...%%%...#..~
.##..%%%..##..~
...............`,
	`....#....,,,...
.@@.#.##.,,,.##
....#.##.....##
.##......@@....
....%%%..@@.%%%
.##.%%%.....%%%
.......##......
.p.....##..~~..
.......##..~~..
.##............
....%%%..@@.%%%
.##.%%%..@@.%%%
....#.##.......
.@@.#.##.,,,.##
....#....,,,.##`,
	`.....@.....@...
.%%%...###...%%
.%%%...#.....%%
.....@.#.@.....
.##......@..##.
.#...##.....#..
...............
.p..~~~..%%...@
....~~~..%%...@
...............
.#...##.....#..
.##......@..##.
.....@.#.@.....
.%%%...#.....%%
.%%%.@.###.@.%%`,
}

func newTank(mode int, seed uint64) Game {
	g := &tankGame{duel: mode == 1, r: RNG{s: seed | 1}, win: -1}
	g.fx.r = RNG{s: seed ^ 77}
	g.lives, g.retry = [2]int{4, 4}, 3
	for p := range g.pl {
		g.pl[p] = tank{kind: p, mines: 2, level: 1}
	}
	if g.duel {
		g.stage = g.r.N(len(tkDuelMaps))
	}
	g.load()
	return g
}

func (g *tankGame) load() {
	src := tkMaps[g.stage%len(tkMaps)]
	if g.duel {
		src = tkDuelMaps[g.stage%len(tkDuelMaps)]
	}
	g.spawns = nil
	for y, row := range strings.Split(src, "\n") {
		for x := 0; x < tkW; x++ {
			ch, left := byte(0), x < tkW/2
			if left {
				ch = row[x]
			} else {
				ch = row[tkW-1-x]
			}
			switch ch {
			case 's':
				g.spawns = append(g.spawns, [2]int{x, y})
				ch = '.'
			case 'p':
				if left {
					g.starts[0] = [2]int{x, y}
				} else {
					g.starts[1] = [2]int{x, y}
				}
				ch = '.'
			}
			g.g[y][x], g.hp[y][x] = ch, tkClayHP
		}
	}
	g.sh, g.mi, g.it, g.en = nil, nil, nil, nil
	g.freeze, g.next, g.state, g.st = 0, 0, 0, 0
	g.queue = nil
	if !g.duel {
		g.base = tkBase
		g.ring()
		n := 7 + g.stage*2
		for i := 0; i < n; i++ {
			k := 2
			v := g.r.N(100)
			switch s := g.stage; {
			case s >= 3 && v < 8+s*4:
				k = 4
			case s >= 2 && v < 26+s*4:
				k = 5
			case s >= 1 && v < 60:
				k = 3
			}
			g.queue = append(g.queue, k)
		}
		g.reflow()
	}
	for p := range g.pl {
		if !g.pl[p].out {
			g.place(p)
		}
	}
}

// ring สร้างกำแพงลังรอบทุเรียน
func (g *tankGame) ring() {
	for y := 6; y <= 9; y++ {
		for x := 13; x <= 16; x++ {
			if x >= 14 && x <= 15 && y >= 7 && y <= 8 {
				g.g[y][x] = 'D'
				continue
			}
			g.g[y][x], g.hp[y][x] = '#', tkClayHP
		}
	}
}

func (g *tankGame) place(p int) {
	t := &g.pl[p]
	s := g.starts[p]
	t.x, t.y = (float64(s[0])+0.5)*tkS, (float64(s[1])+0.5)*tkS
	t.d, t.dead, t.hp, t.shield, t.born = 1-2*p, 0, 1, 150, 20
	if p == 1 {
		t.d = 3
	}
}

func (g *tankGame) at(x, y int) byte {
	if x < 0 || y < 0 || x >= tkW || y >= tkH {
		return '@'
	}
	return g.g[y][x]
}

func (g *tankGame) solid(x, y int) bool {
	switch g.at(x, y) {
	case '#', '@', '~', 'D':
		return true
	}
	return false
}

// reflow คำนวณทางเข้าหาทุเรียนจากทุกช่อง เจาะลังผลไม้ได้แต่คิดแพงกว่า
func (g *tankGame) reflow() {
	const inf = 1 << 20
	for y := range g.flow {
		for x := range g.flow[y] {
			g.flow[y][x] = inf
		}
	}
	type n struct{ x, y int }
	var q []n
	for _, b := range []n{{14, 7}, {15, 7}, {14, 8}, {15, 8}} {
		g.flow[b.y][b.x] = 0
		q = append(q, b)
	}
	for len(q) > 0 {
		c := q[0]
		q = q[1:]
		for _, d := range dirs {
			x, y := c.x+int(d[0]), c.y+int(d[1])
			ch := g.at(x, y)
			if ch == '@' || ch == '~' || ch == 'D' {
				continue
			}
			w := 1
			if ch == '#' {
				w = 5
			}
			if v := g.flow[c.y][c.x] + w; v < g.flow[y][x] {
				g.flow[y][x] = v
				q = append(q, n{x, y})
			}
		}
	}
}

func (g *tankGame) blocked(t *tank, nx, ny float64) bool {
	hit := func(o *tank) bool {
		if o == t || o.dead > 0 || o.out {
			return false
		}
		return abs(o.x-nx) < 14 && abs(o.y-ny) < 14 && abs(o.x-nx)+abs(o.y-ny) < abs(o.x-t.x)+abs(o.y-t.y)
	}
	for i := range g.pl {
		if hit(&g.pl[i]) {
			return true
		}
	}
	for i := range g.en {
		if hit(&g.en[i]) {
			return true
		}
	}
	return false
}

func (g *tankGame) drive(t *tank, sp float64) bool {
	if g.at(int(t.x/tkS), int(t.y/tkS)) == ',' {
		sp *= 0.55
	}
	if g.blocked(t, t.x+dirs[t.d][0]*sp, t.y+dirs[t.d][1]*sp) {
		return false
	}
	ox, oy := t.x, t.y
	ok := gridMove(&t.x, &t.y, t.d, sp, 7, tkS, g.solid)
	if ok {
		t.anim++
	}
	return ok && (t.x != ox || t.y != oy)
}

func (g *tankGame) fire(t *tank, own int) {
	d := dirs[t.d]
	sp := 2.0
	pow := 1
	if own >= 0 {
		sp = 3.2 + 0.4*float64(t.level-1)
		if t.level >= 3 {
			pow = 2
		}
		play("shoot")
	}
	x, y := t.x+d[0]*8, t.y+d[1]*8
	g.sh = append(g.sh, shell{x, y, d[0] * sp, d[1] * sp, own, pow})
	if t.kind == 5 { // ตัวพ่นกรด ยิงสามทาง
		for _, s := range []float64{-0.35, 0.35} {
			vx, vy := d[0]*sp, d[1]*sp
			if d[0] != 0 {
				vy = s * sp
			} else {
				vx = s * sp
			}
			g.sh = append(g.sh, shell{x, y, vx, vy, own, 1})
		}
	}
	g.fx.Burst(x, y, 3, 0.8, "yw")
}

func (g *tankGame) Step(in [2]Pad) {
	g.t++
	g.st++
	g.fx.Step()
	if g.shake > 0 {
		g.shake--
	}
	if g.blinkB > 0 {
		g.blinkB--
	}
	switch g.state {
	case 0:
		if g.st == 1 {
			play("go")
		}
		if g.st > 80 {
			g.state, g.st = 1, 0
		}
		return
	case 2:
		if g.st > 130 {
			g.stage++
			if g.stage >= len(tkMaps) {
				g.finish(2)
				return
			}
			for p := range g.pl { // เริ่มด่านใหม่ คนที่ออกไปแล้วได้กลับมาหนึ่งชีวิต
				if g.pl[p].out {
					g.pl[p] = tank{kind: p, mines: 2, level: 1}
					g.lives[p] = 1
				}
			}
			if g.stage%2 == 0 { // ทุกสองด่านแถมคนละหนึ่งชีวิต
				g.lives[0]++
				g.lives[1]++
			}
			g.load()
		}
		return
	case 3:
		if g.st > 110 {
			if !g.duel && g.retry > 0 { // ลองด่านเดิมใหม่
				g.retry--
				g.lives = [2]int{max(g.lives[0], 3), max(g.lives[1], 3)}
				for p := range g.pl {
					g.pl[p] = tank{kind: p, mines: max(2, g.pl[p].mines), level: g.pl[p].level}
				}
				g.load()
				return
			}
			g.finish(g.win)
		}
		return
	}
	for p := range g.pl {
		g.stepPlayer(p, in[p])
	}
	if !g.duel {
		g.stepEnemies()
	}
	g.stepShells()
	g.stepMines()
	g.stepItems()
	if g.duel {
		for p := range g.kills {
			if g.kills[p] >= tkDuelGoal && g.state == 1 {
				g.win, g.state, g.st = p, 3, 0
			}
		}
		if g.t%720 == 0 && len(g.it) < 3 {
			g.dropAt(g.r.N(tkW), g.r.N(tkH))
		}
		return
	}
	if g.base <= 0 || (g.pl[0].out && g.pl[1].out) {
		g.win, g.state, g.st = -1, 3, 0
	} else if len(g.queue) == 0 && len(g.en) == 0 {
		g.state, g.st = 2, 0
		play("clear")
	}
}

func (g *tankGame) finish(w int) {
	r := &Result{Win: w}
	if g.duel {
		r.Lines = [][3]string{{T("ยิงโดน", "Hits"), fmt.Sprint(g.kills[0]), fmt.Sprint(g.kills[1])}}
	} else {
		r.Lines = [][3]string{
			{T("ปราบแมลง", "Bugs beaten"), fmt.Sprint(g.kills[0]), fmt.Sprint(g.kills[1])},
			{T("คะแนน", "Score"), fmt.Sprint(g.score[0]), fmt.Sprint(g.score[1])},
		}
		r.BestID, r.Score = "tank", g.score[0]+g.score[1]
	}
	g.done = r
}

func (g *tankGame) Done() *Result { return g.done }

func (g *tankGame) stepPlayer(p int, in Pad) {
	t := &g.pl[p]
	if t.out {
		if in.Hit[kA] && g.lives[1-p] > 1 { // ยืมชีวิตจากเพื่อน
			g.lives[1-p]--
			g.lives[p] = 1
			t.out = false
			g.place(p)
			play("revive")
		}
		return
	}
	if t.dead > 0 {
		t.dead--
		if t.dead == 0 {
			g.place(p)
		}
		return
	}
	if t.shield > 0 {
		t.shield--
	}
	if t.cool > 0 {
		t.cool--
	}
	if t.born > 0 {
		t.born--
	}
	if d := padDir(in, t.d); d >= 0 {
		if d != t.d && (d+t.d)%2 == 1 {
			// เลี้ยวแล้วเข้ากลางครึ่งช่องที่ใกล้สุด
			if d%2 == 1 {
				if n := math.Round(t.y/8) * 8; abs(n-t.y) < 4 && boxFree(t.x, n, 7, tkS, g.solid) {
					t.y = n
				}
			} else if n := math.Round(t.x/8) * 8; abs(n-t.x) < 4 && boxFree(n, t.y, 7, tkS, g.solid) {
				t.x = n
			}
		}
		t.d = d
		g.drive(t, 1.15)
	}
	n := 0
	for _, s := range g.sh {
		if s.own == p {
			n++
		}
	}
	if in.Held[kA] && t.cool == 0 && n < t.level+1 {
		g.fire(t, p)
		t.cool = 20 - 3*t.level
	}
	if in.Hit[kB] && t.mines > 0 {
		t.mines--
		g.mi = append(g.mi, mine{t.x, t.y, p, 0})
		play("place")
	}
}

func (g *tankGame) stepEnemies() {
	if g.freeze > 0 {
		g.freeze--
	}
	g.next--
	limit := min(3+g.stage/2, 6)
	if g.next <= 0 && len(g.queue) > 0 && len(g.en) < limit {
		s := g.spawns[g.r.N(len(g.spawns))]
		x, y := (float64(s[0])+0.5)*tkS, (float64(s[1])+0.5)*tkS
		free := true
		for _, l := range [][]tank{g.pl[:], g.en} {
			for _, o := range l {
				if o.dead == 0 && !o.out && abs(o.x-x) < 18 && abs(o.y-y) < 18 {
					free = false
				}
			}
		}
		if free {
			k := g.queue[0]
			g.queue = g.queue[1:]
			e := tank{x: x, y: y, kind: k, hp: []int{1, 1, 4, 2}[k-2], born: 45, cool: 60, d: g.r.N(4)}
			e.drop = len(g.queue)%4 == 2
			g.en = append(g.en, e)
			g.next = 130 - g.stage*7
		}
	}
	if g.t%45 == 0 {
		g.reflow()
	}
	for i := range g.en {
		e := &g.en[i]
		if e.flash > 0 {
			e.flash--
		}
		if e.born > 0 {
			e.born--
			continue
		}
		if g.freeze > 0 {
			continue
		}
		g.think(e)
	}
}

func (g *tankGame) think(e *tank) {
	sp := []float64{0.55, 1.05, 0.45, 0.6}[e.kind-2]
	tx, ty := int(e.x/tkS), int(e.y/tkS)
	cx, cy := (float64(tx)+0.5)*tkS, (float64(ty)+0.5)*tkS
	e.think--
	if abs(e.x-cx) <= sp && abs(e.y-cy) <= sp && e.think <= 0 {
		e.x, e.y = cx, cy
		e.think = int(14 / sp)
		best, bv := e.d, 1<<20
		if g.r.N(100) < 44+g.stage*2 {
			for d, v := range dirs {
				x, y := tx+int(v[0]), ty+int(v[1])
				if x < 0 || y < 0 || x >= tkW || y >= tkH {
					continue
				}
				if f := g.flow[y][x]; f < bv {
					best, bv = d, f
				}
			}
		} else {
			best = g.r.N(4)
			for k := 0; k < 4; k++ {
				if ch := g.at(tx+int(dirs[best][0]), ty+int(dirs[best][1])); ch != '@' && ch != '~' {
					break
				}
				best = (best + 1) % 4
			}
		}
		e.d = best
	}
	if !g.drive(e, sp) && g.r.N(40) == 0 {
		e.think = 0
		e.d = g.r.N(4)
		e.x, e.y = approach(e.x, cx, 4), approach(e.y, cy, 4)
	}
	if e.cool--; e.cool > 0 {
		return
	}
	want := g.r.N(110) == 0
	// มีเป้าหมายตรงหน้าในแนวเดียวกันก็ยิง
	x, y := tx, ty
	for k := 0; k < 9 && !want; k++ {
		x += int(dirs[e.d][0])
		y += int(dirs[e.d][1])
		ch := g.at(x, y)
		if ch == '@' {
			break
		}
		if ch == 'D' || (ch == '#' && k < 2) {
			want = g.r.N(26) == 0
			break
		}
		for p := range g.pl {
			if q := &g.pl[p]; q.dead == 0 && !q.out && int(q.x/tkS) == x && int(q.y/tkS) == y {
				want = g.r.N(18) == 0
			}
		}
	}
	if want {
		g.fire(e, -1)
		e.cool = []int{95, 100, 105, 120}[e.kind-2] + max(0, 60-g.stage*12)
	}
}

func (g *tankGame) dig(x, y, pow int) {
	g.hp[y][x] -= pow
	if g.hp[y][x] <= 0 {
		g.g[y][x] = '.'
	}
	g.fx.Burst((float64(x)+0.5)*tkS, (float64(y)+0.5)*tkS, 6, 1.1, "orsnN")
	play("crack")
}

func (g *tankGame) stepShells() {
	for i := range g.sh {
		s := &g.sh[i]
		if s.pow == 0 {
			continue
		}
		for k := 0; k < 2 && s.pow > 0; k++ { // ครึ่งก้าวสองครั้ง กระสุนเร็วไม่ทะลุ
			s.x += s.vx / 2
			s.y += s.vy / 2
			g.hitShell(s)
		}
	}
	for i := range g.sh { // กระสุนต่างฝ่ายชนกันหายทั้งคู่
		for j := i + 1; j < len(g.sh); j++ {
			a, b := &g.sh[i], &g.sh[j]
			if a.pow > 0 && b.pow > 0 && a.own != b.own && (g.duel || a.own < 0 || b.own < 0) && abs(a.x-b.x) < 5 && abs(a.y-b.y) < 5 {
				a.pow, b.pow = 0, 0
				g.fx.Burst(a.x, a.y, 6, 1, "ywl")
				play("clink")
			}
		}
	}
	k := 0
	for _, s := range g.sh {
		if s.pow > 0 {
			g.sh[k] = s
			k++
		}
	}
	g.sh = g.sh[:k]
}

func (g *tankGame) hitShell(s *shell) {
	tx, ty := int(math.Floor(s.x/tkS)), int(math.Floor(s.y/tkS))
	switch g.at(tx, ty) {
	case '@':
		if s.own >= 0 {
			play("clink")
		}
		g.fx.Burst(s.x, s.y, 4, 0.9, "lgw")
		s.pow = 0
		return
	case '#':
		g.dig(tx, ty, s.pow)
		s.pow = 0
		return
	case 'D':
		if s.own < 0 && g.blinkB == 0 { // โดนแล้วมีช่วงกันซ้ำ ให้ทันกลับไปช่วย
			g.base--
			g.shake, g.blinkB = 14, 75
			play("hurt")
		}
		g.fx.Burst(s.x, s.y, 10, 1.4, "eEty")
		s.pow = 0
		return
	}
	for p := range g.pl {
		t := &g.pl[p]
		if t.dead > 0 || t.out || s.own == p || abs(t.x-s.x) > 8 || abs(t.y-s.y) > 8 {
			continue
		}
		if s.own >= 0 && !g.duel { // กระสุนเพื่อนทะลุผ่าน ไม่ทำร้ายกัน
			continue
		}
		s.pow = 0
		g.hurt(p, s.own)
		return
	}
	if s.own < 0 {
		return
	}
	for i := range g.en {
		e := &g.en[i]
		if e.born <= 0 && abs(e.x-s.x) <= 8 && abs(e.y-s.y) <= 8 {
			g.damage(i, s.pow, s.own)
			s.pow = 0
			return
		}
	}
}

func (g *tankGame) hurt(p, by int) {
	t := &g.pl[p]
	if t.shield > 0 {
		play("clink")
		return
	}
	g.fx.Burst(t.x, t.y, 24, 2, [2]string{"rRoyw", "pPmyw"}[p])
	g.shake = 12
	play("boom")
	t.level = max(1, t.level-1)
	t.mines = max(t.mines, 1)
	t.dead = 100
	if g.duel {
		if by >= 0 && by != p {
			g.kills[by]++
			g.fx.Pop(t.x, t.y-10, "+1", cP[by])
		}
		return
	}
	g.lives[p]--
	if g.lives[p] <= 0 {
		t.dead, t.out = 0, true
	}
}

// damage คืน true ถ้าศัตรูตาย
func (g *tankGame) damage(i, pow, by int) bool {
	e := &g.en[i]
	e.hp -= pow
	e.flash = 6
	if e.hp > 0 {
		play("clink")
		return false
	}
	pts := []int{10, 20, 40, 30}[e.kind-2]
	g.score[by] += pts
	g.kills[by]++
	g.fx.Burst(e.x, e.y, 18, 1.8, "oyrwN")
	g.fx.Pop(e.x, e.y-8, fmt.Sprint(pts), cWhite)
	play("boom")
	if e.drop {
		g.dropAt(int(e.x/tkS), int(e.y/tkS))
	}
	g.en = append(g.en[:i], g.en[i+1:]...)
	return true
}

func (g *tankGame) dropAt(x, y int) {
	for k := 0; k < 40 && g.solid(x, y); k++ {
		x, y = g.r.N(tkW), g.r.N(tkH)
	}
	if g.solid(x, y) {
		return
	}
	pool := []string{"i_star", "i_star", "i_shield", "i_mine", "i_heart", "i_freeze", "durianfix"}
	if g.duel {
		pool = []string{"i_star", "i_shield", "i_mine"}
	}
	g.it = append(g.it, item{(float64(x) + 0.5) * tkS, (float64(y) + 0.5) * tkS, pool[g.r.N(len(pool))], 900})
}

func (g *tankGame) stepMines() {
	for i := 0; i < len(g.mi); i++ {
		m := &g.mi[i]
		m.t++
		if m.t < 35 {
			continue
		}
		boom := false
		for j := range g.en {
			if g.en[j].born <= 0 && abs(g.en[j].x-m.x) < 11 && abs(g.en[j].y-m.y) < 11 {
				boom = true
			}
		}
		if g.duel {
			if o := &g.pl[1-m.own]; o.dead == 0 && abs(o.x-m.x) < 11 && abs(o.y-m.y) < 11 {
				boom = true
			}
		}
		if !boom {
			continue
		}
		x, y, own := m.x, m.y, m.own
		g.mi = append(g.mi[:i], g.mi[i+1:]...)
		i--
		play("bigboom")
		g.shake = 16
		g.fx.Burst(x, y, 40, 2.6, "yoretw")
		for j := len(g.en) - 1; j >= 0; j-- {
			if math.Hypot(g.en[j].x-x, g.en[j].y-y) < 34 {
				g.damage(j, 3, own)
			}
		}
		if g.duel {
			if o := &g.pl[1-own]; o.dead == 0 && math.Hypot(o.x-x, o.y-y) < 30 {
				g.hurt(1-own, own)
			}
		}
		for ty := int(y/tkS) - 1; ty <= int(y/tkS)+1; ty++ {
			for tx := int(x/tkS) - 1; tx <= int(x/tkS)+1; tx++ {
				if g.at(tx, ty) == '#' {
					g.dig(tx, ty, 2)
				}
			}
		}
	}
}

func (g *tankGame) stepItems() {
	for i := 0; i < len(g.it); i++ {
		it := &g.it[i]
		it.t--
		took := it.t <= 0
		for p := range g.pl {
			t := &g.pl[p]
			if took || t.dead > 0 || t.out || abs(t.x-it.x) > 13 || abs(t.y-it.y) > 13 {
				continue
			}
			took = true
			msg := ""
			switch it.icon {
			case "i_star":
				t.level = min(3, t.level+1)
				msg = T("ปืนแรงขึ้น", "Better gun")
			case "i_shield":
				t.shield = 600
				msg = T("เกราะ", "Shield")
			case "i_mine":
				t.mines += 3
				msg = T("กับระเบิด +3", "Mines +3")
			case "i_heart":
				g.lives[p]++
				msg = T("ชีวิต +1", "Life +1")
			case "i_freeze":
				g.freeze = 420
				msg = T("แมลงแข็งทื่อ", "Bugs frozen")
			case "durianfix":
				g.base = tkBase
				g.fixRing()
				msg = T("ซ่อมกำแพง", "Wall repaired")
			}
			g.score[p] += 5
			g.fx.Pop(it.x, it.y-10, msg, cP[p])
			play("power")
		}
		if took {
			g.it = append(g.it[:i], g.it[i+1:]...)
			i--
		}
	}
}

// fixRing สร้างกำแพงคืนเฉพาะช่องที่ไม่มีรถจอดทับ
func (g *tankGame) fixRing() {
	for y := 6; y <= 9; y++ {
		for x := 13; x <= 16; x++ {
			if g.g[y][x] == 'D' {
				continue
			}
			free := true
			cx, cy := (float64(x)+0.5)*tkS, (float64(y)+0.5)*tkS
			for _, l := range [][]tank{g.pl[:], g.en} {
				for _, o := range l {
					if o.dead == 0 && !o.out && abs(o.x-cx) < 15 && abs(o.y-cy) < 15 {
						free = false
					}
				}
			}
			if free {
				g.g[y][x], g.hp[y][x] = '#', tkClayHP
			}
		}
	}
}

// ---------- วาด ----------

var tkFloors = [][3]uint32{
	{0x5a7d4a, 0x527343, 0x668a54}, {0x4c7060, 0x446657, 0x5a806f}, {0x8a7350, 0x806a49, 0x978060}, {0x3f4a68, 0x39435f, 0x4c5879},
}

func (g *tankGame) Draw(c *Canvas) {
	fl := tkFloors[g.stage%len(tkFloors)]
	if g.shake > 0 {
		c.ShX, c.ShY = float64(g.t%3-1)*2, float64(g.t/2%3-1)
	}
	c.Rect(-4, 0, W+8, H+4, rgb(0x171226))
	c.Cam(0, -tkTop)
	c.Rect(0, 0, tkW*tkS, tkH*tkS, rgb(fl[0]))
	for y := 0; y < tkH; y++ {
		for x := 0; x < tkW; x++ {
			fx, fy := float64(x)*tkS, float64(y)*tkS
			if (x+y)%2 == 0 {
				c.Rect(fx, fy, tkS, tkS, rgb(fl[1]))
			}
			h := (x*7 + y*13) % 11
			if h < 4 {
				c.Rect(fx+float64(h*3+2), fy+float64(h*2+4), 2, 1, rgb(fl[2]))
				c.Rect(fx+float64(h*3+3), fy+float64(h*2+3), 1, 1, rgb(fl[2]))
			}
			mx, my := fx+8, fy+8
			switch g.g[y][x] {
			case '#':
				if g.hp[y][x] < tkClayHP {
					c.Spr("clay2", mx, my, SprOp{})
				} else {
					c.Spr("clay", mx, my, SprOp{})
				}
			case '@':
				c.Spr("rock", mx, my, SprOp{})
			case '~':
				c.Rect(fx, fy, tkS, tkS, pal['b'])
				if g.at(x, y-1) != '~' {
					c.Rect(fx, fy, tkS, 2, pal['B'])
				}
				o := float64((g.t/12 + x*5 + y*3) % 16)
				c.Rect(fx+math.Min(o, 11), fy+5, 5, 1, pal['c'])
				c.Rect(fx+math.Min(float64(int(o+8)%16), 12), fy+11, 4, 1, pal['c'])
			case ',':
				c.Rect(fx, fy, tkS, tkS, rgb(0x5b4433))
				c.Rect(fx+3, fy+4, 5, 2, rgb(0x6f5540))
				c.Rect(fx+9, fy+10, 4, 2, rgb(0x4a3728))
			}
		}
	}
	for _, m := range g.mi {
		c.Spr("i_mine", m.x, m.y, SprOp{Flash: m.t < 35 && m.t/5%2 == 0})
		c.Rect(m.x-1, m.y-1, 2, 2, cP[m.own])
	}
	if !g.duel {
		c.Disc(15*tkS, 8*tkS+13, 15, alpha(cInk, 0.35))
		if g.base > 0 {
			c.Spr("durian", 15*tkS, 8*tkS-2, SprOp{Flash: g.blinkB > 0 && g.blinkB/5%2 == 1})
		} else {
			c.Disc(15*tkS, 8*tkS, 13, pal['N'])
			c.Disc(15*tkS, 8*tkS, 9, pal['y'])
		}
	}
	for i := range g.en {
		e := &g.en[i]
		if e.born > 0 {
			r := 3 + float64(e.born%15)
			c.Disc(e.x, e.y, r, alpha(cWhite, 0.4))
			c.Disc(e.x, e.y, r/2, cInk)
			continue
		}
		c.Rect(e.x-6, e.y+5, 12, 3, alpha(cInk, 0.3))
		nm := []string{"ant", "cricket", "rhino", "spitter"}[e.kind-2]
		wob := 0.0
		if e.anim/6%2 == 0 && g.freeze == 0 {
			wob = 1
		}
		c.Spr(nm, e.x+dirs[(e.d+1)%4][0]*wob, e.y+dirs[(e.d+1)%4][1]*wob, SprOp{Rot: e.d, Flash: e.flash > 0 || (g.freeze > 0 && g.freeze < 90 && g.t/6%2 == 0)})
		if g.freeze > 0 {
			c.Frame(e.x-8, e.y-8, 16, 16, alpha(pal['c'], 0.8))
		}
		if e.drop && g.t/10%2 == 0 {
			c.Frame(e.x-9, e.y-9, 18, 18, cGold)
		}
	}
	for p := range g.pl {
		t := &g.pl[p]
		if t.dead > 0 || t.out {
			continue
		}
		c.Rect(t.x-7, t.y+6, 14, 3, alpha(cInk, 0.3))
		nm := "tank"
		if t.anim/4%2 == 1 {
			nm = "tankb"
		}
		c.Spr(fmt.Sprintf("%s@%d", nm, p), t.x, t.y, SprOp{Rot: t.d})
		for k := 0; k < t.level-1; k++ { // ดาวบนป้อมบอกระดับปืน
			c.Rect(t.x-2+float64(k)*3, t.y+dirs[t.d][1]*-3, 2, 2, cGold)
		}
		if t.shield > 0 && (t.shield > 90 || t.shield/6%2 == 0) {
			for k := 0; k < 12; k++ {
				a := float64(k)*math.Pi/6 + float64(g.t)/10
				c.Rect(t.x+math.Cos(a)*12, t.y+math.Sin(a)*12, 2, 2, pal['c'])
			}
		}
	}
	for _, s := range g.sh {
		cl := color.RGBA(cWhite)
		in := pal['o']
		if s.own >= 0 {
			cl = cP[s.own]
			in = cWhite
		}
		c.Disc(s.x, s.y, 3, cInk)
		c.Disc(s.x, s.y, 2, cl)
		c.Rect(s.x-0.5, s.y-0.5, 1, 1, in)
	}
	for y := 0; y < tkH; y++ {
		for x := 0; x < tkW; x++ {
			if g.g[y][x] == '%' {
				c.Spr("bush", float64(x)*tkS+8, float64(y)*tkS+8, SprOp{Alpha: 0.92})
			}
		}
	}
	for _, it := range g.it {
		if it.t < 150 && it.t/8%2 == 0 {
			continue
		}
		if it.icon == "durianfix" {
			c.ItemIcon("clay", it.x, it.y, g.t)
		} else {
			c.ItemIcon(it.icon, it.x, it.y, g.t)
		}
	}
	g.fx.Draw(c)
	c.Cam(0, 0)
	for p := range g.pl {
		s := fmt.Sprintf(T("ชีวิต %d   กับระเบิด %d   คะแนน %d", "Lives %d   Mines %d   Score %d"), g.lives[p], g.pl[p].mines, g.score[p])
		if g.duel {
			s = fmt.Sprintf(T("ยิงโดน %d/%d   กับระเบิด %d", "Hits %d/%d   Mines %d"), g.kills[p], tkDuelGoal, g.pl[p].mines)
		} else if g.pl[p].out {
			s = T("หมดชีวิต", "Out of lives")
			if g.lives[1-p] > 1 {
				s = T("กด A ยืมชีวิตเพื่อน", "Press A to borrow a life")
			}
		}
		hudHero(c, p, s)
	}
	if !g.duel {
		c.Text(fmt.Sprintf(T("ด่าน %d  แมลง %d", "Stage %d  Bugs %d"), g.stage+1, len(g.queue)+len(g.en)), 240, 11, 9, cGold, alCenter)
		for k := 0; k < tkBase; k++ {
			im := pal['G']
			if k < g.base {
				im = pal['e']
			}
			c.Disc(222+float64(k)*9, 18, 3, im)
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
	c.Rect(x, y, 84, 56, rgb(tkFloors[0][0]))
	for i := 0.0; i < 5; i++ {
		c.Rect(x+i*17, y+float64(int(i)%2)*28, 17, 28, rgb(tkFloors[0][1]))
	}
	for _, p := range [][2]float64{{8, 48}, {24, 48}, {60, 8}, {76, 8}, {76, 24}} {
		c.Spr("clay", x+p[0], y+p[1], SprOp{})
	}
	c.Spr("tank@0", x+20, y+26, SprOp{Rot: 1})
	c.Spr("tank@1", x+42, y+46, SprOp{})
	c.Spr("rhino", x+42, y+10, SprOp{Rot: 2})
	k := float64(t / 2 % 24)
	c.Disc(x+31+k, y+26, 2, cWhite)
	c.Spr("cricket", x+66, y+26, SprOp{Rot: 3})
}
