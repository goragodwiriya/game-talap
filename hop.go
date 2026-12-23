package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

// ---------- เงาะกับมังคุดผจญภัย ----------
// ด่านประกอบจากท่อนกว้าง 20 ช่อง เรียงลำดับไว้ใน hopLevels
//
//	# พื้น  = แผ่นไม้ทะลุจากล่างได้  X ลังพังได้ด้วยการพุ่ง  ^ หนาม  D กลองเด้ง  c ไม้ผุ
//	M แพเลื่อนซ้ายขวา  V แพขึ้นลง  o หิ่งห้อย  * หัวใจ  s หอยทาก  h ตั๊กแตน  f ยุง
//	C โคมจุดเซฟ  G ระฆังปลายทาง

const (
	hpH    = 16
	hpS    = 16.0
	hpTop  = 14.0
	hpLift = 9 // ระยะแพเลื่อน (ช่อง)
	hpRise = 6
)

var hopChunks = map[string]string{
	"start": `
............ooo.....
...........=====....
....................
....................
....................
####################
####################`,
	"hills": `
..............ooo...
....................
.............#####..
.........o...#####..
.......####..#####..
..s....####s.#####..
####################
####################`,
	"gaps": `
.....o.......o......
....o.o.....o.o.....
....................
....................
....................
####...#####...#####
####...#####...#####`,
	"thorns": `
.......ooo..........
......=====.........
....................
..====.......====...
....................
.....^^^^^^^^^^^....
####################
####################`,
	"crates": `
....................
....##########......
....##########......
......XX.oo.XX......
...o..XX.oo.XX...h..
####################
####################`,
	"drum": `
..............oo....
....................
...........######...
...........######...
...........######...
........o..######...
...........######...
........D..######...
####################
####################`,
	"raft": `
....................
......o..o..o..o....
....................
....................
....................
####M...........####
####............####`,
	"lift": `
...........oooo.....
....................
..........#######...
..........#######...
..........#######...
.......o..#######...
..........#######...
......V...#######...
####################
####################`,
	"rotten": `
........f......f....
....................
.....o..o..o..o.....
....................
....................
###cccccccccccccc###
###..............###`,
	"camp": `
....................
....................
....................
.........C..........
####################
####################`,
	"secret": `
............*.......
....................
..........=====.....
....................
....................
.....s..........s...
####################
####################`,
	"twopath": `
.....o.o.f.o.o......
....=====.=====.....
....................
..==............==..
....................
......s..^^..s......
####################
####################`,
	"isles": `
.....o....o....o....
....................
....................
....................
....................
###..##...##...##..#
###..##...##...##..#`,
	"tower": `
..........ooo.......
....................
.........====...##..
................##..
....====........##..
................##..
.........====...##..
................##..
....====........##..
................##..
####################
####################`,
	"hoppers": `
......ooo...ooo.....
....................
.....=====.=====....
....................
....................
...h......h......h..
####################
####################`,
	"rafts2": `
.......f............
.....o.o.o..........
...............o.o..
....................
....................
###M............####
###.............####`,
	"stairs": `
.................o..
...............###..
............o..###..
..........###..###..
.......o..###..###..
.....###..###..###..
..s..###.^###.^###..
####################
####################`,
	"dashgap": `
........ooo.........
....................
....................
.....==......==.....
....................
####............####
####............####`,
	"pyramid": `
.........oo.........
........XXXX........
.......XXooXX.......
......XXXooXXX......
..s..XXX....XXX..s..
####################
####################`,
	"rotstair": `
................oo..
...............###..
...........ccc.###..
...............###..
......ccc......###..
...............###..
....^^^^^^^^^^^###..
##.#################
####################`,
	"swarm": `
....f.....f.....f...
....................
......o...o...o.....
.....XX...XX...XX...
..s..XX.s.XX.s.XX...
####################
####################`,
	"liftpit": `
............oooo....
....................
...........####.....
...........####.....
...........####.....
...........####.....
......V....####.....
####.......#########
####.......#########`,
	"goal": `
....................
....................
....................
....................
...........G........
####################
####################`,
}

type hopLevel struct {
	name [2]string
	th   int
	c    string
}

var hopLevels = []hopLevel{
	{[2]string{"สวนยามเช้า", "Morning Orchard"}, 0, "start hills gaps secret crates camp drum thorns hoppers goal"},
	{[2]string{"คลองบัว", "Lotus Canal"}, 1, "start isles raft hills rotten camp secret dashgap lift isles goal"},
	{[2]string{"ป่าหิ่งห้อย", "Firefly Woods"}, 2, "start twopath swarm tower camp pyramid rotten hoppers camp stairs drum thorns goal"},
	{[2]string{"ผาตะวันตก", "Sunset Cliffs"}, 3, "start stairs liftpit twopath camp rafts2 crates rotstair camp tower dashgap secret goal"},
	{[2]string{"เมืองบนเมฆ", "Town in the Clouds"}, 4, "start isles rotten liftpit camp swarm rafts2 rotstair camp dashgap tower raft hoppers goal"},
}

type hopP struct {
	x, y, vx, vy float64 // x กลางตัว y ใต้เท้า
	face         float64
	ground       bool
	coyote, buf  int
	dash, dcool  int
	inv          int
	hp           int
	out          bool
	dead         int // นับถอยหลังกลับมาเกิด
	safeX, safeY float64
	flies        int
	bugs         int
	done         bool
	walk         float64
	far          int
	squash       int
	raft         int // หมายเลขแพที่ยืนอยู่ -1 ไม่มี
	onMate       bool
}

type raft struct {
	x, y float64 // มุมซ้ายบนจุดเริ่ม
	vert bool
}

func (r raft) at(t int) (float64, float64) {
	ph := 0.5 - 0.5*math.Cos(float64(t)*2*math.Pi/360)
	if r.vert {
		return r.x, r.y - ph*hpRise*hpS
	}
	return r.x + ph*hpLift*hpS, r.y
}

type critter struct {
	x, y, vx, vy float64
	kind         byte
	t            int
	ox, oy       float64
	dead         bool
}

type hopGame struct {
	race   bool
	lv     int
	w      int
	g      [hpH][]byte
	crumb  map[[2]int]int
	rafts  []raft
	en     []critter
	pl     [2]hopP
	checkX float64
	lit    map[int]bool
	bellX  float64
	conts  int
	cam    float64
	state  int // 0 แนะนำด่าน 1 เล่น 2 ผ่านด่าน 3 แพ้
	st, t  int
	bell   int
	first  int
	since  int // หิ่งห้อยที่เก็บตั้งแต่เพื่อนหมดแรง
	r      RNG
	fx     Parts
	shake  int
	done   *Result
	alone  bool
	helper bool    // เพื่อนเป็นเครื่อง
	view   hopView // ใช้เฉพาะตอนวาด ไม่มีผลกับกติกา
}

// startLevel ข้ามไปด่านที่ต้องการ ใช้ตอนทดสอบด่าน
func startLevel(n int) int {
	if v, err := strconv.Atoi(os.Getenv("TALAPKHU_LEVEL")); err == nil && v >= 1 && v <= n {
		return v - 1
	}
	return 0
}

func newHop(mode int, seed uint64) Game {
	g := &hopGame{race: mode == 1, r: RNG{s: seed | 1}, conts: 3}
	g.fx.r = RNG{s: seed ^ 5}
	g.pl[0].hp, g.pl[1].hp = 3, 3
	g.lv = startLevel(len(hopLevels))
	g.load()
	return g
}

func (g *hopGame) WithCPU(int) { g.helper = true }

// Alone เล่นคนเดียว เริ่มใหม่ได้มากขึ้น
func (g *hopGame) Alone() {
	g.alone, g.conts = true, 6
	g.load()
}

func (g *hopGame) load() {
	names := strings.Fields(hopLevels[g.lv].c)
	g.w = len(names) * 20
	g.crumb, g.lit = map[[2]int]int{}, map[int]bool{}
	g.rafts, g.en = nil, nil
	for y := range g.g {
		g.g[y] = make([]byte, g.w)
		for x := range g.g[y] {
			g.g[y][x] = '.'
		}
	}
	for i, n := range names {
		rows := strings.Split(strings.Trim(hopChunks[n], "\n"), "\n")
		for j, row := range rows {
			y := hpH - len(rows) + j
			for x := 0; x < 20; x++ {
				ch, wx := row[x], i*20+x
				fx, fy := (float64(wx)+0.5)*hpS, float64(y+1)*hpS
				switch ch {
				case 'M', 'V':
					g.rafts = append(g.rafts, raft{float64(wx) * hpS, float64(y) * hpS, ch == 'V'})
					ch = '.'
				case 's', 'h', 'f':
					if ch == 'f' {
						fy -= 4
					}
					g.en = append(g.en, critter{x: fx, y: fy, ox: fx, oy: fy, kind: ch, vx: -0.4, t: wx * 13})
					ch = '.'
				case 'G':
					g.bellX = fx
				}
				g.g[y][wx] = ch
			}
		}
	}
	g.checkX = 3 * hpS
	g.state, g.st, g.bell, g.first, g.since = 0, 0, 0, -1, 0
	g.cam = 0
	for p := range g.pl {
		q := &g.pl[p]
		q.hp, q.out, q.done = 3, false, false
		g.spawn(p, g.checkX+float64(p)*20)
	}
	if g.alone {
		g.pl[1].out = true
	}
}

func (g *hopGame) spawn(p int, x float64) {
	q := &g.pl[p]
	y := 0.0
	for r := 0; r < hpH; r++ {
		if g.tile(int(x/hpS), r) == '#' {
			y = float64(r) * hpS
			break
		}
	}
	q.x, q.y, q.vx, q.vy = x, y, 0, 0
	q.face, q.dead, q.inv, q.dash, q.dcool, q.raft = 1, 0, 120, 0, 0, -1
	q.safeX, q.safeY = x, y
}

func (g *hopGame) tile(x, y int) byte {
	if x < 0 || x >= g.w {
		return '#'
	}
	if y < 0 || y >= hpH {
		return '.'
	}
	return g.g[y][x]
}

func hopSolid(b byte) bool { return b == '#' || b == 'X' }

const (
	hpHalf = 5.0
	hpTall = 13.0
	hpRun  = 1.75
	hpJump = 4.95
)

func (g *hopGame) boxHit(x, y float64) bool {
	for ty := int(math.Floor((y - hpTall) / hpS)); ty <= int(math.Floor((y-0.01)/hpS)); ty++ {
		for tx := int(math.Floor((x - hpHalf) / hpS)); tx <= int(math.Floor((x+hpHalf-0.01)/hpS)); tx++ {
			if hopSolid(g.tile(tx, ty)) {
				return true
			}
		}
	}
	return false
}

type hopEv struct {
	jump, dash, land, drum bool
	crumb                  [2]int
	hasCrumb               bool
}

// move ฟิสิกส์ของผู้เล่นหนึ่งเฟรม ไม่แตะสถานะเกม ตัวทดสอบจึงใช้ค้นหาทางผ่านด่านได้
func (g *hopGame) move(q *hopP, in Pad, mate *hopP, t int) (ev hopEv) {
	if q.dcool > 0 {
		q.dcool--
	}
	if q.squash > 0 {
		q.squash--
	}
	if in.Hit[kA] {
		q.buf = 7
	} else if q.buf > 0 {
		q.buf--
	}
	ax := in.X()
	if ax != 0 && q.dash == 0 {
		q.face = ax
	}
	if in.Hit[kB] && q.dcool == 0 && q.dash == 0 {
		q.dash, q.dcool = 12, 42
		ev.dash = true
	}
	if q.dash > 0 {
		q.dash--
		q.vx, q.vy = q.face*3.7, 0
		if q.dash == 0 {
			q.vx = q.face * hpRun
		}
	} else {
		acc := 0.16
		if !q.ground {
			acc = 0.12
		}
		if ax == 0 && q.ground {
			acc = 0.2
		}
		q.vx = approach(q.vx, ax*hpRun, acc)
		gr := 0.22
		if q.vy < 0 && !in.Held[kA] {
			gr = 0.5
		}
		q.vy = math.Min(q.vy+gr, 5.2)
	}
	// แพพาไป
	if q.raft >= 0 && q.raft < len(g.rafts) {
		x0, y0 := g.rafts[q.raft].at(t - 1)
		x1, y1 := g.rafts[q.raft].at(t)
		if !g.boxHit(q.x+x1-x0, q.y) {
			q.x += x1 - x0
		}
		if !g.boxHit(q.x, q.y+y1-y0) {
			q.y += y1 - y0
		}
	}
	if q.onMate && mate != nil && !g.boxHit(q.x+mate.vx, q.y) {
		q.x += mate.vx
	}
	if q.coyote > 0 {
		q.coyote--
	}
	if q.ground {
		q.coyote = 7
	}
	if q.buf > 0 && q.coyote > 0 && q.dash == 0 {
		q.vy, q.buf, q.coyote = -hpJump, 0, 0
		q.ground = false
		ev.jump = true
	}
	// แนวนอน
	for n, step := 0, q.vx/4; n < 4 && step != 0; n++ {
		if g.boxHit(q.x+step, q.y) {
			q.vx = 0
			break
		}
		q.x += step
	}
	q.x = clamp(q.x, hpHalf, float64(g.w)*hpS-hpHalf)
	// แนวตั้ง
	was := q.ground
	q.ground, q.raft, q.onMate = false, -1, false
	prev := q.y
	ny := q.y + q.vy
	if q.vy < 0 {
		if g.boxHit(q.x, ny) {
			ny = math.Ceil((ny-hpTall)/hpS)*hpS + hpTall
			if g.boxHit(q.x, ny) || ny > prev {
				ny = prev
			}
			q.vy = 0
		}
		q.y = ny
		return
	}
	top := math.Inf(1)
	row := int(math.Floor(ny / hpS))
	for r := int(math.Floor(prev/hpS)) - 1; r <= row; r++ {
		ry := float64(r) * hpS
		if ry < prev-0.6 || ry > ny+0.01 {
			continue
		}
		for tx := int(math.Floor((q.x - hpHalf) / hpS)); tx <= int(math.Floor((q.x+hpHalf-0.01)/hpS)); tx++ {
			switch b := g.tile(tx, r); {
			case hopSolid(b), b == '=':
				top = math.Min(top, ry)
			case b == 'c':
				if ry < top {
					top = ry
				}
				ev.crumb, ev.hasCrumb = [2]int{tx, r}, true
			case b == 'D':
				q.y, q.vy, q.coyote = ry, -7.3, 0
				q.dash = 0
				ev.drum = true
				return
			}
		}
	}
	for i, rf := range g.rafts {
		rx, ry := rf.at(t)
		if q.x+hpHalf > rx && q.x-hpHalf < rx+3*hpS && ry >= prev-3.2 && ry <= ny+1 && ry < top {
			top = ry
			q.raft = i
		}
	}
	if mate != nil && mate.dead == 0 && !mate.out && abs(mate.x-q.x) < 10 {
		hy := mate.y - 15
		if hy >= prev-3 && hy <= ny+1.5 && hy < top && prev < mate.y-8 {
			top, q.onMate, q.raft = hy, true, -1
		}
	}
	if !math.IsInf(top, 1) {
		q.y, q.vy, q.ground = top, 0, true
		if !was {
			ev.land = true
			q.squash = 8
		}
	} else {
		q.y = ny
	}
	return
}

func (g *hopGame) Step(in [2]Pad) {
	g.st++
	g.fx.Step()
	if g.shake > 0 {
		g.shake--
	}
	switch g.state {
	case 0:
		if g.st > 80 {
			g.state, g.st = 1, 0
			play("go")
		}
		return
	case 2:
		g.t++
		if g.st > 170 {
			g.lv++
			if g.lv >= len(hopLevels) {
				g.finish()
				return
			}
			g.load()
		}
		return
	case 3:
		if g.st > 100 {
			g.finish()
		}
		return
	}
	g.t++
	for p := range g.pl {
		g.stepP(p, in[p])
	}
	g.stepCritters()
	for k, v := range g.crumb {
		if v--; v == 0 {
			g.g[k[1]][k[0]] = '.'
			g.fx.Burst((float64(k[0])+0.5)*hpS, (float64(k[1])+0.5)*hpS, 6, 0.8, "nN")
			play("crack")
		} else if v < -200 { // ไม้ผุงอกคืน จะได้ไม่มีทางตัน
			delete(g.crumb, k)
			g.g[k[1]][k[0]] = 'c'
			continue
		}
		g.crumb[k] = v
	}
	g.camera()
	a, b := &g.pl[0], &g.pl[1]
	if a.out && (b.out || g.helper && !g.race) {
		g.conts--
		if g.conts < 0 {
			g.state, g.st = 3, 0
			return
		}
		g.since = 0
		for p := range g.pl {
			if g.alone && p == 1 {
				continue
			}
			g.pl[p].hp, g.pl[p].out = 3, false
			g.spawn(p, g.checkX+float64(p)*18)
		}
		play("revive")
	}
	if g.first >= 0 {
		g.bell--
		if (a.done || a.out) && (b.done || b.out) || g.bell <= 0 {
			g.state, g.st = 2, 0
			play("clear")
		}
	}
}

func (g *hopGame) stepP(p int, in Pad) {
	q, mate := &g.pl[p], &g.pl[1-p]
	if q.out || q.done {
		q.walk = 0
		return
	}
	if q.dead > 0 {
		q.dead--
		if q.dead == 0 {
			q.x, q.y, q.vx, q.vy, q.inv = q.safeX, q.safeY, 0, 0, 120
			q.raft = -1
			g.fx.Burst(q.x, q.y-8, 14, 1.5, "wyc")
		}
		return
	}
	if q.inv > 0 {
		q.inv--
	}
	if q.dash > 0 || in.Hit[kB] { // พุ่งชนลังให้แตกก่อนคิดการชน
		for _, dx := range []float64{4, 11} {
			for _, dy := range []float64{-11, -3} {
				g.smash(int((q.x+q.face*dx)/hpS), int((q.y+dy)/hpS))
			}
		}
		if g.t%2 == 0 {
			g.fx.Burst(q.x-q.face*6, q.y-6, 1, 0.4, [2]string{"ryw", "pmw"}[p])
		}
	}
	ev := g.move(q, in, mate, g.t)
	switch {
	case ev.jump:
		play("jump")
		g.fx.Burst(q.x, q.y, 3, 0.6, "wl")
	case ev.drum:
		play("drum")
		g.fx.Burst(q.x, q.y, 8, 1.2, "ywr")
	}
	if ev.dash {
		play("dash")
	}
	if ev.hasCrumb {
		for dx := -1; dx <= 1; dx++ {
			k := [2]int{ev.crumb[0] + dx, ev.crumb[1]}
			if g.tile(k[0], k[1]) == 'c' && g.crumb[k] == 0 {
				g.crumb[k] = 34 + abs1(dx)*12
			}
		}
	}
	if q.ground {
		q.walk += abs(q.vx) * 0.12
		if q.vx == 0 {
			q.walk = 0
		}
		tx, ty := int(q.x/hpS), int(q.y/hpS)
		if g.tile(tx, ty) == '#' && g.tile(tx-1, ty) == '#' && g.tile(tx+1, ty) == '#' &&
			g.tile(tx, ty-1) != '^' && g.tile(tx-1, ty-1) != '^' && g.tile(tx+1, ty-1) != '^' {
			q.safeX, q.safeY = q.x, q.y
		}
	}
	// ของในช่องที่ตัวทับอยู่
	for ty := int((q.y - 13) / hpS); ty <= int((q.y-1)/hpS); ty++ {
		for tx := int((q.x - 6) / hpS); tx <= int((q.x+6)/hpS); tx++ {
			if ty < 0 || ty >= hpH || tx < 0 || tx >= g.w {
				continue
			}
			cx, cy := (float64(tx)+0.5)*hpS, (float64(ty)+0.5)*hpS
			switch g.g[ty][tx] {
			case 'o':
				g.g[ty][tx] = '.'
				q.flies++
				play("glow")
				g.fx.Burst(cx, cy, 6, 0.9, "yt")
				if mate.out {
					if g.since++; g.since >= 20 {
						g.revive(1 - p)
					}
				}
			case '*':
				g.g[ty][tx] = '.'
				q.hp = min(5, q.hp+1)
				q.flies += 5
				play("life")
				g.fx.Pop(cx, cy-8, T("หัวใจ +1", "Heart +1"), cP[p])
			case '^':
				if q.y > float64(ty)*hpS+9 && abs(q.x-cx) < 11 {
					g.hurt(p, 0)
				}
			case 'C':
				if !g.lit[tx] {
					g.lit[tx] = true
					g.checkX = cx
					play("power")
					g.fx.Burst(cx, cy, 16, 1.4, "yow")
					g.fx.Pop(cx, cy-14, T("จุดเซฟ", "Checkpoint"), cGold)
					if mate.out {
						g.revive(1 - p)
					}
				}
			}
		}
	}
	if q.x > g.bellX-10 && abs(q.x-g.bellX) < 26 && q.y > 9*hpS {
		q.done, q.vx = true, 0
		play("bell")
		g.shake = 6
		if g.first < 0 {
			g.first = p
			g.bell = 60 * 12
			q.flies += 5
			g.fx.Pop(q.x, q.y-24, T("ถึงก่อน +5", "First! +5"), cP[p])
		}
	}
	if q.y > hpH*hpS+24 {
		q.y = hpH * hpS
		g.fall(p)
		return
	}
	if g.race && q.dash > 0 && mate.dead == 0 && mate.inv == 0 && !mate.done && abs(mate.x-q.x) < 13 && abs(mate.y-q.y) < 12 {
		n := min(3, mate.flies)
		mate.flies -= n
		q.flies += n
		mate.vx, mate.vy, mate.inv, mate.dash = q.face*3, -3, 60, 0
		play("hurt")
		g.fx.Burst(mate.x, mate.y-8, 10, 1.6, "ytw")
		if n > 0 {
			g.fx.Pop(mate.x, mate.y-20, fmt.Sprintf(T("แย่ง %d", "Stole %d"), n), cP[p])
		}
	}
	// ตกจอด้านหลังนานเกินไป พาไปหาเพื่อน
	if q.x < g.cam-14 || q.x > g.cam+W+14 {
		q.far++
		if q.far > 50 && mate.dead == 0 && !mate.out {
			q.far = 0
			q.x, q.y, q.vx, q.vy, q.inv = mate.safeX, mate.safeY, 0, 0, 90
			q.safeX, q.safeY = q.x, q.y
			g.fx.Burst(q.x, q.y-8, 16, 1.6, "wcy")
			play("revive")
		}
	} else {
		q.far = 0
	}
}

func abs1(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func (g *hopGame) smash(x, y int) {
	if g.tile(x, y) != 'X' || y < 0 || x < 0 || x >= g.w {
		return
	}
	g.g[y][x] = '.'
	g.fx.Burst((float64(x)+0.5)*hpS, (float64(y)+0.5)*hpS, 10, 1.8, "nNs")
	play("crack")
}

func (g *hopGame) revive(p int) {
	if g.alone {
		return
	}
	g.since = 0
	q, mate := &g.pl[p], &g.pl[1-p]
	g.spawn(p, mate.safeX)
	q.x, q.y = mate.safeX, mate.safeY
	q.safeX, q.safeY = q.x, q.y
	q.hp, q.out = 2, false
	play("revive")
	g.fx.Pop(q.x, q.y-20, T("กลับมาแล้ว!", "Back again!"), cP[p])
}

func (g *hopGame) lose(p int) {
	q := &g.pl[p]
	if g.helper && p == 1 && !g.race { // เพื่อนที่เป็นเครื่องไม่เสียหัวใจ คนเล่นจะได้ไม่ต้องคอยดูแล
		return
	}
	if g.race { // โหมดแข่งไม่มีหมดหัวใจ แค่ทำหิ่งห้อยหล่น
		q.flies = max(0, q.flies-3)
		return
	}
	q.hp--
	if q.hp <= 0 {
		q.out = true
		g.since = 0
		g.fx.Burst(q.x, q.y-8, 24, 2, [2]string{"rRwy", "pPwm"}[p])
		play("boom")
	}
}

func (g *hopGame) fall(p int) {
	play("hurt")
	g.pl[p].dead = 45
	g.lose(p)
}

func (g *hopGame) hurt(p int, dir float64) {
	q := &g.pl[p]
	if q.inv > 0 || q.dead > 0 || q.out {
		return
	}
	play("hurt")
	g.shake = 8
	q.inv = 100
	q.dash = 0
	q.vy = -3.2
	q.vx = dir * 2
	q.ground = false
	g.fx.Burst(q.x, q.y-8, 8, 1.4, "rw")
	g.lose(p)
}

func (g *hopGame) stepCritters() {
	for i := range g.en {
		e := &g.en[i]
		if e.dead || e.x < g.cam-60 || e.x > g.cam+W+60 {
			continue
		}
		e.t++
		switch e.kind {
		case 's':
			nx := e.x + e.vx + sgn(e.vx)*7
			ty := int((e.y - 4) / hpS)
			tx := int(nx / hpS)
			if hopSolid(g.tile(tx, ty)) || !hopSolid(g.tile(tx, ty+1)) || g.tile(tx, ty) == '^' {
				e.vx = -e.vx
			} else {
				e.x += e.vx
			}
		case 'h':
			if e.vy == 0 && hopSolid(g.tile(int(e.x/hpS), int((e.y+1)/hpS))) {
				e.vx = 0
				if e.t%80 == 0 {
					d := 1.0
					if q := g.nearest(e.x); q != nil && q.x < e.x {
						d = -1
					}
					e.vx, e.vy = d*1.0, -3.6
				}
			}
			if e.vx != 0 || e.vy != 0 {
				e.vy += 0.2
				if hopSolid(g.tile(int((e.x+e.vx*6)/hpS), int((e.y-5)/hpS))) {
					e.vx = 0
				}
				e.x += e.vx
				e.y += e.vy
				if r := math.Floor(e.y / hpS); e.vy > 0 && hopSolid(g.tile(int(e.x/hpS), int(r))) && e.y-r*hpS < 8 {
					e.y, e.vy, e.vx = r*hpS, 0, 0
				}
				if e.y > hpH*hpS+20 {
					e.dead = true
				}
			}
		case 'f':
			a := float64(e.t) / 40
			nx := e.ox + math.Sin(a)*34
			e.vx = nx - e.x
			e.x, e.y = nx, e.oy+math.Sin(a*2.3)*20
		}
		for p := range g.pl {
			q := &g.pl[p]
			if q.dead > 0 || q.out || q.done || abs(q.x-e.x) > 11 || q.y < e.y-13 || q.y-13 > e.y {
				continue
			}
			stomp := q.vy > 0 && q.y < e.y-3
			if q.dash == 0 && !stomp {
				g.hurt(p, sgn(q.x-e.x))
				continue
			}
			e.dead = true
			q.bugs++
			g.fx.Burst(e.x, e.y-5, 12, 1.5, "oywN")
			g.fx.Pop(e.x, e.y-14, "+20", cWhite)
			play("stomp")
			if stomp && q.dash == 0 {
				q.vy = -4.2
				q.ground = false
			}
			break
		}
	}
}

func (g *hopGame) nearest(x float64) *hopP {
	var b *hopP
	for p := range g.pl {
		q := &g.pl[p]
		if q.out || q.dead > 0 {
			continue
		}
		if b == nil || abs(q.x-x) < abs(b.x-x) {
			b = q
		}
	}
	return b
}

func (g *hopGame) camera() {
	a, b := &g.pl[0], &g.pl[1]
	lead := math.Max(a.x, b.x)
	mid := (a.x + b.x) / 2
	switch {
	case a.out:
		mid = b.x
	case b.out:
		mid = a.x
	case abs(a.x-b.x) > W-90:
		mid = lead
	}
	to := clamp(mid-W/2, 0, float64(g.w)*hpS-W)
	g.cam += clamp((to-g.cam)*0.1, -5, 5)
}

func (g *hopGame) pts(p int) int { return g.pl[p].flies*10 + g.pl[p].bugs*20 }

func (g *hopGame) finish() {
	r := &Result{Win: 2, Lines: [][3]string{
		{T("หิ่งห้อย", "Fireflies"), fmt.Sprint(g.pl[0].flies), fmt.Sprint(g.pl[1].flies)},
		{T("ปราบแมลง", "Bugs beaten"), fmt.Sprint(g.pl[0].bugs), fmt.Sprint(g.pl[1].bugs)},
		{T("คะแนน", "Score"), fmt.Sprint(g.pts(0)), fmt.Sprint(g.pts(1))},
	}}
	if g.race {
		a, b := g.pts(0), g.pts(1)
		r.Win = 3
		if a > b {
			r.Win = 0
		} else if b > a {
			r.Win = 1
		}
	} else {
		r.BestID, r.Score = "hop", g.pts(0)+g.pts(1)
		if g.state == 3 {
			r.Win = -1
		}
	}
	g.done = r
}

func (g *hopGame) Done() *Result { return g.done }
