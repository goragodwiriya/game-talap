package main

import (
	"fmt"
	"math"
)

// ---------- ฝูงบินว่าว ----------

type kitePl struct {
	x, y   float64
	lives  int
	level  int
	shield int
	inv    int
	dead   int
	out    bool
	cool   int
	score  int
	kills  int
	tilt   float64
}

type kShot struct {
	x, y, vx, vy float64
	own          int // -1 ศัตรู
	dmg          int
	big          bool
	dead         bool
}

type kFoe struct {
	kind   byte // m ยุง  d แมลงปอ  t ผีเสื้อ  b ด้วง  L โคมลอย
	x, y   float64
	oy     float64
	vx, vy float64
	hp     int
	t      int
	flash  int
	dead   bool
}

type kBoss struct {
	kind   int
	x, y   float64
	hp, mx int
	t      int
	flash  int
	trail  [][2]float64
	rush   int
	dying  int
}

type kWave struct {
	at   int
	kind byte
	n    int
	y    float64
	gap  int
}

type kiteGame struct {
	race  bool
	stage int
	pl    [2]kitePl
	sh    []kShot
	en    []kFoe
	it    []item
	waves []kWave
	boss  *kBoss
	gauge float64
	str   int // สายป่านทำงานอยู่
	state int
	st, t int
	r     RNG
	fx    Parts
	shake int
	win   int
	done  *Result
}

const kiteStages = 3

func newKite(mode int, seed uint64) Game {
	g := &kiteGame{race: mode == 1, r: RNG{s: seed | 1}, gauge: 100}
	g.fx.r = RNG{s: seed ^ 9}
	for p := range g.pl {
		g.pl[p] = kitePl{lives: 3, level: 1}
	}
	g.load()
	return g
}

func (g *kiteGame) load() {
	g.sh, g.en, g.it, g.boss = nil, nil, nil, nil
	g.state, g.st, g.t = 0, 0, 0
	for p := range g.pl {
		q := &g.pl[p]
		if q.out {
			q.out, q.lives, q.level = false, 1, 1
		}
		g.place(p)
	}
	// ลำดับคลื่นศัตรู สุ่มจากเมล็ดเดียวกันจึงซ้ำได้ แต่ละด่านหนาขึ้น
	g.waves = nil
	at := 60
	kinds := []string{"mmmdmtm", "mdmtdbmt", "dmtbdtbmd"}[g.stage]
	i := 0
	for at < 3300 {
		k := kinds[i%len(kinds)]
		i++
		w := kWave{at: at, kind: k, y: 50 + g.r.F()*150}
		switch k {
		case 'm':
			w.n, w.gap = 5+g.stage, 16
		case 'd':
			w.n, w.gap = 3+g.stage, 24
		case 't':
			w.n, w.gap = 2+g.stage/2, 50
		case 'b':
			w.n, w.gap = 1+g.stage/2, 70
		}
		g.waves = append(g.waves, w)
		if i%4 == 2 {
			g.waves = append(g.waves, kWave{at: at + 60, kind: 'L', n: 1, y: 60 + g.r.F()*120, gap: 1})
		}
		at += 210 - g.stage*25
	}
}

func (g *kiteGame) Tune() string {
	if g.boss != nil && g.boss.dying == 0 {
		return "boss"
	}
	return "kite"
}

func (g *kiteGame) place(p int) {
	q := &g.pl[p]
	q.x, q.y, q.inv, q.dead = 70, 100+float64(p)*70, 150, 0
}

func (g *kiteGame) up(p int) bool { return g.pl[p].dead == 0 && !g.pl[p].out }

func (g *kiteGame) Step(in [2]Pad) {
	g.st++
	g.fx.Step()
	if g.shake > 0 {
		g.shake--
	}
	if g.state == 0 && g.st > 90 {
		g.state, g.st = 1, 0
		play("go")
	}
	if g.state == 2 && g.st > 150 {
		g.stage++
		if g.stage >= kiteStages {
			g.finish(2)
			return
		}
		g.load()
		return
	}
	if g.state == 3 {
		if g.st > 90 {
			g.finish(-1)
		}
		return
	}
	for p := range g.pl {
		g.stepP(p, in[p])
	}
	g.stepString(in)
	if g.state == 1 {
		g.t++
		g.spawn()
		if g.boss != nil {
			g.stepBoss()
		}
	}
	g.stepFoes()
	g.stepShots()
	g.stepItems()
	if g.pl[0].out && g.pl[1].out {
		g.state, g.st = 3, 0
	}
}

func (g *kiteGame) finish(w int) {
	r := &Result{Win: w, Lines: [][3]string{
		{T("ปราบแมลง", "Bugs beaten"), fmt.Sprint(g.pl[0].kills), fmt.Sprint(g.pl[1].kills)},
		{T("คะแนน", "Score"), fmt.Sprint(g.pl[0].score), fmt.Sprint(g.pl[1].score)},
	}}
	if g.race {
		a, b := g.pl[0].score, g.pl[1].score
		r.Win = 3
		if a > b {
			r.Win = 0
		} else if b > a {
			r.Win = 1
		}
	} else {
		r.BestID, r.Score = "kite", g.pl[0].score+g.pl[1].score
	}
	g.done = r
}

func (g *kiteGame) Done() *Result { return g.done }

func (g *kiteGame) stepP(p int, in Pad) {
	q := &g.pl[p]
	if q.out {
		if m := &g.pl[1-p]; !g.race && in.Hit[kA] && m.lives > 1 {
			m.lives--
			q.lives, q.out, q.level = 1, false, 1
			g.place(p)
			play("revive")
		}
		return
	}
	if q.dead > 0 {
		q.dead--
		if q.dead == 0 {
			g.place(p)
		}
		return
	}
	if q.inv > 0 {
		q.inv--
	}
	if q.shield > 0 {
		q.shield--
	}
	if q.cool > 0 {
		q.cool--
	}
	dx, dy := in.X(), in.Y()
	sp := 2.1
	if dx != 0 && dy != 0 {
		sp *= 0.72
	}
	q.x = clamp(q.x+dx*sp, 16, W-24)
	q.y = clamp(q.y+dy*sp, 38, H-16)
	q.tilt = approach(q.tilt, dy*0.22, 0.03)
	if in.Held[kA] && q.cool == 0 {
		q.cool = 11
		if q.level >= 4 {
			q.cool = 8
		}
		add := func(oy, vy float64) {
			g.sh = append(g.sh, kShot{x: q.x + 12, y: q.y + oy, vx: 6, vy: vy, own: p, dmg: 1})
		}
		switch q.level {
		case 1:
			add(0, 0)
		case 2:
			add(-4, 0)
			add(4, 0)
		default:
			add(0, 0)
			add(-4, -0.9)
			add(4, 0.9)
		}
		play("pew")
	}
}

// stepString สายป่านคมระหว่างว่าวสองตัว ตัดแมลงและกระสุนที่พาดผ่าน
func (g *kiteGame) stepString(in [2]Pad) {
	a, b := &g.pl[0], &g.pl[1]
	g.str = 0
	want := g.up(0) && in[0].Held[kB] || g.up(1) && in[1].Held[kB]
	if !want || g.gauge < 1 {
		g.gauge = math.Min(100, g.gauge+0.09)
		return
	}
	if g.up(0) && g.up(1) {
		g.str = 1
		g.gauge -= 0.55
		if g.st%6 == 0 {
			play("twang")
		}
		near := func(x, y, r float64) bool {
			vx, vy := b.x-a.x, b.y-a.y
			t := clamp(((x-a.x)*vx+(y-a.y)*vy)/math.Max(1, vx*vx+vy*vy), 0, 1)
			return math.Hypot(x-a.x-vx*t, y-a.y-vy*t) < r
		}
		who := g.st / 5 % 2
		for i := range g.sh {
			if s := &g.sh[i]; s.own < 0 && near(s.x, s.y, 6) {
				s.dead = true
				g.fx.Burst(s.x, s.y, 3, 0.8, "wm")
			}
		}
		if g.st%5 == 0 {
			for i := range g.en {
				if e := &g.en[i]; !e.dead && near(e.x, e.y, 11) {
					g.hit(e, 2, who)
				}
			}
			if k := g.boss; k != nil && near(k.x, k.y, 26) {
				g.hitBoss(2, who)
			}
		}
		return
	}
	// เหลือคนเดียว ใช้เป็นคลื่นกระแทกรอบตัวแทน
	for p := range g.pl {
		if g.up(p) && in[p].Hit[kB] && g.gauge >= 45 {
			g.gauge -= 45
			q := &g.pl[p]
			play("bigboom")
			g.shake = 10
			for k := 0; k < 40; k++ {
				an := float64(k) * math.Pi / 20
				g.fx.p = append(g.fx.p, Part{x: q.x, y: q.y, vx: math.Cos(an) * 5, vy: math.Sin(an) * 5, life: 16, max: 16, size: 3, col: cP[p]})
			}
			for i := range g.sh {
				if s := &g.sh[i]; s.own < 0 && math.Hypot(s.x-q.x, s.y-q.y) < 85 {
					s.dead = true
				}
			}
			for i := range g.en {
				if e := &g.en[i]; !e.dead && math.Hypot(e.x-q.x, e.y-q.y) < 85 {
					g.hit(e, 6, p)
				}
			}
			if k := g.boss; k != nil && math.Hypot(k.x-q.x, k.y-q.y) < 110 {
				g.hitBoss(12, p)
			}
		}
	}
}

func (g *kiteGame) spawn() {
	k := 0
	for i := range g.waves {
		w := &g.waves[i]
		if g.t >= w.at && w.n > 0 {
			hp := map[byte]int{'m': 1, 'd': 2, 't': 5, 'b': 9, 'L': 2}[w.kind]
			e := kFoe{kind: w.kind, x: W + 16, y: w.y, oy: w.y, hp: hp + g.stage*hp/3}
			if w.kind == 't' || w.kind == 'b' {
				e.y = clamp(w.y+float64(w.n%3-1)*46, 46, 220)
				e.oy = e.y
			}
			if w.kind == 'd' {
				e.y = 44 + g.r.F()*170
			}
			g.en = append(g.en, e)
			w.n--
			w.at += w.gap
		}
		if w.n > 0 {
			k++
		}
	}
	if k == 0 && len(g.en) == 0 && g.boss == nil {
		hp := []int{190, 260, 340}[g.stage]
		g.boss = &kBoss{kind: g.stage, x: W + 50, y: 130, hp: hp, mx: hp}
		play("warn")
	}
}

func (g *kiteGame) target(x, y float64) (float64, float64) {
	bd, bx, by := 1e9, 0.0, y
	for p := range g.pl {
		if g.up(p) {
			if d := math.Hypot(g.pl[p].x-x, g.pl[p].y-y); d < bd {
				bd, bx, by = d, g.pl[p].x, g.pl[p].y
			}
		}
	}
	return bx, by
}

func (g *kiteGame) aim(x, y, sp, off float64) {
	tx, ty := g.target(x, y)
	a := math.Atan2(ty-y, tx-x) + off
	g.sh = append(g.sh, kShot{x: x, y: y, vx: math.Cos(a) * sp, vy: math.Sin(a) * sp, own: -1})
}

func (g *kiteGame) stepFoes() {
	for i := range g.en {
		e := &g.en[i]
		if e.dead {
			continue
		}
		e.t++
		if e.flash > 0 {
			e.flash--
		}
		switch e.kind {
		case 'm':
			e.x -= 1.7
			e.y = e.oy + math.Sin(float64(e.t)/22)*34
		case 'd':
			if e.t < 50 {
				e.x -= 1.6
			} else {
				if e.t == 50 {
					tx, ty := g.target(e.x, e.y)
					a := math.Atan2(ty-e.y, tx-e.x)
					e.vx, e.vy = math.Min(-1.5, math.Cos(a)*3.6), math.Sin(a)*2.4
				}
				e.x += e.vx
				e.y += e.vy
			}
		case 't':
			e.x -= 0.75
			e.y = e.oy + math.Sin(float64(e.t)/30)*14
			if e.t%95 == 60 {
				for _, o := range []float64{-0.3, 0, 0.3} {
					g.aim(e.x-6, e.y, 1.7, o)
				}
			}
		case 'b':
			e.x -= 0.55
			if e.t%70 == 50 {
				g.aim(e.x-8, e.y, 2.3, 0)
			}
		case 'L':
			e.x -= 0.9
			e.y = e.oy + math.Sin(float64(e.t)/40)*20
		}
		if e.x < -24 || e.y < -30 || e.y > H+30 {
			e.dead = true
			continue
		}
		if e.kind == 'L' {
			continue
		}
		for p := range g.pl {
			if g.up(p) && abs(g.pl[p].x-e.x) < 12 && abs(g.pl[p].y-e.y) < 11 {
				g.hurt(p)
				g.hit(e, 3, p)
			}
		}
	}
	k := 0
	for _, e := range g.en {
		if !e.dead {
			g.en[k] = e
			k++
		}
	}
	g.en = g.en[:k]
}

func (g *kiteGame) hit(e *kFoe, dmg, by int) {
	e.hp -= dmg
	e.flash = 4
	if e.hp > 0 || e.dead {
		return
	}
	e.dead = true
	if e.kind == 'L' {
		pool := []string{"i_star", "i_star", "i_shield", "i_string", "i_heart"}
		g.it = append(g.it, item{e.x, e.y, pool[g.r.N(len(pool))], 600})
		play("glow")
		return
	}
	pts := map[byte]int{'m': 10, 'd': 20, 't': 40, 'b': 60}[e.kind]
	g.pl[by].score += pts
	g.pl[by].kills++
	g.gauge = math.Min(100, g.gauge+2)
	g.fx.Burst(e.x, e.y, 14, 1.8, "oywr")
	g.fx.Pop(e.x, e.y-8, fmt.Sprint(pts), cP[by])
	play("crack")
}

func (g *kiteGame) hitBoss(dmg, by int) {
	b := g.boss
	if b.dying > 0 || b.x > W-20 {
		return
	}
	b.hp -= dmg
	b.flash = 3
	g.pl[by].score += dmg
	if b.hp <= 0 {
		b.dying = 1
		g.pl[0].score += 150
		g.pl[1].score += 150
		for i := range g.sh { // ห้ามตัดสไลซ์ตรงนี้ เพราะอาจกำลังวนกระสุนอยู่
			g.sh[i].dead = true
		}
		for i := range g.en {
			g.en[i].dead = true
		}
		play("bigboom")
	}
}

func (g *kiteGame) stepBoss() {
	b := g.boss
	b.t++
	if b.flash > 0 {
		b.flash--
	}
	if b.dying > 0 {
		b.dying++
		g.shake = 4
		if b.dying%8 == 0 {
			g.fx.Burst(b.x+g.r.F()*50-25, b.y+g.r.F()*36-18, 18, 2.2, "yorw")
			play("boom")
		}
		if b.dying > 100 {
			g.fx.Burst(b.x, b.y, 80, 4, "yorwm")
			play("bigboom")
			g.boss = nil
			g.state, g.st = 2, 0
			g.waves = nil
			play("clear")
		}
		return
	}
	rage := b.hp < b.mx/2
	ring := func(n int, sp, off float64) {
		for i := 0; i < n; i++ {
			a := off + float64(i)*2*math.Pi/float64(n)
			g.sh = append(g.sh, kShot{x: b.x, y: b.y, vx: math.Cos(a) * sp, vy: math.Sin(a) * sp, own: -1})
		}
	}
	switch b.kind {
	case 0: // ราชินียุง
		b.x = approach(b.x, 390, 1.4)
		b.y = 135 + math.Sin(float64(b.t)/55)*70
		if b.t%80 == 0 {
			for _, o := range []float64{-0.4, -0.2, 0, 0.2, 0.4} {
				g.aim(b.x-26, b.y, 1.9, o)
			}
		}
		if b.t%200 == 120 {
			for i := 0; i < 4; i++ {
				g.en = append(g.en, kFoe{kind: 'm', x: b.x + float64(i)*18, y: b.y, oy: clamp(b.y, 70, 200), hp: 1, t: i * 12})
			}
		}
		if rage && b.t%130 == 65 {
			ring(12, 1.4, float64(b.t))
		}
	case 1: // หนอนแก้วยักษ์ เลื้อยวนรอบจอ
		a := float64(b.t) / 110
		tx, ty := 300+math.Cos(a)*130, 138+math.Sin(a*2)*82
		d := math.Hypot(tx-b.x, ty-b.y)
		sp := math.Min(d, 2.6)
		if d > 0 {
			b.x += (tx - b.x) / d * sp
			b.y += (ty - b.y) / d * sp
		}
		b.trail = append([][2]float64{{b.x, b.y}}, b.trail...)
		if len(b.trail) > 90 {
			b.trail = b.trail[:90]
		}
		every := 34
		if rage {
			every = 22
		}
		if b.t%every == 0 && len(b.trail) > 80 {
			s := b.trail[10+(b.t/every%6)*12]
			g.aim(s[0], s[1], 1.8, 0)
		}
		if b.t%230 == 0 {
			ring(10, 1.5, 0.3)
		}
	case 2: // ด้วงเหล็ก
		if b.rush == 0 {
			b.x = approach(b.x, 392, 2)
			_, ty := g.target(b.x, b.y)
			b.y = approach(b.y, clamp(ty, 60, 220), 0.8)
			if b.t%50 == 0 {
				g.sh = append(g.sh, kShot{x: b.x - 28, y: b.y - 8, vx: -2.6, own: -1, big: true}, kShot{x: b.x - 28, y: b.y + 8, vx: -2.6, own: -1, big: true})
			}
			if b.t%9 == 0 && (rage || b.t%360 < 160) {
				a := float64(b.t) / 13
				g.sh = append(g.sh, kShot{x: b.x, y: b.y, vx: math.Cos(a) * 1.5, vy: math.Sin(a) * 1.5, own: -1}, kShot{x: b.x, y: b.y, vx: -math.Cos(a) * 1.5, vy: -math.Sin(a) * 1.5, own: -1})
			}
			if b.t%360 == 300 {
				b.rush = 1
				play("warn")
			}
		} else {
			b.rush++
			if b.rush > 55 && b.rush < 200 {
				b.x -= 5
				if b.x < 40 {
					b.rush = 200
				}
			}
			if b.rush >= 200 {
				b.x += 3
				if b.x >= 392 {
					b.rush = 0
				}
			}
		}
	}
	touch := func(x, y, rx, ry float64) {
		for p := range g.pl {
			if g.up(p) && abs(g.pl[p].x-x) < rx && abs(g.pl[p].y-y) < ry {
				g.hurt(p)
			}
		}
	}
	touch(b.x, b.y, 28, 17)
	for k := 12; k < len(b.trail); k += 12 {
		touch(b.trail[k][0], b.trail[k][1], 13, 12)
	}
}

func (g *kiteGame) stepShots() {
	for i := range g.sh {
		s := &g.sh[i]
		if s.dead {
			continue
		}
		s.x += s.vx
		s.y += s.vy
		if s.x < -10 || s.x > W+10 || s.y < 20 || s.y > H+10 {
			s.dead = true
			continue
		}
		if s.own < 0 {
			r := 6.0
			if s.big {
				r = 8
			}
			for p := range g.pl {
				if g.up(p) && math.Hypot(g.pl[p].x-s.x, g.pl[p].y-s.y) < r {
					s.dead = true
					g.hurt(p)
				}
			}
			continue
		}
		for j := range g.en {
			if e := &g.en[j]; !e.dead && abs(e.x-s.x) < 11 && abs(e.y-s.y) < 10 {
				g.hit(e, s.dmg, s.own)
				s.dead = true
				break
			}
		}
		if b := g.boss; !s.dead && b != nil && b.dying == 0 {
			if abs(b.x-s.x) < 28 && abs(b.y-s.y) < 18 {
				g.hitBoss(s.dmg, s.own)
				s.dead = true
			}
			for k := 12; k < len(b.trail) && !s.dead; k += 12 { // โดนลำตัวหนอน แรงแค่ครึ่งเดียว
				if math.Hypot(b.trail[k][0]-s.x, b.trail[k][1]-s.y) < 11 {
					if g.st%2 == 0 {
						g.hitBoss(s.dmg, s.own)
					}
					s.dead = true
				}
			}
			if s.dead {
				g.fx.Burst(s.x, s.y, 2, 0.8, "wy")
			}
		}
	}
	k := 0
	for _, s := range g.sh {
		if !s.dead {
			g.sh[k] = s
			k++
		}
	}
	g.sh = g.sh[:k]
}

func (g *kiteGame) hurt(p int) {
	q := &g.pl[p]
	if q.inv > 0 || g.state != 1 {
		return
	}
	if q.shield > 0 {
		q.shield, q.inv = 0, 60
		play("clink")
		return
	}
	g.fx.Burst(q.x, q.y, 28, 2.4, [2]string{"rowy", "pmwc"}[p])
	g.shake = 12
	play("boom")
	q.lives--
	q.level = max(1, q.level-1)
	q.dead = 80
	if q.lives <= 0 {
		q.dead, q.out = 0, true
	}
}

func (g *kiteGame) stepItems() {
	for i := 0; i < len(g.it); i++ {
		it := &g.it[i]
		it.x -= 0.6
		it.t--
		took := it.x < -12
		for p := range g.pl {
			q := &g.pl[p]
			if took || !g.up(p) || abs(q.x-it.x) > 18 || abs(q.y-it.y) > 18 {
				continue
			}
			took = true
			msg := ""
			switch it.icon {
			case "i_star":
				q.level = min(4, q.level+1)
				msg = T("ยิงแรงขึ้น", "Better shots")
			case "i_shield":
				q.shield = 900
				msg = T("เกราะ", "Shield")
			case "i_string":
				g.gauge = 100
				msg = T("สายป่านเต็ม", "String refilled")
			case "i_heart":
				q.lives++
				msg = T("ชีวิต +1", "Life +1")
			}
			q.score += 10
			g.fx.Pop(it.x, it.y-10, msg, cP[p])
			play("power")
		}
		if took {
			g.it = append(g.it[:i], g.it[i+1:]...)
			i--
		}
	}
}

// ---------- วาด ----------

var kiteSkies = [][4]uint32{
	{0x4fa9e6, 0x74c0ee, 0x9dd6f4, 0xc7e9f5},
	{0x5b3f8a, 0x9a5596, 0xdc7590, 0xf8ad84},
	{0x10142e, 0x1a2146, 0x27305f, 0x37437a},
}

func (g *kiteGame) Draw(c *Canvas) {
	sky := kiteSkies[min(g.stage, 2)]
	for i, s := range sky {
		c.Rect(0, float64(i)*56, W, H, rgb(s))
	}
	tm := float64(g.st + g.stage*999 + g.t)
	if g.stage == 2 {
		for i := 0; i < 46; i++ {
			x := math.Mod(float64(i*i*137%1511)-tm*0.15+99999*W, W)
			c.Rect(x, float64(i*i*i*31%191), 1, 1, rgb(0xcdd8ff))
		}
		c.Disc(400, 62, 18, rgb(0xfdf3cf))
	}
	if g.stage == 1 {
		c.Disc(120, 190, 30, rgb(0xffe0a3))
	}
	for i := 0; i < 9; i++ {
		x := W + 40 - math.Mod(float64(i*131)+tm*(0.35+float64(i%3)*0.2), W+90)
		y := 40 + float64(i*61%150)
		cl := alpha(cWhite, 0.32)
		if g.stage == 2 {
			cl = alpha(rgb(0x5f6fae), 0.35)
		}
		c.Disc(x, y, 9, cl)
		c.Disc(x+12, y-4, 12, cl)
		c.Disc(x+27, y, 9, cl)
	}
	land := [][2]uint32{{0x7fbf6a, 0x4f9a55}, {0x7b4a78, 0x4f3262}, {0x1f2b55, 0x141c3d}}[min(g.stage, 2)]
	for x := 0.0; x < W; x += 4 {
		u := x + tm*0.5
		c.Rect(x, 246-math.Sin(u/60)*9-math.Sin(u/23)*4, 4, 40, rgb(land[0]))
		u = x + tm*1.1
		c.Rect(x, 258-math.Sin(u/41)*5, 4, 30, rgb(land[1]))
	}
	if g.shake > 0 {
		c.ShX, c.ShY = float64(g.st%3-1), float64(g.st/2%3-1)
	}
	if g.str > 0 {
		a, b := &g.pl[0], &g.pl[1]
		c.Line(a.x, a.y+1, b.x, b.y+1, pal['m'])
		c.Line(a.x, a.y, b.x, b.y, cWhite)
		c.Line(a.x, a.y-1, b.x, b.y-1, pal['c'])
		for k := 0; k < 4; k++ {
			t := math.Mod(float64(g.st)/24+float64(k)/4, 1)
			c.Disc(a.x+(b.x-a.x)*t, a.y+(b.y-a.y)*t, 2, cGold)
		}
	}
	for i := range g.en {
		e := &g.en[i]
		n, f := map[byte]string{'m': "fly", 'd': "dragonfly", 't': "moth", 'b': "beetle", 'L': "lantern2"}[e.kind], e.flash > 0
		sy := 0.0
		if e.kind == 'm' && e.t/3%2 == 0 {
			n = "fly2"
		}
		if e.kind == 't' && e.t/8%2 == 0 {
			sy = 0.85
		}
		if e.kind == 'L' {
			c.Disc(e.x, e.y, 13, alpha(cGold, 0.25))
		}
		c.Spr(n, e.x, e.y, SprOp{Flip: e.kind != 'L', Flash: f, SY: sy})
	}
	if b := g.boss; b != nil && (b.dying == 0 || b.dying/3%2 == 0) {
		switch b.kind {
		case 0:
			c.Spr("queen", b.x, b.y, SprOp{Scale: 2, Flash: b.flash > 0, Ang: math.Sin(float64(b.t)/20) * 0.05})
		case 1:
			for k := len(b.trail)/12*12 - 12; k >= 12; k -= 12 {
				c.Spr("grubseg", b.trail[k][0], b.trail[k][1], SprOp{Scale: 1.6, Flash: b.flash > 0})
			}
			c.Spr("grubhead", b.x, b.y, SprOp{Scale: 2, Flash: b.flash > 0})
		case 2:
			j := 0.0
			if b.rush > 0 && b.rush < 55 {
				j = float64(b.t%3-1) * 2
				if b.t/6%2 == 0 {
					c.Rect(0, b.y-16, b.x-30, 32, alpha(pal['r'], 0.25))
				}
			}
			c.Spr("king", b.x+j, b.y, SprOp{Scale: 2, Flash: b.flash > 0})
		}
	}
	for _, it := range g.it {
		c.ItemIcon(it.icon, it.x, it.y, g.st)
	}
	for p := range g.pl {
		q := &g.pl[p]
		if !g.up(p) || (q.inv > 0 && q.inv/4%2 == 0) {
			continue
		}
		// หางว่าวพลิ้ว
		for k := 1; k < 9; k++ {
			t := float64(k)
			tx, ty := q.x-10-t*4, q.y+math.Sin(float64(g.st)/6-t*0.8)*t*0.8-q.tilt*t*5
			c.Rect(tx, ty, 4, 2, cP[p])
			if k%3 == 0 {
				c.Rect(tx, ty-2, 2, 6, cGold)
			}
		}
		c.Spr([2]string{"kite0", "kite1"}[p], q.x, q.y, SprOp{Ang: math.Pi/2 + q.tilt, Scale: 1.4})
		c.Hero(p, q.x-1, q.y+7, HeroPose{Face: 1, Air: true})
		if q.shield > 0 {
			for k := 0; k < 12; k++ {
				a := float64(k)*math.Pi/6 + float64(g.st)/12
				c.Rect(q.x+math.Cos(a)*17, q.y+math.Sin(a)*17, 2, 2, pal['c'])
			}
		}
	}
	for _, s := range g.sh {
		if s.own >= 0 {
			c.Rect(s.x-5, s.y-2, 10, 4, cInk)
			c.Rect(s.x-4, s.y-1, 8, 2, cP[s.own])
			c.Rect(s.x+1, s.y-1, 3, 2, cWhite)
			continue
		}
		r := 3.0
		if s.big {
			r = 5
		}
		c.Disc(s.x, s.y, r+1, cInk)
		c.Disc(s.x, s.y, r, pal['o'])
		c.Disc(s.x, s.y, r-1, pal['y'])
	}
	g.fx.Draw(c)
	c.ShX, c.ShY = 0, 0
	for p := range g.pl {
		q := &g.pl[p]
		s := fmt.Sprintf(T("ชีวิต %d   คะแนน %d", "Lives %d   Score %d"), q.lives, q.score)
		if q.out {
			s = T("หมดชีวิต", "Out of lives")
			if !g.race && g.pl[1-p].lives > 1 {
				s = T("กด A ยืมชีวิตเพื่อน", "Press A to borrow a life")
			}
		}
		hudHero(c, p, s)
	}
	c.Text(T("สายป่าน", "String"), 176, 14, 9, cWhite, alRight)
	c.Rect(180, 6, 122, 9, cInk)
	c.Rect(181, 7, 120, 7, rgb(0x3b3350))
	c.Rect(181, 7, 120*g.gauge/100, 7, pal['m'])
	c.Rect(181, 7, 120*g.gauge/100, 2, pal['c'])
	if b := g.boss; b != nil {
		nm := []string{T("ราชินียุง", "Mosquito Queen"), T("หนอนแก้วยักษ์", "Giant Caterpillar"), T("ด้วงเหล็ก", "Iron Beetle")}[b.kind]
		c.Text(nm, 240, 30, 10, cGold, alCenter)
		c.Rect(120, 34, 240, 7, cInk)
		c.Rect(121, 35, 238*math.Max(0, float64(b.hp))/float64(b.mx), 5, pal['r'])
	}
	switch g.state {
	case 0:
		nm := []string{T("ทุ่งลมว่าว", "Kite Wind Fields"), T("ชายทะเลยามเย็น", "Evening Shore"), T("คืนพายุแมลง", "Night of the Swarm")}[g.stage]
		banner(c, fmt.Sprintf(T("ด่าน %d  %s", "Stage %d  %s"), g.stage+1, nm), T("กด B ค้างเพื่อขึงสายป่านคมระหว่างว่าวสองตัว", "Hold B to stretch a cutting string between both kites"))
	case 2:
		banner(c, T("ผ่านด่าน!", "Stage clear!"), "")
	case 3:
		banner(c, T("ว่าวขาดหมดแล้ว", "Both kites are down"), "")
	}
}

func kiteLabel(c *Canvas, x, y float64, t int) {
	for i, s := range kiteSkies[1] {
		c.Rect(x, y+float64(i)*14, 84, 14, rgb(s))
	}
	c.Disc(x+64, y+42, 9, rgb(0xffe0a3))
	c.Rect(x, y+49, 84, 7, rgb(0x4f3262))
	d := math.Sin(float64(t)/18) * 2
	ax, ay, bx, by := x+26, y+15+d, x+34, y+39-d
	c.Line(ax, ay, bx, by, cWhite)
	c.Spr("kite0", ax, ay, SprOp{Ang: math.Pi / 2})
	c.Hero(0, ax, ay+7, HeroPose{Face: 1, Air: true})
	c.Spr("kite1", bx, by, SprOp{Ang: math.Pi / 2})
	c.Hero(1, bx, by+7, HeroPose{Face: 1, Air: true})
	c.Spr("dragonfly", x+70, y+14-d, SprOp{Flip: true})
	c.Spr("fly", x+68, y+32+d, SprOp{Flip: true})
	c.Rect(x+42+float64(t%18), ay, 6, 2, cGold)
}
