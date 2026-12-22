package main

import (
	"testing"
)

// คู่หูที่เป็นเครื่องต้องไปถึงระฆังได้ทุกด่าน ทั้งตอนเดินตามเพื่อนและตอนแข่ง
func TestHopCPU(t *testing.T) {
	for lv := range hopLevels {
		for mode := 0; mode < 6; mode++ {
			lv, mode, seed := lv, mode%2, uint64(mode*31+5)
			t.Run(hopLevels[lv].name[1]+string(rune('0'+seed%7)), func(t *testing.T) {
				t.Parallel()
				g := newHop(mode, seed).(*hopGame)
				g.lv = lv
				g.load()
				g.WithCPU(int(seed) % 3)
				b := newCPU(int(seed)%3, 9)
				h := newCPU(2, 8) // แทนคนเล่น
				h.hop = hopCPU{lv: lv + 1, lead: true, trail: hopRoutes[lv]}
				far, late, deaths := 0.0, 0, 0
				was := 0
				for i := 0; i < 60*240; i++ {
					var in [2]Pad
					q := &g.pl[0]
					q.hp = 9
					if g.state == 1 && !q.out && !q.done && q.dead == 0 {
						in[0] = h.pad(g.botKeys(h, &h.hop, q, &g.pl[1]))
					}
					in[1] = g.Bot(b)
					g.Step(in)
					if g.pl[1].dead > 0 && was == 0 {
						deaths++
						t.Logf("ตายที่ %.0f,%.0f เฟรม %d wp %d", g.pl[1].x, g.pl[1].y, i, b.hop.wp)
					}
					was = g.pl[1].dead
					far = max(far, g.pl[1].x)
					if g.pl[0].done {
						late++
					}
					if g.pl[1].done {
						t.Logf("ถึงใน %d วินาที หลังคน %d เฟรม ตาย %d", i/60, late, deaths)
						return
					}
					if g.lv != lv || g.Done() != nil {
						break
					}
				}
				t.Logf("คน wp %d/%d stuck %d q %+v", h.hop.wp, len(h.hop.trail), h.hop.stuck, g.pl[0])
				t.Fatalf("ไปได้ไกลสุด %.0f จาก %.0f คนอยู่ %.0f ตาย %d state %d out %v wp %d/%d stuck %d", far, g.bellX, g.pl[0].x, deaths, g.state, g.pl[1].out, b.hop.wp, len(b.hop.trail), b.hop.stuck)
			})
		}
	}
}

// เล่นคนเดียวต้องจบได้จริง ไม่ค้าง และมีโอกาสชนะ
func TestSoloEnds(t *testing.T) {
	var win, n [3]int
	for seed := uint64(1); seed <= 10; seed++ {
		for k := range n {
			var g Game
			var bot func() [kCount]bool
			var key keyer
			switch k {
			case 0:
				v := newTank(0, seed*991).(*tankGame)
				g, bot = v, func() [kCount]bool { return tankBot(v, 0) }
			case 1:
				v := newKite(0, seed*991).(*kiteGame)
				g, bot = v, func() [kCount]bool { return kiteBot(v, 0) }
			case 2:
				v := newBoom(2, seed*991).(*boomGame)
				g = v
			}
			g.(Solo).Alone()
			i := 0
			for ; i < 60*1500 && g.Done() == nil; i++ {
				var in [2]Pad
				if bot != nil {
					in[0] = key.pad(bot())
				} else if v := g.(*boomGame); v.state == 1 && v.pl[0].alive {
					in[0] = v.think(0)
				}
				g.Step(in)
			}
			r := g.Done()
			if r == nil {
				t.Fatalf("เกม %d เมล็ด %d ไม่จบ", k, seed)
			}
			n[k] += i / 60
			if r.Win == 2 {
				win[k]++
			}
		}
	}
	t.Logf("ชนะ รถถัง ว่าว ประทัด %v จาก 10 เวลาเฉลี่ย %v", win, [3]int{n[0] / 10, n[1] / 10, n[2] / 10})
}
