package main

import (
	"fmt"
	"math"
	"sort"
)

// ---------- ตุ๊กตุ๊กซิ่ง ----------
// เห็นทั้งสนามในจอเดียว ไม่ต้องแบ่งจอ มีคู่แข่งเสมอสี่คัน

const (
	rcTop  = 30.0
	rcH    = 240.0
	rcHalf = 21.0 // ครึ่งความกว้างถนน
	rcLaps = 5
	rcMax  = 2.15
)

// จุดคุมเส้นกลางถนน วนกลับมาจุดแรก เริ่มที่เส้นสตาร์ต
var rcTracks = []struct {
	name [2]string
	pt   [][2]float64
}{
	{[2]string{"รอบคันนา", "Paddy Loop"}, [][2]float64{{240, 38}, {330, 36}, {405, 50}, {440, 120}, {405, 192}, {325, 190}, {240, 150}, {155, 190}, {75, 192}, {40, 120}, {75, 50}, {150, 36}}},
	{[2]string{"เลียบคลอง", "Canal Bend"}, [][2]float64{{240, 204}, {165, 206}, {85, 202}, {42, 150}, {42, 75}, {90, 36}, {145, 56}, {178, 108}, {240, 128}, {300, 100}, {330, 50}, {385, 36}, {438, 76}, {438, 150}, {395, 202}, {315, 204}}},
	{[2]string{"ตลาดกลางคืน", "Night Market"}, [][2]float64{{250, 208}, {165, 210}, {80, 208}, {38, 165}, {36, 85}, {70, 36}, {122, 48}, {136, 104}, {172, 146}, {222, 132}, {238, 78}, {272, 38}, {330, 36}, {362, 80}, {400, 122}, {442, 160}, {410, 206}, {335, 208}}},
	{[2]string{"อ้อมเจดีย์", "Around the Stupa"}, [][2]float64{{240, 82}, {285, 72}, {325, 40}, {390, 36}, {442, 78}, {440, 160}, {395, 208}, {330, 198}, {288, 164}, {240, 158}, {192, 164}, {150, 198}, {85, 208}, {40, 160}, {38, 78}, {90, 36}, {155, 40}, {195, 72}}},
}

type rcTrack struct {
	p []([2]float64) // จุดห่างเท่าๆ กันราวสี่หน่วย
	a []float64      // ทิศของถนน
	k []float64      // ความโค้ง
}

var rcRoads []*rcTrack

func init() {
	for i := range rcTracks {
		rcRoads = append(rcRoads, rcBuild(i))
	}
}

// dist ระยะถึงเส้นกลางถนน และจุดที่ใกล้สุด
func (tr *rcTrack) dist(x, y float64) (float64, int) {
	bd, bi := 1e9, 0
	for i, p := range tr.p {
		if d := math.Hypot(p[0]-x, p[1]-y); d < bd {
			bd, bi = d, i
		}
	}
	return bd, bi
}

// rcBuild ลากเส้นโค้งผ่านจุดคุมแล้วแบ่งให้ระยะเท่ากัน
func rcBuild(n int) *rcTrack {
	c := rcTracks[n].pt
	m := len(c)
	var fine [][2]float64
	for i := range c {
		p0, p1, p2, p3 := c[(i+m-1)%m], c[i], c[(i+1)%m], c[(i+2)%m]
		for j := 0; j < 40; j++ {
			t := float64(j) / 40
			f := func(k int) float64 {
				return 0.5 * (2*p1[k] + (p2[k]-p0[k])*t + (2*p0[k]-5*p1[k]+4*p2[k]-p3[k])*t*t + (3*p1[k]-p0[k]-3*p2[k]+p3[k])*t*t*t)
			}
			fine = append(fine, [2]float64{f(0), f(1)})
		}
	}
	l := 0.0
	for i := range fine {
		b := fine[(i+1)%len(fine)]
		l += math.Hypot(b[0]-fine[i][0], b[1]-fine[i][1])
	}
	cnt := int(l / 4)
	step := l / float64(cnt)
	tr := &rcTrack{}
	acc, next := 0.0, 0.0
	for i := range fine {
		a, b := fine[i], fine[(i+1)%len(fine)]
		d := math.Hypot(b[0]-a[0], b[1]-a[1])
		for next < acc+d && len(tr.p) < cnt {
			t := (next - acc) / d
			tr.p = append(tr.p, [2]float64{a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t})
			next += step
		}
		acc += d
	}
	n2 := len(tr.p)
	for i := range tr.p {
		a, b := tr.p[(i+n2-1)%n2], tr.p[(i+1)%n2]
		tr.a = append(tr.a, math.Atan2(b[1]-a[1], b[0]-a[0]))
	}
	for i := range tr.p {
		tr.k = append(tr.k, angDiff(tr.a[(i+5)%n2], tr.a[(i+n2-5)%n2]))
	}
	return tr
}

// angDiff มุม a ลบ b ในช่วง -pi ถึง pi
func angDiff(a, b float64) float64 {
	return math.Remainder(a-b, 2*math.Pi)
}

type car struct {
	x, y, a, vx, vy float64
	idx, prog       int // จุดบนเส้นกลางที่ใกล้สุด และระยะสะสม
	lost            int
	off             bool
	spin, boost     int
	inv, shield     int
	item            byte // p พริก b เปลือกกล้วย s เกราะ
	roll            int  // กำลังสุ่มของ
	end             int  // เวลาที่เข้าเส้นชัย
	place           int
	pts             int
	won             int
	side            float64 // แนวที่เครื่องชอบวิ่ง
	bestLap, lapT   int
	skill           float64
}

type rcBox struct {
	idx  int
	x, y float64
	wait int
}

type rcPeel struct {
	x, y float64
	t    int
}

type raceGame struct {
	vs    bool
	alone bool
	tr    int
	road  *rcTrack
	c     [4]car
	box   []rcBox
	peel  []rcPeel
	skid  [][3]float64 // รอยยาง ใช้เฉพาะวาด
	state int          // 0 นับถอยหลัง 1 แข่ง 2 สรุปสนาม
	st, t int
	fin   int
	over  int
	r     RNG
	fx    Parts
	shake int
	done  *Result
}

func newRace(mode int, seed uint64) Game {
	g := &raceGame{vs: mode == 1, r: RNG{s: seed | 1}}
	g.fx.r = RNG{s: seed ^ 5}
	g.tr = startLevel(len(rcTracks))
	g.load()
	return g
}

func (g *raceGame) Alone() {
	g.alone = true
	g.load()
}

func (g *raceGame) human(i int) bool { return i == 0 || i == 1 && !g.alone }

func (g *raceGame) load() {
	g.road = rcRoads[g.tr]
	g.box, g.peel, g.skid = nil, nil, nil
	g.state, g.st, g.t, g.fin, g.over = 0, 0, 0, 0, 0
	n := len(g.road.p)
	// คนเริ่มแถวหน้าสลับกัน แมลงอยู่แถวหลัง
	slot := [4]int{g.tr % 2, 1 - g.tr%2, 2, 3}
	for i := range g.c {
		old := g.c[i]
		k := n - 7 - slot[i]*6
		off := 9.0
		if slot[i]%2 == 1 {
			off = -9
		}
		a := g.road.a[k]
		g.c[i] = car{x: g.road.p[k][0] - math.Sin(a)*off, y: g.road.p[k][1] + math.Cos(a)*off, a: a, idx: k, prog: k - n, pts: old.pts, won: old.won, bestLap: old.bestLap, side: float64(g.r.N(17) - 8), place: slot[i] + 1}
		g.c[i].skill = 0.93 + 0.015*float64(g.tr) + 0.02*float64(i%2)
		if g.alone {
			g.c[i].skill -= 0.02
		}
	}
	for j := 0; j < 4; j++ {
		k := (n*(2*j+1)/8 + n/20) % n
		for _, o := range []float64{-10, 10} {
			a := g.road.a[k]
			g.box = append(g.box, rcBox{idx: k, x: g.road.p[k][0] - math.Sin(a)*o, y: g.road.p[k][1] + math.Cos(a)*o})
		}
	}
}

func (g *raceGame) Step(in [2]Pad) {
	g.st++
	g.fx.Step()
	if g.shake > 0 {
		g.shake--
	}
	switch g.state {
	case 0:
		if g.st == 60 || g.st == 100 || g.st == 140 {
			play("count")
		}
		if g.st > 180 {
			g.state, g.st = 1, 0
			play("go")
		}
		return
	case 2:
		if g.st > 260 {
			if g.tr+1 >= len(rcTracks) {
				g.finish()
				return
			}
			g.tr++
			g.load()
		}
	}
	g.t++
	var pads [4]Pad
	for i := range g.c {
		switch {
		case g.c[i].end > 0 || g.state == 2: // เข้าเส้นแล้วขับชะลอเอง
			pads[i] = g.drive(i, 0.6, 2)
		case g.human(i):
			pads[i] = in[i]
		default:
			lead := float64(g.c[i].prog-g.front()) / float64(len(g.road.p))
			pads[i] = g.drive(i, g.c[i].skill-clamp(lead*0.3, -0.05, 0.16), 1)
		}
	}
	for i := range g.c {
		g.stepCar(i, pads[i])
	}
	g.bump()
	for i := range g.box {
		b := &g.box[i]
		if b.wait > 0 {
			b.wait--
			continue
		}
		for j := range g.c {
			if q := &g.c[j]; math.Hypot(q.x-b.x, q.y-b.y) < 12 && q.end == 0 {
				b.wait = 260
				if q.item == 0 && q.roll == 0 {
					q.roll = 40
				}
				play("glow")
				g.fx.Burst(b.x, b.y, 12, 1.6, "yowm")
				break
			}
		}
	}
	k := 0
	for _, p := range g.peel {
		p.t++
		hit := false
		for j := range g.c {
			if q := &g.c[j]; p.t > 25 && math.Hypot(q.x-p.x, q.y-p.y) < 9 && q.inv == 0 && q.spin == 0 {
				hit = true
				g.spinOut(j)
				break
			}
		}
		if !hit && p.t < 1500 {
			g.peel[k] = p
			k++
		}
	}
	g.peel = g.peel[:k]
	if g.state == 2 {
		return
	}
	// ใครอยู่ที่เท่าไร
	ord := g.order()
	for i, j := range ord {
		g.c[j].place = i + 1
	}
	if g.fin > 0 {
		g.over++
	}
	all := true
	for i := range g.c {
		if g.human(i) && g.c[i].end == 0 {
			all = false
		}
	}
	if all || g.over > 60*25 {
		g.state, g.st = 2, 0
		for i, j := range ord {
			g.c[j].pts += []int{5, 3, 2, 1}[i]
			if i == 0 {
				g.c[j].won++
			}
		}
		play("clear")
	}
}

// front ระยะของคนที่นำอยู่ ใช้ให้คู่แข่งเร่งหรือผ่อนตาม
func (g *raceGame) front() int {
	v := g.c[0].prog
	if !g.alone {
		v = max(v, g.c[1].prog)
	}
	return v
}

func (g *raceGame) order() []int {
	o := []int{0, 1, 2, 3}
	sort.SliceStable(o, func(a, b int) bool {
		p, q := &g.c[o[a]], &g.c[o[b]]
		if p.end > 0 || q.end > 0 {
			return p.end > 0 && (q.end == 0 || p.end < q.end)
		}
		return p.prog > q.prog
	})
	return o
}

func (g *raceGame) spinOut(i int) {
	q := &g.c[i]
	if q.shield > 0 {
		q.shield, q.inv = 0, 40
		play("clink")
		g.fx.Burst(q.x, q.y, 12, 1.6, "cwb")
		return
	}
	q.spin, q.inv, q.boost = 46, 110, 0
	play("hurt")
	g.fx.Burst(q.x, q.y, 10, 1.6, "ywo")
}

func (g *raceGame) stepCar(i int, in Pad) {
	q := &g.c[i]
	q.lapT++
	if q.inv > 0 {
		q.inv--
	}
	if q.shield > 0 {
		q.shield--
	}
	if q.roll > 0 {
		if q.roll--; q.roll == 0 {
			q.item = "ppbbs"[g.r.N(5)]
			if q.place == 1 && q.item == 'p' && g.r.N(2) == 0 {
				q.item = 'b'
			}
			play("power")
		}
	}
	cs, sn := math.Cos(q.a), math.Sin(q.a)
	fw, lat := q.vx*cs+q.vy*sn, -q.vx*sn+q.vy*cs
	top := rcMax
	if q.off {
		top = 0.95
	}
	if q.boost > 0 {
		q.boost--
		top = 3.1
		fw += 0.12
		g.fx.Burst(q.x-cs*9, q.y-sn*9, 1, 0.7, "roy")
	}
	if q.spin > 0 {
		q.spin--
		q.a += 0.34
		fw *= 0.94
		lat *= 0.94
	} else {
		gas := in.Held[kA] || in.Held[kUp]
		switch {
		case gas:
			fw += 0.055 * clamp(1.25-fw/top, 0, 1)
		case in.Held[kDown]:
			fw = math.Max(fw-0.09, -0.7)
		default:
			fw = approach(fw, 0, 0.018)
		}
		if gas && in.Held[kDown] {
			fw = math.Max(fw-0.05, 0)
		}
		q.a += in.X() * 0.062 * clamp(fw/1.1, -1, 1) * (1.12 - 0.12*fw/rcMax)
	}
	if fw > top {
		fw = approach(fw, top, 0.05)
	}
	grip := 0.17
	if q.off {
		grip = 0.1
	}
	lat *= 1 - grip
	cs, sn = math.Cos(q.a), math.Sin(q.a)
	// ความเร็วตามทิศใหม่ผสมของเดิม รถจึงไถลเล็กน้อยตอนเลี้ยว
	vx, vy := cs*fw-sn*lat, sn*fw+cs*lat
	q.vx, q.vy = q.vx+(vx-q.vx)*(0.35), q.vy+(vy-q.vy)*0.35
	q.x, q.y = q.x+q.vx, q.y+q.vy
	if q.x < 8 || q.x > W-8 {
		q.x, q.vx = clamp(q.x, 8, W-8), -q.vx*0.4
	}
	if q.y < 8 || q.y > rcH-8 {
		q.y, q.vy = clamp(q.y, 8, rcH-8), -q.vy*0.4
	}
	if slip := abs(-q.vx*sn + q.vy*cs); (slip > 0.5 || q.spin > 0) && g.t%2 == 0 {
		g.skid = append(g.skid, [3]float64{q.x - cs*5, q.y - sn*5, float64(g.t)})
		if len(g.skid) > 140 {
			g.skid = g.skid[1:]
		}
	}
	// หาจุดใกล้สุดเฉพาะแถวเดิม ตัดสนามจึงไม่ได้ระยะ
	n := len(g.road.p)
	bd, bi := 1e9, 0
	for k := -8; k <= 12; k++ {
		p := g.road.p[(q.idx+k+n)%n]
		if d := math.Hypot(p[0]-q.x, p[1]-q.y); d < bd {
			bd, bi = d, k
		}
	}
	lap := floorDiv(q.prog, n)
	q.idx, q.prog = (q.idx+bi+n)%n, q.prog+bi
	q.off = bd > rcHalf+2
	if now := floorDiv(q.prog, n); now > lap && q.end == 0 {
		if now > 0 && now > lap {
			if q.bestLap == 0 || q.lapT < q.bestLap {
				q.bestLap = q.lapT
			}
			if g.human(i) && now < rcLaps {
				play("bell")
				g.fx.Pop(q.x, q.y-14, fmt.Sprintf(T("รอบ %d/%d", "Lap %d/%d"), now+1, rcLaps), g.col(i))
			}
		}
		q.lapT = 0
		if now >= rcLaps {
			g.fin++
			q.end = g.t
			play("life")
			g.fx.Burst(q.x, q.y, 30, 2.4, "yowmc")
		}
	}
	if bd > 58 { // หลงออกไปไกล ยกกลับมาที่ถนน
		if q.lost++; q.lost > 70 {
			a := g.road.a[q.idx]
			q.x, q.y, q.a = g.road.p[q.idx][0], g.road.p[q.idx][1], a
			q.vx, q.vy, q.lost, q.inv = 0, 0, 0, 60
			g.fx.Burst(q.x, q.y, 14, 1.5, "wcy")
			play("revive")
		}
	} else {
		q.lost = 0
	}
	if in.Hit[kB] && q.item != 0 && q.spin == 0 && q.end == 0 {
		switch q.item {
		case 'p':
			q.boost = 62
			play("dash")
		case 'b':
			g.peel = append(g.peel, rcPeel{x: q.x - cs*13, y: q.y - sn*13})
			play("place")
		case 's':
			q.shield = 420
			play("power")
		}
		q.item = 0
	}
}

func floorDiv(a, b int) int {
	if a < 0 {
		return -((-a + b - 1) / b)
	}
	return a / b
}

// bump รถชนกันแล้วเด้งออก
func (g *raceGame) bump() {
	for i := range g.c {
		for j := i + 1; j < 4; j++ {
			a, b := &g.c[i], &g.c[j]
			dx, dy := b.x-a.x, b.y-a.y
			d := math.Hypot(dx, dy)
			if d >= 13 || d == 0 {
				continue
			}
			dx, dy = dx/d, dy/d
			k := (13 - d) / 2
			a.x, a.y, b.x, b.y = a.x-dx*k, a.y-dy*k, b.x+dx*k, b.y+dy*k
			rel := (b.vx-a.vx)*dx + (b.vy-a.vy)*dy
			if rel < 0 {
				a.vx, a.vy, b.vx, b.vy = a.vx+dx*rel*0.8, a.vy+dy*rel*0.8, b.vx-dx*rel*0.8, b.vy-dy*rel*0.8
				if rel < -0.6 {
					play("clink")
					g.fx.Burst((a.x+b.x)/2, (a.y+b.y)/2, 4, 1, "yw")
				}
				if a.shield > 0 && b.shield == 0 && b.inv == 0 { // เกราะชนใครคนนั้นหมุน
					g.spinOut(j)
				} else if b.shield > 0 && a.shield == 0 && a.inv == 0 {
					g.spinOut(i)
				}
			}
		}
	}
}

// drive คนขับที่เป็นเครื่อง sp คือสัดส่วนความเร็วสูงสุด
func (g *raceGame) drive(i int, sp float64, skill int) (p Pad) {
	q := &g.c[i]
	n := len(g.road.p)
	v := math.Hypot(q.vx, q.vy)
	k := (q.idx + 6 + int(v*3.4)) % n
	side := q.side
	for _, e := range g.peel { // หลบเปลือกกล้วย
		a := g.road.a[q.idx]
		dx, dy := e.x-q.x, e.y-q.y
		if f := dx*math.Cos(a) + dy*math.Sin(a); f > 0 && f < 60 {
			l := (e.x-g.road.p[q.idx][0])*-math.Sin(a) + (e.y-g.road.p[q.idx][1])*math.Cos(a)
			if abs(l-side) < 11 {
				side = l + 14
				if l > 0 {
					side = l - 14
				}
			}
		}
	}
	a := g.road.a[k]
	side = clamp(side-clamp(g.road.k[k]*-9, -9, 9), -13, 13) // ตัดเข้าโค้งใน
	tx, ty := g.road.p[k][0]-math.Sin(a)*side, g.road.p[k][1]+math.Cos(a)*side
	d := angDiff(math.Atan2(ty-q.y, tx-q.x), q.a)
	p.Held[kLeft], p.Held[kRight] = d < -0.05, d > 0.05
	p.Held[kA] = v < rcMax*sp || q.boost > 0
	if abs(d) > 0.75 && v > 1.2 {
		p.Held[kA], p.Held[kDown] = false, true
	}
	if q.item != 0 && g.t%40 == i*9 {
		switch q.item {
		case 'p':
			p.Hit[kB] = abs(g.road.k[k]) < 0.25 && abs(d) < 0.3 && !q.off
		case 'b':
			for j := range g.c {
				if b := q.prog - g.c[j].prog; j != i && b > 2 && b < 26 {
					p.Hit[kB] = true
				}
			}
			p.Hit[kB] = p.Hit[kB] || g.r.N(12) == 0 && skill > 0
		default:
			p.Hit[kB] = true
		}
	}
	return
}

func (g *raceGame) Bot(b *cpu) Pad { return g.think(b, 1) }

func (g *raceGame) think(b *cpu, p int) Pad {
	return g.drive(p, []float64{0.78, 0.9, 1.05}[b.skill], b.skill)
}

func (g *raceGame) finish() {
	c := &g.c
	r := &Result{Win: 3}
	switch {
	case g.vs:
		if c[0].pts > c[1].pts {
			r.Win = 0
		} else if c[1].pts > c[0].pts {
			r.Win = 1
		}
	case g.alone:
		r.Win = 2
		for i := 1; i < 4; i++ {
			if c[i].pts > c[0].pts {
				r.Win = -1
			}
		}
	default:
		r.Win = -1
		if c[0].pts+c[1].pts >= c[2].pts+c[3].pts {
			r.Win = 2
		}
		r.Lines = append(r.Lines, [3]string{T("ทีมแมลงได้ ", "Bug team scored ") + fmt.Sprint(c[2].pts+c[3].pts), "", ""})
	}
	sec := func(n int) string {
		if n == 0 {
			return "-"
		}
		return fmt.Sprintf("%.1f", float64(n)/60)
	}
	r.Lines = append(r.Lines,
		[3]string{T("แต้มรวม", "Points"), fmt.Sprint(c[0].pts), fmt.Sprint(c[1].pts)},
		[3]string{T("ชนะกี่สนาม", "Races won"), fmt.Sprint(c[0].won), fmt.Sprint(c[1].won)},
		[3]string{T("รอบเร็วสุด (วินาที)", "Best lap (sec)"), sec(c[0].bestLap), sec(c[1].bestLap)})
	g.done = r
}

func (g *raceGame) Done() *Result { return g.done }
