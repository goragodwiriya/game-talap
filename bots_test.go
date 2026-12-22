package main

import (
	"math"
	"testing"
)

// บอตที่เล่นเป็นพอประมาณ ใช้วัดว่าเกมผ่านได้จริงและไม่ง่ายหรือยากเกิน

type keyer struct{ prev [kCount]bool }

func (k *keyer) pad(h [kCount]bool) (p Pad) {
	p.Held = h
	for i := range h {
		p.Hit[i] = h[i] && !k.prev[i]
	}
	k.prev = h
	return
}

var dirKey = [4]int{kUp, kRight, kDown, kLeft}

func tankBot(g *tankGame, p int) (h [kCount]bool) {
	t := &g.pl[p]
	if t.out || t.dead > 0 {
		h[kA] = g.st%10 < 5
		return
	}
	for _, s := range g.sh { // กระสุนพุ่งมา หันไปยิงสกัด
		if s.own >= 0 || g.duel {
			continue
		}
		dx, dy := s.x-t.x, s.y-t.y
		if abs(dy) < 8 && dx*s.vx < 0 && abs(dx) < 90 {
			h[dirKey[2-int(sgn(dx))]], h[kA] = true, true
			return
		}
		if abs(dx) < 8 && dy*s.vy < 0 && abs(dy) < 90 {
			h[dirKey[1+int(sgn(dy))]], h[kA] = true, true
			return
		}
	}
	var tx, ty float64
	best := 1e9
	if g.duel {
		o := &g.pl[1-p]
		tx, ty, best = o.x, o.y, 1
	}
	for i := range g.en {
		e := &g.en[i]
		d := math.Hypot(e.x-t.x, e.y-t.y) + 1.5*float64(g.flow[int(e.y/tkS)][int(e.x/tkS)])*tkS
		if (e.x < 240) != (p == 0) {
			d += 120
		}
		if d < best {
			best, tx, ty = d, e.x, e.y
		}
	}
	if best == 1e9 {
		return
	}
	// อยู่แนวเดียวกันและไม่มีหินหรือทุเรียนขวาง ก็หันแล้วยิง
	clear := func(d int) bool {
		x, y := int(t.x/tkS), int(t.y/tkS)
		for x != int(tx/tkS) || y != int(ty/tkS) {
			x += int(dirs[d][0])
			y += int(dirs[d][1])
			if b := g.at(x, y); b == '@' || b == 'D' {
				return false
			}
			if x >= 13 && x <= 16 && y >= 6 && y <= 9 && !g.duel {
				return false
			}
		}
		return true
	}
	dd := -1
	if abs(tx-t.x) < 7 && int(tx/tkS) == int(t.x/tkS) {
		dd = 1 + int(sgn(ty-t.y))
	} else if abs(ty-t.y) < 7 && int(ty/tkS) == int(t.y/tkS) {
		dd = 2 - int(sgn(tx-t.x))
	}
	if dd >= 0 && clear(dd) {
		if t.d != dd {
			h[dirKey[dd]] = true
		}
		h[kA] = true
		return
	}
	type nd struct{ x, y int }
	from := map[nd]int{}
	s := nd{int(t.x / tkS), int(t.y / tkS)}
	q := []nd{{int(tx / tkS), int(ty / tkS)}}
	from[q[0]] = -1
	for len(q) > 0 {
		c := q[0]
		q = q[1:]
		if c == s {
			break
		}
		for i, d := range dirs {
			n := nd{c.x - int(d[0]), c.y - int(d[1])}
			if b := g.at(n.x, n.y); b == '@' || b == '~' || b == 'D' {
				continue
			}
			if !g.duel && n.x >= 13 && n.x <= 16 && n.y >= 6 && n.y <= 9 {
				continue
			}
			if _, ok := from[n]; !ok {
				from[n] = i
				q = append(q, n)
			}
		}
	}
	if d, ok := from[s]; ok && d >= 0 {
		h[dirKey[d]] = true
		if g.at(s.x+int(dirs[d][0]), s.y+int(dirs[d][1])) == '#' {
			h[kA] = true
		}
	}
	return
}

func kiteBot(g *kiteGame, p int) (h [kCount]bool) {
	q := &g.pl[p]
	if !g.up(p) {
		h[kA] = g.st%10 < 5
		return
	}
	h[kA] = true
	want := 90 + float64(p)*90
	bd := 1e9
	for i := range g.en {
		if e := &g.en[i]; e.x > q.x+20 && abs(e.y-q.y)+abs(e.x-q.x)*0.2 < bd && (e.y < 138) == (p == 0) {
			bd, want = abs(e.y-q.y)+abs(e.x-q.x)*0.2, e.y
		}
	}
	if g.boss != nil {
		want = g.boss.y + float64(p*2-1)*10
	}
	bs, bx, by := math.Inf(1), 0, 0
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			cost := abs(q.y+float64(dy)*20-want)*0.05 + abs(q.x+float64(dx)*20-80)*0.03
			for t := 2.0; t <= 26; t += 3 {
				x := clamp(q.x+float64(dx)*1.8*t, 16, W-24)
				y := clamp(q.y+float64(dy)*1.8*t, 38, H-16)
				for _, s := range g.sh {
					if s.own < 0 && math.Hypot(s.x+s.vx*t-x, s.y+s.vy*t-y) < 11 {
						cost += 60 / t
					}
				}
				for i := range g.en {
					if e := &g.en[i]; e.kind != 'L' && math.Hypot(e.x-1.4*t-x, e.y-y) < 20 {
						cost += 60 / t
					}
				}
				if b := g.boss; b != nil {
					vx := 0.0
					if b.rush > 0 && b.rush < 200 {
						vx = -5
						if abs(b.y-y) < 28 {
							cost += 15
						}
					}
					if abs(b.x+vx*t-x) < 44 && abs(b.y-y) < 30 {
						cost += 60 / t
					}
					for k := 12; k < len(b.trail); k += 12 {
						if math.Hypot(b.trail[k][0]-x, b.trail[k][1]-y) < 26 {
							cost += 40 / t
						}
					}
				}
			}
			if cost < bs {
				bs, bx, by = cost, dx, dy
			}
		}
	}
	h[kLeft], h[kRight], h[kUp], h[kDown] = bx < 0, bx > 0, by < 0, by > 0
	h[kB] = g.gauge > 60 && len(g.sh) > 14
	return
}

func TestTankBalance(t *testing.T) {
	win, sum := 0, 0
	for seed := uint64(1); seed <= 12; seed++ {
		g := newTank(0, seed*991).(*tankGame)
		var k [2]keyer
		i := 0
		for ; i < 60*1500 && g.Done() == nil; i++ {
			g.Step([2]Pad{k[0].pad(tankBot(g, 0)), k[1].pad(tankBot(g, 1))})
		}
		r := g.Done()
		if r == nil {
			t.Fatalf("เมล็ด %d ไม่จบ ด่าน %d เหลือ %d", seed, g.stage+1, len(g.en)+len(g.queue))
		}
		t.Logf("ผล %d ถึงด่าน %d ทุเรียน %d ชีวิต %v เวลา %ds", r.Win, min(g.stage+1, 8), g.base, g.lives, i/60)
		sum += min(g.stage+1, 8)
		if r.Win == 2 {
			win++
		}
	}
	t.Logf("ชนะ %d/12 เฉลี่ยถึงด่าน %.1f", win, float64(sum)/12)
}

func TestKiteBalance(t *testing.T) {
	win := 0
	for seed := uint64(1); seed <= 12; seed++ {
		g := newKite(0, seed*991).(*kiteGame)
		var k [2]keyer
		i := 0
		for ; i < 60*900 && g.Done() == nil; i++ {
			g.Step([2]Pad{k[0].pad(kiteBot(g, 0)), k[1].pad(kiteBot(g, 1))})
		}
		r := g.Done()
		if r == nil {
			t.Fatalf("ไม่จบ ด่าน %d", g.stage+1)
		}
		t.Logf("ผล %d ด่าน %d เวลา %ds ชีวิต %d %d", r.Win, min(g.stage+1, 3), i/60, g.pl[0].lives, g.pl[1].lives)
		if r.Win == 2 {
			win++
		}
	}
	t.Logf("ชนะ %d/12", win)
}

func TestBoomBots(t *testing.T) {
	for mode := 0; mode < 3; mode++ {
		var res [5]int
		dur := 0
		for seed := uint64(1); seed <= 20; seed++ {
			g := newBoom(mode, seed*991).(*boomGame)
			i := 0
			for ; i < 60*1500 && g.Done() == nil; i++ {
				var in [2]Pad
				if g.state == 1 {
					in = [2]Pad{g.think(0), g.think(1)}
				}
				g.Step(in)
			}
			if g.Done() == nil {
				t.Fatalf("โหมด %d ไม่จบ", mode)
			}
			res[g.Done().Win+1]++
			dur += i / 60
		}
		t.Logf("โหมด %d ผล(แพ้,P1,P2,ร่วม,เสมอ) %v เฉลี่ย %d วินาที", mode, res, dur/20)
	}
}
