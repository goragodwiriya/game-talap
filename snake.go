package main

import (
	"fmt"
	"strings"
)

// ---------- นาคน้อยกินผลไม้ ----------
// ตัวยาวขึ้นทุกครั้งที่กิน พ่นไฟเผาลังกับแมลงได้ แลกกับหางหนึ่งข้อ

const (
	snW, snH = 30, 15
	snS      = 16.0
	snTop    = 30.0
	snGoal   = 3 // แต้มที่ต้องได้ในโหมดดวล
)

// แผนที่เขียนแค่มุมซ้ายบน แล้วสะท้อนไปอีกสามมุม  # หิน  x ลังเผาได้
var snMaps = []string{`
...............
...............
...............
...............
...............
...............
...............
...............`, `
...............
...............
....##.........
....#..........
...............
...........xx..
...............
.......##......`, `
...............
...............
...xxxx........
...............
.........#.....
.........#.....
.........#.....
....#..........`, `
...............
...............
.......#.......
...#...#...x...
...#...#...x...
...#.......x...
...#...........
.......xx......`, `
...............
..##.......##..
..#............
...............
......xxxx.....
...............
...#...........
...#.....##....`, `
.......#.......
.......#.......
....x..........
....x....###...
....x..........
...............
.##....#.......
.......#....xx.`, `
...............
..##.##.##.....
..#.........#..
............#..
..#...xx....#..
..#............
..#...xx.......
...............`, `
....#.....#....
....#.....#....
...............
.###...xx...##.
...............
....x.....#....
....x.....#....
...............`}

type naga struct {
	b     [][2]int // หัวอยู่ช่องแรก
	tail  [2]int   // ช่องที่หางเพิ่งออกมา ใช้ตอนวาดให้ลื่น
	d     int
	q     []int // ทิศที่กดรอไว้
	t     int
	per   int
	stall bool // ชนอยู่ ให้เวลาหักหลบอีกหนึ่งจังหวะ
	grow  int
	dead  int
	inv   int
	out   bool
	gas   float64 // แรงเร่ง
	cd    int
	eaten int
	score int
	puff  int // อ้าปากพ่นไฟ
}

type snFruit struct {
	x, y, kind, t int
}

type snFire struct {
	x, y, d, t, own int
	dead            bool
}

type snBug struct {
	x, y, d, t int
	px, py     int
	dead       bool
}

type snakeGame struct {
	duel   bool
	alone  bool
	stage  int
	lives  int
	goal   int
	got    int
	g      [snH][snW]byte
	pl     [2]naga
	fr     []snFruit
	fire   []snFire
	bug    []snBug
	wins   [2]int
	last   int
	state  int // 0 เตรียม 1 เล่น 2 ผ่าน 3 แพ้
	st, t  int
	r      RNG
	fx     Parts
	shake  int
	done   *Result
	helper bool
}

func newSnake(mode int, seed uint64) Game {
	g := &snakeGame{duel: mode == 1, lives: 5, r: RNG{s: seed | 1}}
	g.fx.r = RNG{s: seed ^ 5}
	g.stage = startLevel(len(snMaps))
	g.load()
	return g
}

func (g *snakeGame) Alone() {
	g.alone = true
	g.load()
}

func (g *snakeGame) WithCPU(int) { g.helper = true }

func snMap(n int) (m [snH][snW]byte) {
	rows := strings.Split(strings.TrimSpace(snMaps[n]), "\n")
	for y := range m {
		for x := range m[y] {
			m[y][x] = rows[min(y, snH-1-y)][min(x, snW-1-x)]
		}
	}
	return
}

func (g *snakeGame) load() {
	n := g.stage
	if g.duel {
		n = []int{0, 1, 2, 4, 3}[g.stage%5]
	}
	g.g = snMap(n)
	g.fr, g.fire, g.bug = nil, nil, nil
	g.state, g.st, g.t, g.got = 0, 0, 0, 0
	g.goal = 14 + g.stage*2
	if g.alone {
		g.goal = 8 + g.stage*2
	}
	for p := range g.pl {
		q := &g.pl[p]
		*q = naga{score: q.score, eaten: q.eaten, out: g.alone && p == 1}
		if !q.out {
			g.place(p)
		}
	}
	if !g.duel {
		for i := 0; i < g.stage/2; i++ {
			if x, y, ok := g.free(6); ok {
				g.bug = append(g.bug, snBug{x: x, y: y, px: x, py: y, d: g.r.N(4)})
			}
		}
	}
	for i := 0; i < 3; i++ {
		g.addFruit()
	}
}

// place วางตัวนาคที่จุดเริ่ม หันเข้าหากลางสนาม
func (g *snakeGame) place(p int) {
	q := &g.pl[p]
	*q = naga{score: q.score, eaten: q.eaten, gas: 100, d: 1 + 2*p, inv: 100}
	for _, y := range []int{snH / 2, 5, 9, 3, 11, 1, 13} {
		q.b = q.b[:0]
		ok := true
		for i := 0; i < 4; i++ {
			x := 4 - i
			if p == 1 {
				x = snW - 5 + i
			}
			q.b = append(q.b, [2]int{x, y})
		}
		for i := -3; i < 4; i++ {
			x := 4 + i + 1
			if p == 1 {
				x = snW - 5 - i - 1
			}
			if x >= 0 && x < snW && g.solid(x, y) {
				ok = false
			}
			if o := &g.pl[1-p]; g.hits(o, x, y, 0) {
				ok = false
			}
		}
		if ok {
			break
		}
	}
	q.tail = q.b[3]
}

func (g *snakeGame) solid(x, y int) bool {
	return x < 0 || y < 0 || x >= snW || y >= snH || g.g[y][x] != '.'
}

// hits ตัวของ o ทับช่องนี้ไหม skip คือจำนวนข้อท้ายที่ไม่นับ
func (g *snakeGame) hits(o *naga, x, y, skip int) bool {
	if o.out || o.dead > 0 {
		return false
	}
	for i := 0; i < len(o.b)-skip; i++ {
		if o.b[i] == [2]int{x, y} {
			return true
		}
	}
	return false
}

// free หาช่องว่างที่ห่างหัวทุกตัวอย่างน้อย far ช่อง
func (g *snakeGame) free(far int) (int, int, bool) {
	for try := 0; try < 200; try++ {
		x, y := g.r.N(snW), g.r.N(snH)
		if g.solid(x, y) || g.hits(&g.pl[0], x, y, 0) || g.hits(&g.pl[1], x, y, 0) {
			continue
		}
		w := 0 // ไม่วางในซอกตัน
		for _, d := range dirs {
			if g.solid(x+int(d[0]), y+int(d[1])) {
				w++
			}
		}
		ok := w < 2
		for p := range g.pl {
			if q := &g.pl[p]; !q.out && len(q.b) > 0 && abs1(q.b[0][0]-x)+abs1(q.b[0][1]-y) < far {
				ok = false
			}
		}
		for _, f := range g.fr {
			ok = ok && (f.x != x || f.y != y)
		}
		if ok {
			return x, y, true
		}
	}
	return 0, 0, false
}

func (g *snakeGame) addFruit() {
	if x, y, ok := g.free(4); ok {
		k := g.r.N(3)
		if g.r.N(9) == 0 {
			k = 3 // ผลทอง โตเยอะและเติมแรง
		}
		g.fr = append(g.fr, snFruit{x: x, y: y, kind: k})
	}
}

func (g *snakeGame) Step(in [2]Pad) {
	g.st++
	g.fx.Step()
	for i := range g.fr {
		g.fr[i].t++
	}
	if g.shake > 0 {
		g.shake--
	}
	for p := range g.pl { // กดทิศรอไว้ได้ตั้งแต่ยังไม่เริ่ม
		g.steer(p, in[p])
	}
	switch g.state {
	case 0:
		if g.st > 90 {
			g.state, g.st = 1, 0
			play("go")
		}
		return
	case 2:
		if g.st > 130 {
			if g.duel && max(g.wins[0], g.wins[1]) >= snGoal {
				w := 0
				if g.wins[1] > g.wins[0] {
					w = 1
				}
				g.finish(w)
				return
			}
			if !g.duel && g.stage+1 >= len(snMaps) {
				g.finish(2)
				return
			}
			g.stage++
			g.lives = min(6, g.lives+1)
			g.load()
		}
		return
	case 3:
		if g.st > 110 {
			g.finish(-1)
		}
		return
	}
	g.t++
	g.stepFire()
	g.stepBugs()
	var crash [2]bool
	for p := range g.pl {
		crash[p] = g.stepN(p, in[p])
	}
	// หัวชนหัว โดนทั้งคู่
	a, b := &g.pl[0], &g.pl[1]
	if g.live(0) && g.live(1) && a.b[0] == b.b[0] && a.inv == 0 && b.inv == 0 {
		crash = [2]bool{true, true}
	}
	for p := range crash {
		if crash[p] {
			g.crash(p)
		}
	}
	if g.duel {
		if crash[0] || crash[1] {
			g.state, g.st, g.last = 2, 0, -1
			if crash[0] != crash[1] {
				g.last = 0
				if crash[0] {
					g.last = 1
				}
				g.wins[g.last]++
				play("clear")
			}
		}
		return
	}
	if g.got >= g.goal {
		g.state, g.st = 2, 0
		play("clear")
		for p := range g.pl {
			g.pl[p].score += 50
		}
	} else if g.lives <= 0 && (a.out || a.dead > 0) && (b.out || b.dead > 0) {
		g.state, g.st = 3, 0
	}
}

func (g *snakeGame) live(p int) bool { return !g.pl[p].out && g.pl[p].dead == 0 }

func (g *snakeGame) steer(p int, in Pad) {
	q := &g.pl[p]
	last := q.d
	if n := len(q.q); n > 0 {
		last = q.q[n-1]
	}
	d := -1
	for i, k := range dirKey {
		if in.Hit[k] {
			d = i
		}
	}
	if d >= 0 && len(q.q) < 2 && d != last && (d+2)%4 != last {
		q.q = append(q.q, d)
	}
}

func (g *snakeGame) stepN(p int, in Pad) (crash bool) {
	q := &g.pl[p]
	if q.out {
		return
	}
	if q.dead > 0 {
		if q.dead--; q.dead == 0 {
			if g.lives <= 0 {
				q.out = true
				return
			}
			g.lives--
			g.place(p)
			play("revive")
		}
		return
	}
	if q.inv > 0 {
		q.inv--
	}
	if q.cd > 0 {
		q.cd--
	}
	if q.puff > 0 {
		q.puff--
	}
	q.per = max(6, 10-g.stage/2)
	if g.duel {
		q.per = max(5, 9-g.t/1200)
	}
	if in.Held[kA] && q.gas > 0 { // เร่ง
		q.gas = max(0, q.gas-0.7)
		q.per = max(3, q.per*55/100)
		if g.t%4 == 0 {
			h := q.b[len(q.b)-1]
			g.fx.Burst((float64(h[0])+0.5)*snS, (float64(h[1])+0.5)*snS, 1, 0.5, "yw")
		}
	} else if !in.Held[kA] {
		q.gas = min(100, q.gas+0.16)
	}
	if in.Hit[kB] && q.cd == 0 {
		if len(q.b) > 3 {
			q.cd, q.puff = 24, 14
			q.tail = q.b[len(q.b)-1]
			q.b = q.b[:len(q.b)-1]
			g.fire = append(g.fire, snFire{x: q.b[0][0], y: q.b[0][1], d: q.d, own: p})
			play("dash")
		} else {
			play("clink")
		}
	}
	q.t++
	if q.t < q.per {
		return
	}
	q.t = 0
	if len(q.q) > 0 {
		q.d = q.q[0]
		q.q = q.q[1:]
	}
	h := q.b[0]
	n := [2]int{h[0] + int(dirs[q.d][0]), h[1] + int(dirs[q.d][1])}
	skip := 1
	if q.grow > 0 {
		skip = 0
	}
	bad := g.solid(n[0], n[1])
	if !bad && q.inv == 0 {
		bad = g.hits(q, n[0], n[1], skip) || g.hits(&g.pl[1-p], n[0], n[1], 0)
	}
	for i := range g.bug {
		if b := &g.bug[i]; b.x == n[0] && b.y == n[1] {
			bad = true
		}
	}
	if bad {
		if !q.stall { // ให้โอกาสหักหลบหนึ่งจังหวะ
			q.stall = true
			return
		}
		return true
	}
	q.stall = false
	q.tail = q.b[len(q.b)-1]
	if q.grow > 0 {
		q.grow--
		q.b = append(q.b, [2]int{})
	}
	copy(q.b[1:], q.b)
	q.b[0] = n
	for i := range g.fr {
		f := &g.fr[i]
		if f.x == n[0] && f.y == n[1] {
			g.eat(p, *f)
			g.fr = append(g.fr[:i], g.fr[i+1:]...)
			if len(g.fr) < 3 {
				g.addFruit()
			}
			break
		}
	}
	return
}

func (g *snakeGame) eat(p int, f snFruit) {
	q := &g.pl[p]
	pt := 10
	q.grow += 2
	if f.kind == 3 {
		pt = 30
		q.grow++
		q.gas = 100
		play("power")
	} else if f.kind == 4 { // เศษหางที่ขาด
		pt = 5
		q.grow--
		play("glow")
	} else {
		play("glow")
	}
	q.eaten++
	q.score += pt
	q.gas = min(100, q.gas+12)
	if f.kind != 4 {
		g.got++
	}
	x, y := (float64(f.x)+0.5)*snS, (float64(f.y)+0.5)*snS
	g.fx.Burst(x, y, 8, 1.2, "yot")
	g.fx.Pop(x, y-8, fmt.Sprint("+", pt), cP[p])
}

func (g *snakeGame) crash(p int) {
	q := &g.pl[p]
	q.dead, q.stall = 80, false
	g.shake = 10
	play("boom")
	for i, b := range q.b {
		g.fx.Burst((float64(b[0])+0.5)*snS, (float64(b[1])+0.5)*snS, 4, 1.4, [2]string{"rRoy", "pPmw"}[p])
		if i%3 == 1 && !g.duel && len(g.fr) < 12 {
			g.fr = append(g.fr, snFruit{x: b[0], y: b[1], kind: 4})
		}
	}
}

func (g *snakeGame) stepFire() {
	k := 0
	for _, f := range g.fire {
		if f.t++; f.t%2 == 0 {
			f.x += int(dirs[f.d][0])
			f.y += int(dirs[f.d][1])
			g.burn(&f)
		}
		if !f.dead && f.t < 44 {
			g.fire[k] = f
			k++
		}
	}
	g.fire = g.fire[:k]
}

func (g *snakeGame) burn(f *snFire) {
	x, y := (float64(f.x)+0.5)*snS, (float64(f.y)+0.5)*snS
	if g.solid(f.x, f.y) {
		f.dead = true
		if f.x >= 0 && f.y >= 0 && f.x < snW && f.y < snH && g.g[f.y][f.x] == 'x' {
			g.g[f.y][f.x] = '.'
			g.pl[f.own].score += 5
			play("crack")
			g.fx.Burst(x, y, 14, 1.8, "nNoy")
			if g.r.N(3) == 0 {
				g.fr = append(g.fr, snFruit{x: f.x, y: f.y, kind: 4})
			}
			return
		}
		g.fx.Burst(x-dirs[f.d][0]*8, y-dirs[f.d][1]*8, 5, 1, "oyl")
		return
	}
	for i := range g.bug {
		if b := &g.bug[i]; b.x == f.x && b.y == f.y || b.px == f.x && b.py == f.y {
			b.dead, f.dead = true, true
			g.pl[f.own].score += 25
			play("stomp")
			g.fx.Burst(x, y, 16, 2, "royw")
			g.fx.Pop(x, y-8, "+25", cP[f.own])
			return
		}
	}
	o := &g.pl[1-f.own]
	if !g.duel || o.out || o.dead > 0 || o.inv > 0 {
		return
	}
	for i, b := range o.b { // ไฟตัดหางอีกฝ่าย
		if b != [2]int{f.x, f.y} {
			continue
		}
		f.dead = true
		i = max(i, 2)
		for j := i; j < len(o.b); j++ {
			g.fx.Burst((float64(o.b[j][0])+0.5)*snS, (float64(o.b[j][1])+0.5)*snS, 4, 1.2, "oyr")
			if j%2 == 0 && len(g.fr) < 14 {
				g.fr = append(g.fr, snFruit{x: o.b[j][0], y: o.b[j][1], kind: 4})
			}
		}
		if i < len(o.b) {
			o.tail = o.b[i]
			o.b = o.b[:i]
		}
		play("hurt")
		return
	}
}

func (g *snakeGame) stepBugs() {
	k := 0
	for _, b := range g.bug {
		if b.dead {
			continue
		}
		if b.t++; b.t >= 26 {
			b.t, b.px, b.py = 0, b.x, b.y
			for try := 0; try < 5; try++ {
				if try > 0 || g.r.N(5) == 0 {
					b.d = g.r.N(4)
				}
				x, y := b.x+int(dirs[b.d][0]), b.y+int(dirs[b.d][1])
				if !g.solid(x, y) && !g.hits(&g.pl[0], x, y, 0) && !g.hits(&g.pl[1], x, y, 0) {
					b.x, b.y = x, y
					break
				}
			}
		}
		g.bug[k] = b
		k++
	}
	g.bug = g.bug[:k]
	if !g.duel && g.t%900 == 899 && len(g.bug) < g.stage/2 {
		if x, y, ok := g.free(7); ok {
			g.bug = append(g.bug, snBug{x: x, y: y, px: x, py: y, d: g.r.N(4)})
		}
	}
}

func (g *snakeGame) finish(w int) {
	r := &Result{Win: w}
	if g.duel {
		r.Lines = [][3]string{{T("ชนะกี่ยก", "Rounds won"), fmt.Sprint(g.wins[0]), fmt.Sprint(g.wins[1])}}
	} else {
		r.BestID, r.Score = "snake", g.pl[0].score+g.pl[1].score
	}
	r.Lines = append(r.Lines, [3]string{T("กินไป", "Eaten"), fmt.Sprint(g.pl[0].eaten), fmt.Sprint(g.pl[1].eaten)},
		[3]string{T("คะแนน", "Score"), fmt.Sprint(g.pl[0].score), fmt.Sprint(g.pl[1].score)})
	g.done = r
}

func (g *snakeGame) Done() *Result { return g.done }

// ---------- เครื่องเล่นนาค ----------

func (g *snakeGame) Bot(b *cpu) Pad { return g.think(b, 1) }

func (g *snakeGame) think(b *cpu, p int) Pad {
	q := &g.pl[p]
	if g.state != 1 || !g.live(p) {
		return b.pad([kCount]bool{})
	}
	var h [kCount]bool
	if q.t != 0 { // คิดตอนเพิ่งเข้าช่องใหม่ ช่วงอื่นปล่อยปุ่มทิศ
		h[kA] = b.last[kA]
		return b.pad(h)
	}
	// เวลาที่แต่ละช่องจะว่าง
	const never = 1 << 20
	var busy [snH][snW]int
	for y := range busy {
		for x := range busy[y] {
			if g.g[y][x] != '.' {
				busy[y][x] = never
			}
		}
	}
	for i := range g.pl {
		o := &g.pl[i]
		if !g.live(i) {
			continue
		}
		for j, c := range o.b {
			busy[c[1]][c[0]] = max(busy[c[1]][c[0]], len(o.b)-j+o.grow)
		}
		if i != p { // ช่องรอบหัวอีกฝ่ายเสี่ยง
			for _, d := range dirs {
				x, y := o.b[0][0]+int(d[0]), o.b[0][1]+int(d[1])
				if x >= 0 && y >= 0 && x < snW && y < snH {
					busy[y][x] = max(busy[y][x], 2)
				}
			}
		}
	}
	for _, e := range g.bug {
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				if x, y := e.x+dx, e.y+dy; abs1(dx)+abs1(dy) < 2 && x >= 0 && y >= 0 && x < snW && y < snH {
					busy[y][x] = max(busy[y][x], 5)
				}
			}
		}
	}
	// จากช่องแรกของแต่ละทิศ ไปถึงผลไม้ไกลแค่ไหน และมีที่ว่างเท่าไร
	best, bd := -1e18, q.d
	for d := range dirs {
		if (d+2)%4 == q.d {
			continue
		}
		s := [2]int{q.b[0][0] + int(dirs[d][0]), q.b[0][1] + int(dirs[d][1])}
		if g.solid(s[0], s[1]) || busy[s[1]][s[0]] > 1 {
			continue
		}
		var seen [snH][snW]bool
		type nd struct{ x, y, n int }
		qu := []nd{{s[0], s[1], 1}}
		seen[s[1]][s[0]] = true
		area, food := 0, 60
		for len(qu) > 0 && area < 160 {
			c := qu[0]
			qu = qu[1:]
			area++
			for _, f := range g.fr {
				if f.x == c.x && f.y == c.y {
					food = min(food, c.n)
				}
			}
			for _, e := range dirs {
				x, y := c.x+int(e[0]), c.y+int(e[1])
				if !g.solid(x, y) && !seen[y][x] && busy[y][x] <= c.n+1 {
					seen[y][x] = true
					qu = append(qu, nd{x, y, c.n + 1})
				}
			}
		}
		v := -float64(food) * 3
		if need := len(q.b) + q.grow + 6; area < need {
			v -= float64(need-area) * 40
		}
		if d == q.d {
			v += 0.5
		}
		if b.skill == 0 {
			v += b.r.F() * 6
		}
		if v > best {
			best, bd = v, d
		}
	}
	if bd != q.d {
		h[dirKey[bd]] = true
	}
	// พ่นไฟใส่สิ่งที่ขวางตรงหน้า
	if len(q.b) > 5 && q.cd == 0 && bd == q.d && b.r.N(4) <= b.skill {
		x, y := q.b[0][0], q.b[0][1]
		for i := 0; i < 9; i++ {
			x, y = x+int(dirs[q.d][0]), y+int(dirs[q.d][1])
			if g.solid(x, y) {
				h[kB] = i < 4 && x >= 0 && y >= 0 && x < snW && y < snH && g.g[y][x] == 'x'
				break
			}
			for _, e := range g.bug {
				h[kB] = h[kB] || e.x == x && e.y == y
			}
			if g.duel && g.live(1-p) && g.hits(&g.pl[1-p], x, y, 1) {
				h[kB] = true
				break
			}
			if g.hits(q, x, y, 0) || g.live(1-p) && g.hits(&g.pl[1-p], x, y, 0) {
				break
			}
		}
	}
	h[kA] = g.duel && b.skill == 2 && q.gas > 40 && best > -30
	b.last = h
	return b.pad(h)
}
