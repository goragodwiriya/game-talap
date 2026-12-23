package main

import (
	"fmt"
	"math"
)

// ---------- บั้งไฟตะลุยอวกาศ ----------
// จอวนรอบ ออกขวาโผล่ซ้าย จรวดลอยตามแรงเฉื่อย ต้องหมุนแล้วจุดไฟขับ

const (
	rkWaves = 10
	rkGoal  = 7
	rkCore  = 24.0 // ดาวกลางสนามตอนดวล
)

var rkSize = [4]float64{0, 7, 13, 21}

type rocketShip struct {
	x, y, a, vx, vy float64
	lives           int
	dead, inv, cd   int
	out             bool
	fuel            float64 // แรงเกราะ
	guard           bool
	burn            bool
	multi           int // ยิงสามแฉก เหลือกี่เฟรม
	score, kills    int
}

type rkRock struct {
	x, y, vx, vy, a, w float64
	size, look         int
	dead               bool
}

type rkShot struct {
	x, y, vx, vy float64
	t, own       int // own -1 คือของศัตรู
	dead         bool
}

type rkFoe struct {
	kind         byte // u ยานกระติ๊บ m ผีเสื้ออวกาศ B ยานแม่
	x, y, vx, vy float64
	hp, mx, t    int
	flash        int
	dead         bool
}

type rkItem struct {
	x, y, vx, vy float64
	kind         byte
	t            int
}

type rocketGame struct {
	duel  bool
	alone bool
	wave  int
	pl    [2]rocketShip
	rock  []rkRock
	sh    []rkShot
	foe   []rkFoe
	it    []rkItem
	queue []byte // ศัตรูที่รอโผล่
	state int    // 0 เตรียม 1 เล่น 2 ผ่าน 3 แพ้
	st, t int
	win   int
	retry int
	r     RNG
	fx    Parts
	shake int
	done  *Result
}

func newRocket(mode int, seed uint64) Game {
	g := &rocketGame{duel: mode == 1, retry: 2, r: RNG{s: seed | 1}}
	g.fx.r = RNG{s: seed ^ 5}
	g.wave = startLevel(rkWaves)
	for p := range g.pl {
		g.pl[p].lives = 3
	}
	g.load()
	return g
}

func (g *rocketGame) Alone() {
	g.alone = true
	g.pl[0].lives, g.pl[1].lives, g.pl[1].out = 5, 0, true
	g.load()
}

func (g *rocketGame) load() {
	g.rock, g.sh, g.foe, g.it, g.queue = nil, nil, nil, nil, nil
	g.state, g.st, g.t = 0, 0, 0
	for p := range g.pl {
		if !g.pl[p].out {
			g.place(p)
		}
	}
	n := 2 + (g.wave+1)/2
	if g.alone {
		n = max(2, n-1)
	}
	if g.duel {
		n = 3
	}
	for i := 0; i < n; i++ {
		g.edgeRock(3)
	}
	if g.duel {
		return
	}
	for i := 0; i < g.wave; i++ {
		k := byte('m')
		if i%2 == 1 {
			k = 'u'
		}
		g.queue = append(g.queue, k)
	}
	if g.wave == 4 || g.wave == rkWaves-1 {
		g.queue = append(g.queue[:len(g.queue)/2], 'B')
	}
	if g.alone && len(g.queue) > 3 {
		g.queue = g.queue[len(g.queue)/3:]
	}
}

func (g *rocketGame) edgeRock(size int) {
	x, y := g.r.F()*W, g.r.F()*H
	if g.r.N(2) == 0 {
		x = float64(g.r.N(2)) * W
	} else {
		y = float64(g.r.N(2)) * H
	}
	g.addRock(x, y, size)
}

func (g *rocketGame) addRock(x, y float64, size int) {
	a := g.r.F() * 2 * math.Pi
	v := (0.35 + g.r.F()*0.45) * (1 + 0.45*float64(3-size)) * (1 + 0.03*float64(g.wave))
	g.rock = append(g.rock, rkRock{x: x, y: y, vx: math.Cos(a) * v, vy: math.Sin(a) * v, a: g.r.F() * 6, w: (g.r.F() - 0.5) * 0.05, size: size, look: g.r.N(3)})
}

func (g *rocketGame) place(p int) {
	q := &g.pl[p]
	x, a := 190.0, -math.Pi/2
	if g.duel {
		x, a = 70, 0
	}
	if p == 1 {
		x, a = W-x, math.Pi-a
	}
	if g.alone {
		x = W / 2
	}
	*q = rocketShip{x: x, y: H / 2, a: a, lives: q.lives, inv: 150, fuel: 100, score: q.score, kills: q.kills}
}

// wrapD ผลต่างบนจอที่วนรอบ ใช้ทางที่สั้นกว่า
func wrapD(ax, ay, bx, by float64) (float64, float64) {
	return math.Remainder(bx-ax, W), math.Remainder(by-ay, H)
}

func wrapXY(x, y *float64) {
	*x = math.Mod(*x+2*W, W)
	*y = math.Mod(*y+2*H, H)
}

func (g *rocketGame) near(ax, ay, bx, by, r float64) bool {
	dx, dy := wrapD(ax, ay, bx, by)
	return dx*dx+dy*dy < r*r
}

func (g *rocketGame) up(p int) bool { return g.pl[p].dead == 0 && !g.pl[p].out }

func (g *rocketGame) Step(in [2]Pad) {
	g.st++
	g.fx.Step()
	if g.shake > 0 {
		g.shake--
	}
	switch g.state {
	case 0:
		if g.st > 90 {
			g.state, g.st = 1, 0
			play("go")
		}
	case 2:
		if g.st > 140 {
			if g.wave+1 >= rkWaves {
				g.finish(2)
				return
			}
			g.wave++
			for p := range g.pl { // คนที่หมดชีวิตกลับมาในรอบใหม่
				if q := &g.pl[p]; q.out && !(g.alone && p == 1) {
					q.out, q.lives = false, 1
				}
			}
			g.load()
			return
		}
	case 3:
		if g.st > 120 {
			if !g.duel && g.retry > 0 {
				g.retry--
				for p := range g.pl {
					if q := &g.pl[p]; !(g.alone && p == 1) {
						q.out, q.lives = false, 3
					}
				}
				g.load()
				return
			}
			g.finish(g.win)
			return
		}
	}
	if g.state == 1 {
		g.t++
	}
	for p := range g.pl {
		g.stepShip(p, in[p])
	}
	for i := range g.rock {
		r := &g.rock[i]
		r.x, r.y, r.a = r.x+r.vx, r.y+r.vy, r.a+r.w
		wrapXY(&r.x, &r.y)
	}
	g.stepFoes()
	g.stepShots()
	g.stepItems()
	if g.state != 1 {
		return
	}
	for p := range g.pl {
		g.touch(p)
	}
	g.sweep()
	if g.duel {
		if g.t%600 == 599 && len(g.rock) < 6 {
			g.edgeRock(3)
		}
		if g.t%800 == 400 && len(g.it) < 2 {
			g.drop(W/2+(g.r.F()-0.5)*200, 30, "ts"[g.r.N(2)])
		}
		for p := range g.pl {
			if g.pl[p].kills >= rkGoal {
				g.win, g.state, g.st = p, 3, 0
				play("clear")
				return
			}
		}
		return
	}
	if len(g.queue) > 0 && (g.t%340 == 200 || len(g.rock) == 0 && len(g.foe) == 0) {
		g.spawnFoe(g.queue[0])
		g.queue = g.queue[1:]
	}
	if g.pl[0].out && g.pl[1].out {
		g.win, g.state, g.st = -1, 3, 0
	} else if len(g.rock) == 0 && len(g.foe) == 0 && len(g.queue) == 0 {
		g.state, g.st = 2, 0
		play("clear")
	}
}

func (g *rocketGame) stepShip(p int, in Pad) {
	q := &g.pl[p]
	if q.out {
		if g.state == 1 && in.Hit[kA] && g.pl[1-p].lives > 1 && !g.duel && !g.alone { // ยืมชีวิตเพื่อน
			g.pl[1-p].lives--
			q.lives, q.out = 1, false
			g.place(p)
			play("revive")
		}
		return
	}
	if q.dead > 0 {
		if q.dead--; q.dead == 0 {
			if !g.duel {
				q.lives--
				if q.lives <= 0 {
					q.out = true
					return
				}
			}
			k := *q
			g.place(p)
			q.score, q.kills = k.score, k.kills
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
	if q.multi > 0 {
		q.multi--
	}
	q.a += in.X() * 0.075
	cs, sn := math.Cos(q.a), math.Sin(q.a)
	q.burn = in.Held[kUp]
	if q.burn {
		q.vx += cs * 0.062
		q.vy += sn * 0.062
		if g.st%3 == 0 {
			g.fx.Burst(q.x-cs*11, q.y-sn*11, 1, 0.6, "yor")
		}
	}
	drag := 0.992
	if in.Held[kDown] {
		drag = 0.96
	}
	q.vx, q.vy = q.vx*drag, q.vy*drag
	if v := math.Hypot(q.vx, q.vy); v > 2.7 {
		q.vx, q.vy = q.vx/v*2.7, q.vy/v*2.7
	}
	if g.duel { // ดาวกลางสนามดูดเบาๆ
		dx, dy := W/2-q.x, H/2-q.y
		d := math.Hypot(dx, dy)
		if d < 170 {
			f := 0.85 / math.Max(d, 30)
			q.vx, q.vy = q.vx+dx/d*f, q.vy+dy/d*f
		}
	}
	q.x, q.y = q.x+q.vx, q.y+q.vy
	wrapXY(&q.x, &q.y)
	q.guard = in.Held[kB] && q.fuel > 0 && (q.guard || q.fuel > 15)
	if q.guard {
		q.fuel = max(0, q.fuel-0.85)
	} else if !in.Held[kB] {
		q.fuel = min(100, q.fuel+0.16)
	}
	if in.Held[kA] && q.cd == 0 && g.state == 1 && !q.guard {
		q.cd = 13
		n := 0
		if q.multi > 0 {
			n = 1
		}
		for k := -n; k <= n; k++ {
			a := q.a + float64(k)*0.2
			c, s := math.Cos(a), math.Sin(a)
			g.sh = append(g.sh, rkShot{x: q.x + c*11, y: q.y + s*11, vx: c*4.4 + q.vx*0.4, vy: s*4.4 + q.vy*0.4, own: p})
		}
		play("pew")
	}
}

// touch เช็กการชนของจรวดกับทุกอย่าง
func (g *rocketGame) touch(p int) {
	q := &g.pl[p]
	if !g.up(p) {
		return
	}
	bounce := func(x, y float64) {
		dx, dy := wrapD(x, y, q.x, q.y)
		d := math.Hypot(dx, dy) + 0.01
		q.vx, q.vy = q.vx+dx/d*1.1, q.vy+dy/d*1.1
		play("clink")
		g.fx.Burst(q.x-dx/d*10, q.y-dy/d*10, 6, 1.2, "cwb")
	}
	if g.duel && math.Hypot(q.x-W/2, q.y-H/2) < rkCore+6 {
		if q.guard || q.inv > 0 {
			bounce(W/2, H/2)
		} else {
			g.kill(p, -1)
			return
		}
	}
	for i := range g.rock {
		r := &g.rock[i]
		if r.dead || !g.near(q.x, q.y, r.x, r.y, rkSize[r.size]+6) {
			continue
		}
		if q.guard {
			bounce(r.x, r.y)
			g.crack(r, p)
		} else if q.inv == 0 {
			g.crack(r, p)
			g.kill(p, -1)
			return
		}
	}
	for i := range g.foe {
		e := &g.foe[i]
		rr := 11.0
		if e.kind == 'B' {
			rr = 32
		}
		if e.dead || !g.near(q.x, q.y, e.x, e.y, rr+6) {
			continue
		}
		if q.guard {
			bounce(e.x, e.y)
		} else if q.inv == 0 {
			g.kill(p, -1)
			return
		}
	}
	if o := &g.pl[1-p]; g.duel && p == 0 && g.up(1) && g.near(q.x, q.y, o.x, o.y, 13) { // ชนกันเองเด้งออก
		dx, dy := wrapD(o.x, o.y, q.x, q.y)
		d := math.Hypot(dx, dy) + 0.01
		q.vx, q.vy, o.vx, o.vy = q.vx+dx/d*0.9, q.vy+dy/d*0.9, o.vx-dx/d*0.9, o.vy-dy/d*0.9
		play("clink")
	}
}

func (g *rocketGame) kill(p, by int) {
	q := &g.pl[p]
	q.dead, q.multi = 90, 0
	g.shake = 12
	play("boom")
	g.fx.Burst(q.x, q.y, 40, 2.8, [2]string{"rRoyw", "pPmyw"}[p])
	if g.duel { // ชนเองก็เสียแต้มให้อีกฝ่าย
		g.pl[1-p].kills++
		_ = by
	}
}

// crack หินแตกเป็นชิ้นเล็กลง
func (g *rocketGame) crack(r *rkRock, by int) {
	if r.dead {
		return
	}
	r.dead = true
	pt := []int{0, 20, 10, 5}[r.size]
	if by >= 0 {
		g.pl[by].score += pt
	}
	play("crack")
	g.fx.Burst(r.x, r.y, 6+r.size*5, 1.8, "lgGw")
	if r.size > 1 {
		for i := 0; i < 2; i++ {
			g.addRock(r.x, r.y, r.size-1)
		}
	} else if g.r.N(9) == 0 {
		g.drop(r.x, r.y, "ttssh"[g.r.N(5)])
	}
}

func (g *rocketGame) drop(x, y float64, k byte) {
	if len(g.it) < 3 {
		a := g.r.F() * 6.28
		g.it = append(g.it, rkItem{x: x, y: y, vx: math.Cos(a) * 0.3, vy: math.Sin(a) * 0.3, kind: k})
	}
}

func (g *rocketGame) spawnFoe(k byte) {
	e := rkFoe{kind: k, x: float64(g.r.N(2)) * W, y: 40 + g.r.F()*190, hp: 3, vx: 0.9}
	switch k {
	case 'm':
		e.hp = 2
	case 'B':
		e.hp = 70
		if g.wave > 5 {
			e.hp = 110
		}
		if g.alone {
			e.hp = e.hp * 6 / 10
		}
		play("warn")
	}
	e.mx = e.hp
	if e.x > 0 {
		e.vx = -e.vx
	}
	g.foe = append(g.foe, e)
}

// prey จรวดที่ใกล้สุด
func (g *rocketGame) prey(x, y float64) *rocketShip {
	var b *rocketShip
	bd := 1e18
	for p := range g.pl {
		if q := &g.pl[p]; g.up(p) {
			dx, dy := wrapD(x, y, q.x, q.y)
			if d := dx*dx + dy*dy; d < bd {
				b, bd = q, d
			}
		}
	}
	return b
}

func (g *rocketGame) stepFoes() {
	for i := range g.foe {
		e := &g.foe[i]
		e.t++
		if e.flash > 0 {
			e.flash--
		}
		q := g.prey(e.x, e.y)
		shot := func(a, v float64) {
			g.sh = append(g.sh, rkShot{x: e.x, y: e.y, vx: math.Cos(a) * v, vy: math.Sin(a) * v, own: -1})
		}
		switch e.kind {
		case 'u': // ลอยผ่านจอแล้วยิงใส่
			e.x += e.vx * 0.9
			e.y += math.Sin(float64(e.t)/36) * 0.9
			if e.t%100 == 60 && q != nil && g.state == 1 {
				dx, dy := wrapD(e.x, e.y, q.x, q.y)
				shot(math.Atan2(dy, dx)+(g.r.F()-0.5)*0.3, 1.7)
				play("shoot")
			}
		case 'm': // บินตามช้าๆ
			if q != nil {
				dx, dy := wrapD(e.x, e.y, q.x, q.y)
				d := math.Hypot(dx, dy) + 1
				e.vx, e.vy = e.vx+dx/d*0.022, e.vy+dy/d*0.022
			}
			if v := math.Hypot(e.vx, e.vy); v > 1.15 {
				e.vx, e.vy = e.vx/v*1.15, e.vy/v*1.15
			}
			e.x, e.y = e.x+e.vx+math.Sin(float64(e.t)/9)*0.5, e.y+e.vy
		case 'B':
			e.x += math.Cos(float64(e.t)/150) * 0.8
			e.y += math.Sin(float64(e.t)/97) * 0.7
			rage := e.hp < e.mx/2
			ev := 120
			if rage {
				ev = 84
			}
			if g.state == 1 && e.t > 60 {
				if e.t%ev == 0 {
					for k := 0; k < 10; k++ {
						shot(float64(e.t)/70+float64(k)*math.Pi/5, 1.25)
					}
					play("shoot")
				}
				if e.t%260 == 130 && len(g.foe) < 4 {
					g.foe = append(g.foe, rkFoe{kind: 'm', x: e.x, y: e.y + 20, vy: 1, hp: 2, mx: 2})
				}
			}
		}
		wrapXY(&e.x, &e.y)
	}
}

func (g *rocketGame) stepShots() {
	k := 0
	for _, s := range g.sh {
		s.t++
		s.x, s.y = s.x+s.vx, s.y+s.vy
		wrapXY(&s.x, &s.y)
		life := 62
		if s.own < 0 {
			life = 190
		}
		if g.duel && math.Hypot(s.x-W/2, s.y-H/2) < rkCore {
			s.dead = true
			g.fx.Burst(s.x, s.y, 3, 0.8, "yw")
		}
		if !s.dead && s.own >= 0 {
			for i := range g.rock {
				if r := &g.rock[i]; !r.dead && g.near(s.x, s.y, r.x, r.y, rkSize[r.size]+2) {
					s.dead = true
					g.crack(r, s.own)
					break
				}
			}
			for i := range g.foe {
				e := &g.foe[i]
				rr := 12.0
				if e.kind == 'B' {
					rr = 32
				}
				if s.dead || e.dead || !g.near(s.x, s.y, e.x, e.y, rr) {
					continue
				}
				s.dead = true
				e.hp--
				e.flash = 5
				g.fx.Burst(s.x, s.y, 3, 1, "yw")
				if e.hp <= 0 {
					e.dead = true
					pt := map[byte]int{'u': 60, 'm': 40, 'B': 500}[e.kind]
					g.pl[s.own].score += pt
					g.pl[s.own].kills++
					g.fx.Pop(e.x, e.y-10, fmt.Sprint("+", pt), cP[s.own])
					if e.kind == 'B' {
						play("bigboom")
						g.shake = 24
						g.fx.Burst(e.x, e.y, 90, 4, "yorwm")
						g.drop(e.x, e.y, 'h')
					} else {
						play("boom")
						g.fx.Burst(e.x, e.y, 20, 2, "yorw")
						if g.r.N(3) == 0 {
							g.drop(e.x, e.y, "tsh"[g.r.N(3)])
						}
					}
				} else {
					play("clink")
				}
			}
		}
		for p := range g.pl { // โดนจรวด
			q := &g.pl[p]
			if s.dead || s.own == p || s.own >= 0 && !g.duel || !g.up(p) || !g.near(s.x, s.y, q.x, q.y, 8) {
				continue
			}
			s.dead = true
			if q.guard {
				play("clink")
				g.fx.Burst(s.x, s.y, 6, 1.2, "cw")
			} else if q.inv == 0 && g.state == 1 {
				g.kill(p, s.own)
			}
		}
		if !s.dead && s.t < life {
			g.sh[k] = s
			k++
		}
	}
	g.sh = g.sh[:k]
}

// sweep เก็บกวาดหินกับศัตรูที่แตกแล้ว
func (g *rocketGame) sweep() {
	k := 0
	for _, r := range g.rock {
		if !r.dead {
			g.rock[k] = r
			k++
		}
	}
	g.rock = g.rock[:k]
	k = 0
	for _, e := range g.foe {
		if !e.dead {
			g.foe[k] = e
			k++
		}
	}
	g.foe = g.foe[:k]
}

func (g *rocketGame) stepItems() {
	k := 0
	for _, i := range g.it {
		i.t++
		i.x, i.y = i.x+i.vx, i.y+i.vy
		wrapXY(&i.x, &i.y)
		got := false
		for p := range g.pl {
			q := &g.pl[p]
			if !g.up(p) || !g.near(i.x, i.y, q.x, q.y, 15) {
				continue
			}
			got = true
			s := ""
			switch i.kind {
			case 't':
				q.multi = 720
				s = T("ยิงสามแฉก", "Triple shot")
			case 's':
				q.fuel = 100
				q.inv = max(q.inv, 240)
				s = T("เกราะเต็ม", "Full shield")
			case 'h':
				q.lives++
				s = T("ชีวิต +1", "Life +1")
			}
			play("power")
			g.fx.Pop(q.x, q.y-14, s, cP[p])
			break
		}
		if !got && i.t < 900 {
			g.it[k] = i
			k++
		}
	}
	g.it = g.it[:k]
}

func (g *rocketGame) finish(w int) {
	r := &Result{Win: w}
	if g.duel {
		r.Lines = [][3]string{{T("ยิงโดน", "Hits"), fmt.Sprint(g.pl[0].kills), fmt.Sprint(g.pl[1].kills)}}
	} else {
		r.BestID, r.Score = "rocket", g.pl[0].score+g.pl[1].score
		r.Lines = [][3]string{{T("ปราบยาน", "Ships downed"), fmt.Sprint(g.pl[0].kills), fmt.Sprint(g.pl[1].kills)},
			{T("คะแนน", "Score"), fmt.Sprint(g.pl[0].score), fmt.Sprint(g.pl[1].score)}}
	}
	g.done = r
}

func (g *rocketGame) Done() *Result { return g.done }

func (g *rocketGame) Bot(b *cpu) Pad { return g.think(b, 1) }

func (g *rocketGame) think(b *cpu, p int) Pad {
	return b.lag([]int{12, 6, 2}[b.skill], func() (h [kCount]bool) {
		q := &g.pl[p]
		if g.state != 1 || !g.up(p) {
			return
		}
		// เป้าที่น่ายิงสุด และสิ่งที่กำลังจะชน
		var tx, ty, tvx, tvy float64
		best, danger, ax, ay := 1e9, 0.0, 0.0, 0.0
		look := func(x, y, vx, vy, r, w float64, aim bool) {
			dx, dy := wrapD(q.x, q.y, x, y)
			d := math.Hypot(dx, dy)
			if aim && d*w < best {
				best, tx, ty, tvx, tvy = d*w, dx, dy, vx, vy
			}
			for t := 0.0; t < 40; t += 5 {
				ex, ey := dx+(vx-q.vx)*t, dy+(vy-q.vy)*t
				if e := math.Hypot(ex, ey) - r - 8; e < 6 {
					if v := 1 / (t + 4); v > danger {
						danger, ax, ay = v, dx/(d+0.1), dy/(d+0.1)
					}
				}
			}
		}
		for i := range g.rock {
			r := &g.rock[i]
			w := 1.0
			if g.duel {
				w = 2.2
			}
			look(r.x, r.y, r.vx, r.vy, rkSize[r.size], w, true)
		}
		for i := range g.foe {
			e := &g.foe[i]
			rr := 11.0
			if e.kind == 'B' {
				rr = 32
			}
			look(e.x, e.y, e.vx, e.vy, rr, 0.6, true)
		}
		for _, s := range g.sh {
			if s.own < 0 || g.duel && s.own != p {
				look(s.x, s.y, s.vx, s.vy, 0, 1, false)
			}
		}
		if g.duel {
			look(W/2, H/2, 0, 0, rkCore+4, 1, false)
			if o := &g.pl[1-p]; g.up(1-p) && o.inv == 0 {
				look(o.x, o.y, o.vx, o.vy, 0, 0.5, true)
			}
		}
		if danger > 0.05 && q.fuel > 15 && b.r.N(3) < b.skill+1 {
			h[kB] = true
		}
		want := q.a
		if best < 1e9 {
			d := math.Hypot(tx, ty)
			t := d / 4.6
			want = math.Atan2(ty+(tvy-q.vy*0.6)*t, tx+(tvx-q.vx*0.6)*t)
			if b.skill == 0 {
				want += (b.r.F() - 0.5) * 0.3
			}
			h[kA] = abs(angDiff(want, q.a)) < 0.16+8/(d+20) && d < 250
			h[kUp] = d > 170 && abs(angDiff(want, q.a)) < 0.5 && math.Hypot(q.vx, q.vy) < 0.9
		}
		if danger > 0.03 { // หันหนีแล้วเร่ง
			away := math.Atan2(-ay, -ax)
			if abs(angDiff(away, q.a)) < 1.1 {
				h[kUp] = true
			}
			h[kDown] = !h[kUp]
		} else if math.Hypot(q.vx, q.vy) > 1.2 {
			h[kDown] = true
		}
		d := angDiff(want, q.a)
		h[kLeft], h[kRight] = d < -0.06, d > 0.06
		return
	})
}

// angDiff มุม a ลบ b ในช่วง -pi ถึง pi
func angDiff(a, b float64) float64 {
	return math.Remainder(a-b, 2*math.Pi)
}
