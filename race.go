package main

import (
	"fmt"
	"math"
)

// ---------- ตุ๊กตุ๊กซิ่ง ----------
// ถนนตรงเลื่อนเข้าหารถเอง คนเล่นแค่หลบ ทุกแถวมีช่องให้ผ่านเสมอ (g.safe)

const (
	rcY0   = 70.0 // ขอบบนของถนน
	rcLane = 40.0
	rcY1   = rcY0 + rcLane*4
	rcAir  = 34 // กระโดดนานกี่เฟรม
	rcRest = 40 // พักหลังลงพื้นก่อนกระโดดได้อีก
	rcGoal = 3  // แข่งกันชนะกี่เส้นทาง
)

var rcRoads = []struct {
	name    [2]string
	v, gap  float64 // ความเร็ว และระยะห่างระหว่างแถว
	two     int     // โอกาสที่แถวจะขวางสองช่อง (เต็มสิบ)
	traffic bool
	kwai    bool
}{
	{[2]string{"ถนนกลางทุ่ง", "Paddy Road"}, 1.9, 215, 0, false, false},
	{[2]string{"ถนนเลียบคลอง", "Canal Road"}, 2.15, 200, 3, false, true},
	{[2]string{"ถนนตลาดนัด", "Market Street"}, 2.35, 190, 4, true, false},
	{[2]string{"ถนนป่าไผ่", "Bamboo Road"}, 2.55, 182, 5, true, true},
	{[2]string{"ถนนงานวัด", "Night Fair Road"}, 2.75, 176, 6, true, true},
	{[2]string{"ทางกลับบ้าน", "The Road Home"}, 2.95, 172, 7, true, true},
}

func laneY(l int) float64 { return rcY0 + rcLane*(float64(l)+0.5) }

type car struct {
	x, y, tilt  float64
	hp          int
	out         bool
	air, rest   int
	spin, inv   int
	turbo       int
	shield      bool
	horn        int     // เวลาพักแตร
	push        float64 // ระยะที่ยังต้องขยับหน้าหลัง ใช้ตอนแข่งกัน
	end         int
	score, star int
	hits, won   int
}

// rcObs ของบนถนน kind: c กรวย k ลัง r หิน p เปลือกกล้วย w แผงกั้นสองช่อง t รถแมลง T รถสองแถว b ควาย
type rcObs struct {
	kind   byte
	x, y   float64
	v      float64 // วิ่งไปทางเดียวกับเราเร็วเท่าไร
	vy     float64
	ty     float64 // รถเปลี่ยนเลนไปที่ไหน
	look   int
	run    int // ควายตกใจ
	gone   bool
	hw, hh float64
}

// rcItem ของที่เก็บได้ s ดาว h หัวใจ p พริก g เกราะ
type rcItem struct {
	kind byte
	x, y float64
	gone bool
}

type raceGame struct {
	vs, alone bool
	road      int
	turn      int // แข่งกันไปกี่เส้นทางแล้ว
	c         [2]car
	ob        []rcObs
	it        []rcItem
	d, v      float64 // ระยะที่ไปแล้ว และความเร็วตอนนี้
	long      float64
	next      float64
	safe      int
	sec       byte // ช่วงถนน 0 พัก o ของขวาง t รถ b ควาย
	left      int
	secs      int
	half      bool
	state     int // 0 เตรียม 1 วิ่ง 2 ถึงแล้ว 3 รถพังหมด
	st, t     int
	last      int // ใครชนะเส้นทางล่าสุด
	retry     int
	r         RNG
	fx        Parts
	shake     int
	done      *Result
}

func newRace(mode int, seed uint64) Game {
	g := &raceGame{vs: mode == 1, retry: 3, r: RNG{s: seed | 1}}
	g.fx.r = RNG{s: seed ^ 5}
	g.road = startLevel(len(rcRoads))
	g.load()
	return g
}

func (g *raceGame) Alone() {
	g.alone = true
	g.load()
}

func (g *raceGame) maxHP() int {
	if g.alone {
		return 5
	}
	return 4
}

func (g *raceGame) load() {
	g.ob, g.it = nil, nil
	g.d, g.v, g.half = 0, 0, false
	g.state, g.st, g.t = 0, 0, 0
	g.sec, g.left, g.secs = 0, 0, 0
	g.next, g.safe = 140, 1+g.r.N(2)
	g.long = rcRoads[g.road].v * 60 * 42
	if g.vs {
		g.long = rcRoads[g.road].v * 60 * 32
	}
	for p := range g.c {
		q := &g.c[p]
		*q = car{x: 60, y: laneY(1 + p), hp: g.maxHP(), score: q.score, star: q.star, hits: q.hits, won: q.won}
		q.out = g.alone && p == 1
	}
}

func (g *raceGame) up(p int) bool { return !g.c[p].out }

// ---------- วางของบนถนน ----------

func (g *raceGame) add(kind byte, y float64) *rcObs {
	o := rcObs{kind: kind, x: W + 40, y: y, ty: y, look: g.r.N(1000)}
	switch kind {
	case 'c':
		o.hw, o.hh = 5, 5
	case 'k':
		o.hw, o.hh = 8, 8
	case 'r':
		o.hw, o.hh = 9, 7
	case 'p':
		o.hw, o.hh = 6, 5
	case 'w':
		o.hw, o.hh = 4, 34
	case 't':
		o.hw, o.hh = 14, 8
	case 'T':
		o.hw, o.hh = 25, 10
	case 'b':
		o.hw, o.hh = 7, 13
	}
	g.ob = append(g.ob, o)
	return &g.ob[len(g.ob)-1]
}

func (g *raceGame) spawn() {
	rd := rcRoads[g.road]
	if g.left <= 0 { // ขึ้นช่วงใหม่ สลับช่วงพักกับช่วงหลบ
		if g.sec != 0 {
			g.sec, g.left = 0, 1
		} else {
			g.secs++
			g.sec, g.left = 'o', 3+min(3, g.road)
			switch {
			case rd.traffic && g.secs%3 == 2:
				g.sec, g.left = 't', 3+min(2, g.road/2)
			case rd.kwai && g.secs%3 == 0:
				g.sec, g.left = 'b', 1
			}
		}
	}
	g.left--
	gap := rd.gap * (1.12 - 0.17*g.d/g.long) // ท้ายทางถี่ขึ้นนิดเดียว
	if g.r.N(10) < 6 {
		g.safe += 1 - 2*g.r.N(2)
		if g.safe < 0 || g.safe > 3 {
			g.safe = clampi(g.safe, 1, 2)
		}
	}
	n := 1
	if g.r.N(10) < rd.two {
		n = 2
	}
	var ln []int // ช่องที่จะมีของ ไม่ใช่ช่องที่เว้นไว้
	for len(ln) < n {
		l := g.r.N(4)
		if l != g.safe && (len(ln) == 0 || ln[0] != l) {
			ln = append(ln, l)
		}
	}
	switch g.sec {
	case 0:
		for i := 0; i < 6; i++ {
			y := laneY(g.safe) + math.Sin(float64(i)/5*math.Pi)*14
			g.it = append(g.it, rcItem{kind: 's', x: W + 40 + float64(i)*17, y: y})
		}
		if g.secs > 0 && g.secs%2 == 1 || g.road > 1 {
			k := "pg"[g.r.N(2)]
			if !g.vs && (g.up(0) && g.c[0].hp < g.maxHP()-1 || g.up(1) && g.c[1].hp < g.maxHP()-1) {
				k = 'h'
			}
			g.it = append(g.it, rcItem{kind: k, x: W + 165, y: laneY(g.r.N(4))})
		}
		g.next += gap * 1.15
	case 'o':
		if n == 2 && abs(float64(ln[0]-ln[1])) == 1 && g.r.N(2) == 0 {
			g.add('w', (laneY(ln[0])+laneY(ln[1]))/2)
		} else {
			for _, l := range ln {
				k := "ccckkrp"[g.r.N(7)]
				if k == 'c' { // กรวยมาเป็นคู่ เห็นชัดกว่า
					g.add('c', laneY(l)-9)
					g.add('c', laneY(l)+9)
					continue
				}
				g.add(k, laneY(l)+float64(g.r.N(9)-4))
			}
		}
		if g.r.N(3) == 0 {
			for i := 0; i < 3; i++ {
				g.it = append(g.it, rcItem{kind: 's', x: W + 24 + float64(i)*16, y: laneY(g.safe)})
			}
		}
		g.next += gap
	case 't':
		slow := 0.36 * rd.v
		k := rd.v / (rd.v - slow)
		if g.road < 4 {
			ln = ln[:1]
		}
		for i, l := range ln {
			kind := byte('t')
			if i == 0 && g.r.N(3) == 0 {
				kind = 'T'
			}
			g.add(kind, laneY(l)).v = slow
		}
		g.next += gap * 1.1 * k
		if g.left == 0 { // รอให้รถพ้นจอก่อน ของที่จอดอยู่จะได้ไม่ซ้อนรถ
			g.next += (W + 90) * (k - 1)
		}
	case 'b':
		o := g.add('b', rcY0-22)
		o.vy = 0.42 + 0.03*float64(g.road)
		if g.r.N(2) == 0 {
			o.y, o.vy = rcY1+22, -o.vy
		}
		g.next += gap * 1.25
	}
}

func clampi(v, a, b int) int { return max(a, min(b, v)) }

// ---------- กติกา ----------

func (g *raceGame) Step(in [2]Pad) {
	g.st++
	g.fx.Step()
	if g.shake > 0 {
		g.shake--
	}
	rd := rcRoads[g.road]
	want := 0.0
	switch g.state {
	case 0:
		if g.st == 50 || g.st == 90 || g.st == 130 {
			play("count")
		}
		if g.st > 170 {
			g.state, g.st = 1, 0
			play("go")
		}
	case 1:
		g.t++
		want = rd.v * (0.93 + 0.1*g.d/g.long)
	case 2:
		want = rd.v * 0.7
		if g.st > 200 {
			g.nextRoad()
			return
		}
	case 3:
		if g.st > 130 {
			if g.retry > 0 {
				g.retry--
				g.load()
			} else {
				g.finish(-1)
			}
			return
		}
	}
	g.v = approach(g.v, want, 0.03)
	g.d += g.v
	if g.state == 1 && g.d >= g.next && g.d < g.long-W-60 {
		g.spawn()
	}
	if !g.half && g.d > g.long/2 && g.state == 1 {
		g.half = true
		if !g.vs {
			g.rejoin()
		}
	}
	for p := range g.c {
		g.stepCar(p, in[p])
	}
	if a, b := &g.c[0], &g.c[1]; g.up(0) && g.up(1) && a.air == 0 && b.air == 0 && abs(a.x-b.x) < 26 && abs(a.y-b.y) < 13 {
		s := 0.5 // เบียดกันแล้วเด้งออกเบาๆ ไม่เสียหัวใจ
		if a.y > b.y {
			s = -0.5
		}
		a.y, b.y = clamp(a.y-s, rcY0+8, rcY1-8), clamp(b.y+s, rcY0+8, rcY1-8)
	}
	g.stepRoad()
	if g.state != 1 {
		return
	}
	if !g.vs {
		switch {
		case !g.up(0) && !g.up(1):
			g.state, g.st = 3, 0
			play("over")
		case g.lineX() < 44:
			for p := range g.c {
				if q := &g.c[p]; g.up(p) {
					q.score += 200 + q.hp*50
				}
			}
			g.state, g.st = 2, 0
			play("clear")
		}
		return
	}
	g.last = -1
	for p := range g.c {
		if q := &g.c[p]; g.lineX() < q.x {
			q.end = g.t
			if g.last < 0 || q.x > g.c[g.last].x || q.x == g.c[g.last].x && q.star > g.c[g.last].star {
				g.last = p
			}
		}
	}
	if g.last >= 0 {
		if a, b := g.c[0], g.c[1]; a.x == b.x && a.star == b.star { // เสมอกันสนิท ไม่มีใครได้
			g.last = 2
		} else {
			g.c[g.last].won++
		}
		g.state, g.st = 2, 0
		play("clear")
	}
}

// lineX เส้นชัยอยู่ตรงไหนของจอ
func (g *raceGame) lineX() float64 { return g.long - g.d + 90 }

// rejoin ครึ่งทางได้หัวใจคืน คนที่รถพังกลับมาขับต่อ
func (g *raceGame) rejoin() {
	for p := range g.c {
		q := &g.c[p]
		if g.alone && p == 1 {
			continue
		}
		if q.out {
			q.out, q.hp, q.x, q.y, q.inv, q.spin, q.air, q.rest = false, 2, 60, laneY(g.safe), 150, 0, 0, 0
		} else {
			q.hp = min(g.maxHP(), q.hp+1)
		}
	}
	g.fx.Pop(W/2, 60, T("ครึ่งทางแล้ว", "Halfway"), cGold)
	play("revive")
}

func (g *raceGame) nextRoad() {
	if g.vs {
		g.turn++
		if g.c[0].won >= rcGoal || g.c[1].won >= rcGoal || g.turn >= 7 {
			w := 3
			if g.c[0].won != g.c[1].won {
				w = 0
				if g.c[1].won > g.c[0].won {
					w = 1
				}
			}
			g.finish(w)
			return
		}
		g.road = (g.road + 1) % len(rcRoads)
		g.load()
		return
	}
	if g.road++; g.road >= len(rcRoads) {
		g.road--
		g.finish(2)
		return
	}
	g.load()
}

func (g *raceGame) stepCar(p int, in Pad) {
	q := &g.c[p]
	if q.out {
		return
	}
	for _, n := range []*int{&q.inv, &q.rest, &q.turbo, &q.horn, &q.spin} {
		if *n > 0 {
			*n--
		}
	}
	if q.air > 0 {
		if q.air--; q.air == 0 {
			q.rest = rcRest
			g.fx.Burst(q.x, q.y+5, 6, 0.8, "wl")
		}
	}
	if g.state == 0 {
		return
	}
	if g.state == 2 { // เข้าเส้นแล้วพุ่งต่อเอง
		q.x += 1.6
		q.tilt *= 0.9
		return
	}
	dx, dy := in.X(), 0.0
	if in.Held[kUp] {
		dy--
	}
	if in.Held[kDown] {
		dy++
	}
	sp := 2.3
	if q.spin > 0 {
		sp = 0.8
	}
	q.y = clamp(q.y+dy*sp, rcY0+8, rcY1-8)
	q.tilt += (dy*0.2 - q.tilt) * 0.25
	if g.vs { // แข่งกัน ขับสะอาดจะค่อยๆ นำ คนตามหลังมากได้ลมช่วย
		o := &g.c[1-p]
		if q.push != 0 {
			s := clamp(q.push, -1.6, 0.8)
			q.push -= s
			q.x += s
		} else if q.spin == 0 {
			q.x += 0.035
			if o.x-q.x > 90 {
				q.x += 0.05
			}
		}
		q.x = clamp(q.x, 40, 330)
	} else {
		q.x = clamp(q.x+dx*1.5, 46, 260)
	}
	if in.Hit[kA] && q.air == 0 && q.rest == 0 && q.spin == 0 {
		q.air = rcAir
		play("jump")
	}
	if in.Hit[kB] && q.horn == 0 {
		g.honk(p)
	}
	if q.turbo > 0 && g.st%2 == 0 {
		g.fx.Burst(q.x-16, q.y, 1, 0.8, "roy")
	}
}

// honk บีบแตร รถข้างหน้าหลบให้ ควายวิ่งหนี
func (g *raceGame) honk(p int) {
	q := &g.c[p]
	q.horn = 100
	play("horn")
	for i := range g.ob {
		o := &g.ob[i]
		if o.x < q.x || o.x > q.x+230 {
			continue
		}
		switch o.kind {
		case 't', 'T':
			if abs(o.y-q.y) > 24 || o.ty != o.y {
				continue
			}
			l := int((o.y - rcY0) / rcLane)
			for _, k := range []int{l + 1, l - 1} {
				free := k >= 0 && k < 4
				for j := range g.ob {
					if v := &g.ob[j]; j != i && abs(v.x-o.x) < 70 && free && abs(v.ty-laneY(k)) < 24 {
						free = false
					}
				}
				if m := &g.c[1-p]; free && g.up(1-p) && abs(m.y-laneY(k)) < 24 { // ไม่ไล่ไปขวางเพื่อน
					free = false
				}
				if free {
					o.ty = laneY(k)
					break
				}
			}
		case 'b':
			o.run = 60
		}
	}
}

func (g *raceGame) hit(p int, o *rcObs) {
	q := &g.c[p]
	if q.turbo > 0 || q.shield {
		if q.turbo == 0 {
			q.shield, q.inv = false, 60
		}
		play("crack")
		g.fx.Burst(o.x, o.y, 14, 2, "yowg")
		if o.kind == 'b' {
			o.run = 60
			q.inv = max(q.inv, 40)
			return
		}
		o.gone = true
		q.score += 20
		return
	}
	q.spin, q.inv, q.air = 40, 130, 0
	q.hits++
	g.shake = 8
	play("hurt")
	g.fx.Burst(q.x+8, q.y, 14, 1.8, "ywor")
	if o.kind != 'b' && o.kind != 't' && o.kind != 'T' {
		o.gone = true
	}
	if g.vs {
		q.push = -48
		return
	}
	if q.hp--; q.hp <= 0 {
		q.out = true
		play("boom")
		g.fx.Burst(q.x, q.y, 34, 2.6, "yorwg")
		if o := &g.c[1-p]; !o.out && !g.half {
			g.fx.Pop(q.x, q.y-16, T("รอที่ครึ่งทาง", "Back at halfway"), cP[p])
		}
	}
}

// stepRoad ของบนถนนเลื่อนเข้ามา แล้วดูว่าใครชนหรือเก็บอะไร
func (g *raceGame) stepRoad() {
	for i := range g.ob {
		o := &g.ob[i]
		o.x -= g.v - o.v*g.v/rcRoads[g.road].v
		if o.kind == 'b' {
			s := 1.0
			if o.run > 0 {
				o.run--
				s = 3.2
			}
			if g.state != 0 {
				o.y += o.vy * s
			}
			o.ty = o.y
		} else if o.y != o.ty {
			o.y += clamp(o.ty-o.y, -1.3, 1.3)
		}
		if g.state != 1 || o.gone {
			continue
		}
		low := o.kind != 't' && o.kind != 'T' && o.kind != 'b' // ของเตี้ย กระโดดข้ามได้
		for p := range g.c {
			q := &g.c[p]
			if q.out || q.inv > 0 && q.turbo == 0 || low && q.air > 0 || o.gone {
				continue
			}
			if abs(o.x-q.x) < o.hw+11 && abs(o.y-q.y) < o.hh+6 {
				g.hit(p, o)
			}
		}
	}
	k := 0
	for _, o := range g.ob {
		if !o.gone && o.x > -50 && o.y > 20 && o.y < H+30 {
			g.ob[k] = o
			k++
		}
	}
	g.ob = g.ob[:k]
	k = 0
	for _, e := range g.it {
		e.x -= g.v
		for p := range g.c {
			if q := &g.c[p]; !q.out && !e.gone && g.state == 1 && abs(e.x-q.x) < 19 && abs(e.y-q.y) < 15 {
				e.gone = true
				g.take(p, e)
			}
		}
		if !e.gone && e.x > -20 {
			g.it[k] = e
			k++
		}
	}
	g.it = g.it[:k]
}

func (g *raceGame) take(p int, e rcItem) {
	q := &g.c[p]
	g.fx.Burst(e.x, e.y, 6, 1.2, "yw")
	switch e.kind {
	case 's':
		q.star++
		q.score += 10
		if g.vs {
			q.push += 0.8 // เก็บดาวได้ขยับนำนิดหน่อย
		}
		play("glow")
	case 'h':
		q.hp = min(g.maxHP(), q.hp+1)
		play("life")
		g.fx.Pop(q.x, q.y-16, T("หัวใจ +1", "+1 heart"), cP[p])
	case 'p':
		q.turbo = 200
		if g.vs {
			q.push = max(q.push, 0) + 34
		}
		play("dash")
		g.fx.Pop(q.x, q.y-16, T("พริกติดไฟ ชนได้เลย", "Chili power, smash!"), cGold)
	case 'g':
		q.shield = true
		play("power")
		g.fx.Pop(q.x, q.y-16, T("เกราะกันชน", "Shield"), pal['c'])
	}
}

// ---------- เครื่องขับ ----------

func (g *raceGame) Bot(b *cpu) Pad { return g.think(b, 1) }

func (g *raceGame) think(b *cpu, p int) Pad {
	return b.lag([]int{20, 10, 3}[b.skill], func() (h [kCount]bool) {
		q := &g.c[p]
		if g.state != 1 || q.out {
			return
		}
		see := []float64{75, 110, 150}[b.skill] // มองไปข้างหน้ากี่เฟรม
		best, by, soon := 1e9, q.y, 1e9
		for ty := rcY0 + 10; ty <= rcY1-10; ty += 10 {
			cost, first := abs(ty-q.y)*0.02, 1e9
			for i := range g.ob {
				o := &g.ob[i]
				cs := g.v - o.v*g.v/rcRoads[g.road].v
				if cs <= 0 {
					continue
				}
				in, out := (o.x-q.x-o.hw-13)/cs, (o.x-q.x+o.hw+13)/cs
				if out < 0 || in > see {
					continue
				}
				for t := math.Max(0, in); t <= out; t += 3 {
					oy := o.ty
					if o.kind == 'b' {
						oy = o.y + o.vy*t
					}
					if abs(approach(q.y, ty, 2.2*t)-oy) < o.hh+9 {
						cost += 90 / (t + 12)
						first = math.Min(first, t)
						break
					}
				}
			}
			for _, e := range g.it {
				if t := (e.x - q.x) / math.Max(g.v, 1); t > 0 && t < 80 && abs(e.y-ty) < 12 {
					w := 0.12
					if e.kind != 's' {
						w = 0.8
					}
					cost -= w
				}
			}
			if m := &g.c[1-p]; !m.out && abs(m.x-q.x) < 34 && abs(m.y-ty) < 18 {
				cost += 0.7
			}
			if cost < best {
				best, by, soon = cost, ty, first
			}
		}
		h[kUp], h[kDown] = by < q.y-3, by > q.y+3
		h[kA] = soon < 12
		h[kB] = b.skill > 0 && soon < 60 && q.horn == 0
		return
	})
}

func (g *raceGame) finish(w int) {
	a, b := &g.c[0], &g.c[1]
	r := &Result{Win: w}
	if g.vs {
		r.Lines = append(r.Lines, [3]string{T("ชนะกี่เส้นทาง", "Roads won"), fmt.Sprint(a.won), fmt.Sprint(b.won)})
	} else {
		r.BestID, r.Score = "race", a.score+b.score
		r.Lines = append(r.Lines, [3]string{T("คะแนน", "Score"), fmt.Sprint(a.score), fmt.Sprint(b.score)})
	}
	r.Lines = append(r.Lines,
		[3]string{T("ดาว", "Stars"), fmt.Sprint(a.star), fmt.Sprint(b.star)},
		[3]string{T("ชนกี่ครั้ง", "Crashes"), fmt.Sprint(a.hits), fmt.Sprint(b.hits)})
	g.done = r
}

func (g *raceGame) Done() *Result { return g.done }
