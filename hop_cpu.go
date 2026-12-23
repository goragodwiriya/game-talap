package main

import (
	"container/heap"
	"math"
)

// ---------- เครื่องในเกมกระโดด ----------
// โหมดช่วยกัน: เดินตามรอยเท้าของคนเล่น  โหมดแข่ง: เดินตามเส้นทางของด่าน (hop_route.go)
// การกระโดดแต่ละช่วงได้จากการลองคำนวณล่วงหน้าด้วยฟิสิกส์จริงของเกม แล้วกดปุ่มตามนั้น

type hopCPU struct {
	lv    int  // ด่านที่ข้อมูลข้างล่างเป็นของมัน +1
	lead  bool // เดินนำตามเส้นทางของด่าน ไม่ใช่เดินตามเพื่อน
	trail [][2]float64
	wp    int
	plan  []hopStep
	k     int // เฟรมในก้าวปัจจุบัน
	rest  int
	stuck int
	idle  int
	find  *hopFind
	want  hopStep // จุดที่ควรอยู่เมื่อจบก้าวล่าสุด
	on    bool
	ready []hopStep // แผนที่คิดเสร็จแล้ว รอเวลาเริ่ม
}

type hopStep struct {
	act  int
	x, y float64 // ตำแหน่งที่คาดไว้เมื่อจบก้าว
}

// ทิศ, กดกระโดดค้าง, พุ่ง
var hopActs = [6][3]int{{1, 0, 0}, {1, 1, 0}, {-1, 0, 0}, {-1, 1, 0}, {0, 0, 0}, {1, 0, 1}}

const (
	hopTick  = 6
	hopThink = 30
)

type hopNode struct {
	q    hopP
	par  int
	act  int
	n    int
	held bool
	cost float64
}

type hopHeap struct {
	ix []int
	ns []hopNode
}

func (h *hopHeap) Len() int           { return len(h.ix) }
func (h *hopHeap) Less(i, j int) bool { return h.ns[h.ix[i]].cost < h.ns[h.ix[j]].cost }
func (h *hopHeap) Swap(i, j int)      { h.ix[i], h.ix[j] = h.ix[j], h.ix[i] }
func (h *hopHeap) Push(x any)         { h.ix = append(h.ix, x.(int)) }
func (h *hopHeap) Pop() any {
	n := len(h.ix) - 1
	v := h.ix[n]
	h.ix = h.ix[:n]
	return v
}

func hopPad(a int, first, held bool) (p Pad) {
	v := hopActs[a]
	p.Held[kLeft], p.Held[kRight] = v[0] < 0, v[0] > 0
	p.Held[kA] = v[1] == 1
	p.Hit[kA] = v[1] == 1 && first && !held
	p.Held[kB] = v[2] == 1 && first
	p.Hit[kB] = p.Held[kB]
	return
}

// risky ตำแหน่งนี้ในอีก n เฟรมจะเจ็บไหม
func (g *hopGame) risky(q *hopP, n int) bool {
	if q.y > hpH*hpS-2 {
		return true
	}
	if q.ground { // ไม้ผุที่จะหักก่อนไปถึง
		if v := g.crumb[[2]int{int(q.x / hpS), int(q.y / hpS)}]; v > 0 && v <= n+2 {
			return true
		}
	}
	for ty := int((q.y - 13) / hpS); ty <= int((q.y-1)/hpS); ty++ {
		for tx := int((q.x - 9) / hpS); tx <= int((q.x+9)/hpS); tx++ {
			if ty >= 0 && g.tile(tx, ty) == '^' && q.y > float64(ty)*hpS+7 {
				return true
			}
		}
	}
	for i := range g.en {
		e := &g.en[i]
		if e.dead || abs(e.x-q.x) > 90 {
			continue
		}
		ex, ey := e.x, e.y
		switch e.kind {
		case 's':
			ex += e.vx * float64(n)
		case 'f':
			a := float64(e.t+n) / 40
			ex, ey = e.ox+math.Sin(a)*34, e.oy+math.Sin(a*2.3)*20
		}
		if abs(q.x-ex) > 14 || q.y < ey-14 || q.y-14 > ey {
			continue
		}
		if q.dash > 0 || q.vy > 0 && q.y < ey-4 { // เหยียบหรือพุ่งใส่ได้
			continue
		}
		return true
	}
	return false
}

type hopKey struct{ x, y, vx, vy, f int16 }

// hopFind การค้นหาทางที่ทำค้างข้ามเฟรมได้ จะได้ไม่กระตุก
type hopFind struct {
	h      hopHeap
	seen   map[hopKey]bool
	tx, ty float64
	n      int
	t0     int // เวลาที่จะเริ่มทำตามแผน
}

func newFind(t0 int, q hopP, held bool, tx, ty float64) *hopFind {
	return &hopFind{h: hopHeap{ns: []hopNode{{q: q, par: -1, held: held}}, ix: []int{0}}, seen: map[hopKey]bool{}, tx: tx, ty: ty, t0: t0}
}

// run ค้นต่ออีก budget ก้าว คืนลำดับปุ่มที่พาไปถึงเป้า และ true ถ้าไม่มีทางเหลือให้ลองแล้ว
func (f *hopFind) run(g *hopGame, budget int) ([]hopStep, bool) {
	h := &f.h
	for ; budget > 0 && len(h.ix) > 0; budget-- {
		f.n++
		at := heap.Pop(h).(int)
		cur := h.ns[at]
		for a := range hopActs {
			q := cur.q
			if hopActs[a][2] == 1 && (q.dcool > 0 || q.dash > 0) {
				continue
			}
			ok := true
			for i := 0; i < hopTick && ok; i++ {
				n := cur.n*hopTick + i + 1
				g.move(&q, hopPad(a, i == 0, cur.held), nil, f.t0+n)
				ok = !g.risky(&q, f.t0+n-g.t)
			}
			if !ok {
				continue
			}
			fl := int16(0)
			if q.ground {
				fl = 1
			}
			if q.dcool > 0 {
				fl += 2
			}
			if hopActs[a][1] == 1 {
				fl += 4
			}
			kk := hopKey{int16(q.x / 5), int16(q.y / 5), int16(q.vx * 1.5), int16(q.vy), fl}
			if f.seen[kk] {
				continue
			}
			f.seen[kk] = true
			d := abs(q.x-f.tx) + abs(q.y-f.ty)*0.8
			h.ns = append(h.ns, hopNode{q: q, par: at, act: a, n: cur.n + 1, held: hopActs[a][1] == 1, cost: d + float64(cur.n+1)*5})
			if q.ground && abs(q.x-f.tx) < 13 && abs(q.y-f.ty) < 5 {
				var out []hopStep
				for i := len(h.ns) - 1; h.ns[i].par >= 0; i = h.ns[i].par {
					out = append([]hopStep{{h.ns[i].act, h.ns[i].q.x, h.ns[i].q.y}}, out...)
				}
				return out, true
			}
			heap.Push(h, len(h.ns)-1)
		}
	}
	return nil, len(h.ix) == 0
}

func (g *hopGame) Bot(b *cpu) Pad {
	c := &b.hop
	q, m := &g.pl[1], &g.pl[0]
	if c.lv != g.lv+1 {
		*c = hopCPU{lv: g.lv + 1, lead: g.race}
		if c.lead {
			c.trail = hopRoutes[g.lv]
		}
	}
	if g.state != 1 || q.out || q.done || q.dead > 0 {
		c.plan, c.find, c.ready = nil, nil, nil
		return b.pad([kCount]bool{})
	}
	if !c.lead && !m.out && m.dead == 0 && m.ground { // จำรอยเท้าคนเล่น
		n := len(c.trail)
		if n == 0 || abs(c.trail[n-1][0]-m.x)+abs(c.trail[n-1][1]-m.y) > 20 {
			c.trail = append(c.trail, [2]float64{m.x, m.y})
		}
	}
	h := g.botKeys(b, c, q, m)
	return b.pad(h)
}

func (g *hopGame) botKeys(b *cpu, c *hopCPU, q, m *hopP) (h [kCount]bool) {
	// กำลังทำตามแผน ถ้าของจริงคลาดจากที่คำนวณไว้ให้คิดใหม่
	if c.k == 0 && c.on && abs(q.x-c.want.x)+abs(q.y-c.want.y) > 4 {
		c.plan = nil
	}
	c.on = false
	if len(c.plan) > 0 {
		s := c.plan[0]
		p := hopPad(s.act, c.k == 0, b.prev[kA])
		h = p.Held
		if hopActs[s.act][1] == 1 && c.k == 0 && !b.prev[kA] {
			h[kA] = true
		}
		if c.k++; c.k < hopTick {
			return
		}
		c.k = 0
		c.want, c.on = s, true
		c.plan = c.plan[1:]
		c.idle = 0
		return
	}
	c.k = 0
	if c.rest > 0 {
		c.rest--
		if q.ground {
			return
		}
	}
	if !q.ground {
		if w := c.wp; w < len(c.trail) && c.rest == 0 { // หลุดแผนกลางอากาศ คิดใหม่ทันที
			for _, i := range []int{w, w + 1, w - 1} {
				if i < 0 || i >= len(c.trail) || abs(c.trail[i][0]-q.x) > 110 {
					continue
				}
				if p, _ := newFind(g.t, *q, b.prev[kA], c.trail[i][0], c.trail[i][1]).run(g, 70); p != nil {
					c.plan = p
					return g.botKeys(b, c, q, m)
				}
			}
			c.rest = 3
		}
		// ลอยอยู่โดยไม่มีแผน ประคองให้ลงใกล้จุดปลอดภัย
		if q.x > q.safeX+4 {
			h[kLeft] = true
		} else if q.x < q.safeX-4 {
			h[kRight] = true
		}
		return
	}
	// ข้ามจุดที่ผ่านมาแล้ว
	for i := len(c.trail) - 1; i >= c.wp; i-- {
		if w := c.trail[i]; abs(w[0]-q.x) < 15 && abs(w[1]-q.y) < 6 {
			c.wp, c.stuck = i+1, 0
			break
		}
	}
	for c.wp < len(c.trail)-1 { // พื้นตรงนั้นหายไปแล้ว เช่นลังที่ถูกชนแตก
		w := c.trail[c.wp]
		x, y := int(w[0]/hpS), int(w[1]/hpS)
		if g.tile(int((w[0]-5)/hpS), y) != '.' || g.tile(int((w[0]+5)/hpS), y) != '.' || g.crumb[[2]int{x, y}] != 0 {
			break
		}
		c.wp++
	}
	// ลังขวางทาง พุ่งใส่
	if c.wp < len(c.trail) && c.find == nil {
		dir := sgn(c.trail[c.wp][0] - q.x)
		look := abs(c.trail[c.wp][0]-q.x) + 20
		if c.stuck == 0 {
			look = math.Min(look, 60)
		}
		for d := 8.0; d < look; d += 8 {
			hi, lo := g.tile(int((q.x+dir*d)/hpS), int((q.y-11)/hpS)), g.tile(int((q.x+dir*d)/hpS), int((q.y-3)/hpS))
			if hi == '#' || lo == '#' || lo == '^' {
				break
			}
			if hi != 'X' && lo != 'X' {
				continue
			}
			h[kRight], h[kLeft] = dir > 0, dir < 0
			h[kB] = d < 30 && q.dcool == 0 && !b.prev[kB]
			return
		}
	}
	if c.find == nil {
		tx, ty, ok := g.botGoal(b, c, q, m)
		if !ok {
			c.stuck = 0
			return
		}
		c.find = newFind(g.t, *q, b.prev[kA], tx, ty)
		plan, end := c.find.run(g, 220)
		if plan == nil && !end {
			c.rest = 14 // ยังไม่เจอ หยุดนิ่งก่อนแล้วค่อยคิดยาวๆ
			c.find.n = -1
			return
		}
		return g.botPlan(b, c, q, m, plan)
	}
	if c.find.n < 0 { // คิดยาว เผื่อเวลาไว้ล่วงหน้า แพกับแมลงจะได้อยู่ตรงตามที่คำนวณ
		c.find = newFind(g.t+hopThink, *q, false, c.find.tx, c.find.ty)
	}
	if c.ready == nil {
		plan, end := c.find.run(g, 170)
		if plan == nil && (end || g.t >= c.find.t0) {
			return g.botPlan(b, c, q, m, nil)
		}
		c.ready = plan
	}
	if c.ready == nil || g.t < c.find.t0 {
		return
	}
	plan := c.ready
	c.ready = nil
	return g.botPlan(b, c, q, m, plan)
}

func (g *hopGame) botPlan(b *cpu, c *hopCPU, q, m *hopP, plan []hopStep) (h [kCount]bool) {
	c.find, c.plan = nil, plan
	if plan != nil {
		return g.botKeys(b, c, q, m)
	}
	c.stuck++
	c.rest = 20
	if c.stuck > 8 {
		g.warp(q, m, c)
	}
	return
}

// botGoal จุดที่อยากไปตอนนี้
func (g *hopGame) botGoal(b *cpu, c *hopCPU, q, m *hopP) (float64, float64, bool) {
	fly := func(r float64) (float64, float64, bool) { // หิ่งห้อยที่เอื้อมถึงจากพื้นตรงนั้น
		bd, bx, by := r, 0.0, 0.0
		for y := 0; y < hpH; y++ {
			for x := max(0, int((q.x-r)/hpS)); x <= min(g.w-1, int((q.x+r)/hpS)); x++ {
				if g.g[y][x] != 'o' && g.g[y][x] != '*' {
					continue
				}
				gy := y // หาพื้นใต้ตัวมัน
				for gy < hpH && g.tile(x, gy) != '#' && g.tile(x, gy) != '=' && g.tile(x, gy) != 'X' {
					gy++
				}
				fx, fy := float64(x)*hpS+8, float64(gy)*hpS
				if d := math.Hypot(fx-q.x, fy-q.y); gy < hpH && gy-y <= 1 && d < bd {
					bd, bx, by = d, fx, fy
				}
			}
		}
		return bx, by, bd < r
	}
	if c.lead {
		lead := []float64{30, 110, 1e9}[b.skill]
		if c.stuck == 0 {
			if x, y, ok := fly([]float64{30, 60, 90}[b.skill]); ok && b.r.N(4) > 0 {
				if s, _ := newFind(g.t, *q, b.prev[kA], x, y).run(g, 90); s != nil {
					return x, y, true
				}
			}
		}
		if q.x > m.x+lead && !m.done && q.x > g.cam+W/2 { // รอให้คนเล่นตามทันบ้าง
			return 0, 0, false
		}
		if c.wp < len(c.trail) {
			i := min(c.wp+c.stuck%3, len(c.trail)-1) // ไปจุดนี้ไม่ได้ ลองจุดถัดไป
			return c.trail[i][0], c.trail[i][1], true
		}
		return g.bellX, 14 * hpS, q.x < g.bellX-10
	}
	if m.done {
		return g.bellX, 14 * hpS, true
	}
	left := len(c.trail) - c.wp
	if left > 1 || left == 1 && abs(c.trail[c.wp][0]-q.x) > 34 {
		i := min(c.wp+c.stuck%3, len(c.trail)-1)
		return c.trail[i][0], c.trail[i][1], true
	}
	if c.idle++; c.idle > 50 && c.idle%25 == 0 { // คนเล่นยืนอยู่ ไปเก็บหิ่งห้อยแถวนี้ก่อน
		return fly(80)
	}
	return 0, 0, false
}

// warp ไปต่อไม่ได้จริงๆ พากลับมาหาเพื่อน แบบเดียวกับตอนตกจอด้านหลัง
func (g *hopGame) warp(q, m *hopP, c *hopCPU) {
	if m.out || m.dead > 0 {
		return
	}
	q.x, q.y, q.vx, q.vy, q.inv = m.safeX, m.safeY, 0, 0, 90
	q.safeX, q.safeY = q.x, q.y
	g.fx.Burst(q.x, q.y-8, 16, 1.6, "wcy")
	play("revive")
	c.stuck, c.plan = 0, nil
	if !c.lead {
		c.wp = len(c.trail)
	}
}
