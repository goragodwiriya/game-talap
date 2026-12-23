package main

import "testing"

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
