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

func TestSnakeBots(t *testing.T) {
	for mode := 0; mode < 3; mode++ { // 0 ช่วยกัน 1 ดวล 2 คนเดียว
		var res [5]int
		dur, stage := 0, 0
		for seed := uint64(1); seed <= 8; seed++ {
			g := newSnake(mode%2, seed*991).(*snakeGame)
			if mode == 2 {
				g.Alone()
			}
			a, b := newCPU(2, 1), newCPU(int(seed)%3, 2)
			i := 0
			for ; i < 60*1800 && g.Done() == nil; i++ {
				g.Step([2]Pad{g.think(a, 0), g.think(b, 1)})
			}
			if g.Done() == nil {
				t.Fatalf("โหมด %d เมล็ด %d ไม่จบ ด่าน %d ได้ %d/%d", mode, seed, g.stage, g.got, g.goal)
			}
			res[g.Done().Win+1]++
			dur += i / 60
			stage += g.stage
		}
		t.Logf("โหมด %d ผล(แพ้,P1,P2,ร่วม,เสมอ) %v เฉลี่ย %d วินาที ด่าน %d", mode, res, dur/8, stage/8)
	}
}

func TestSnakeMaps(t *testing.T) {
	for n := range snMaps {
		m := snMap(n)
		free := 0
		var s [2]int
		for y := range m {
			for x := range m[y] {
				if m[y][x] != '#' {
					free++
					s = [2]int{x, y}
				}
			}
		}
		seen := map[[2]int]bool{s: true}
		q := [][2]int{s}
		for len(q) > 0 {
			c := q[0]
			q = q[1:]
			for _, d := range dirs {
				k := [2]int{c[0] + int(d[0]), c[1] + int(d[1])}
				if k[0] >= 0 && k[1] >= 0 && k[0] < snW && k[1] < snH && m[k[1]][k[0]] != '#' && !seen[k] {
					seen[k] = true
					q = append(q, k)
				}
			}
		}
		if len(seen) != free {
			t.Errorf("สนาม %d มีที่ว่างเข้าไม่ถึง %d ช่อง", n+1, free-len(seen))
		}
	}
}

func TestRaceBots(t *testing.T) {
	for mode := 0; mode < 3; mode++ {
		for skill := 0; skill < 3; skill++ {
			var res [5]int
			dur, hits, retry := 0, 0, 0
			for seed := uint64(1); seed <= 6; seed++ {
				g := newRace(mode%2, seed*991).(*raceGame)
				if mode == 2 {
					g.Alone()
				}
				a, b := newCPU(skill, 1), newCPU(1, 2)
				i := 0
				for ; i < 60*1500 && g.Done() == nil; i++ {
					g.Step([2]Pad{g.think(a, 0), g.think(b, 1)})
				}
				if g.Done() == nil {
					t.Fatalf("โหมด %d เมล็ด %d ไม่จบ ถนน %d %+v", mode, seed, g.road, g.c)
				}
				res[g.Done().Win+1]++
				dur += i / 60
				hits += g.c[0].hits
				retry += 3 - g.retry
			}
			t.Logf("โหมด %d เก่ง %d ผล(แพ้,P1,P2,ร่วม,เสมอ) %v เฉลี่ย %d วินาที ชน %d ลองใหม่ %d", mode, skill, res, dur/6, hits, retry)
		}
	}
}

// ทุกแถวต้องมีช่องว่างกว้างพอ และถนนแรกต้องง่าย
func TestRaceRoads(t *testing.T) {
	for n := range rcRoads {
		if n > 0 && (rcRoads[n].v <= rcRoads[n-1].v || rcRoads[n].gap >= rcRoads[n-1].gap) {
			t.Errorf("ถนน %d ไม่ยากขึ้นจากถนนก่อนหน้า", n+1)
		}
		for seed := uint64(1); seed <= 8; seed++ {
			g := newRace(0, seed*77).(*raceGame)
			g.road = n
			g.load()
			rows := 0
			for f := 0; f < 60*60 && g.state < 2; f++ {
				g.c[0].inv, g.c[1].inv = 9, 9
				g.Step([2]Pad{})
				for i := range g.ob {
					free := 4
					for l := 0; l < 4; l++ {
						for j := range g.ob {
							if o := &g.ob[j]; abs(o.x-g.ob[i].x) < 30 && abs(o.ty-laneY(l)) < o.hh+10 {
								free--
								break
							}
						}
					}
					if g.ob[i].kind != 'b' && free < 2 {
						t.Fatalf("ถนน %d เมล็ด %d ช่องว่างเหลือ %d", n+1, seed, free)
					}
				}
				rows = max(rows, g.secs)
			}
			if g.state != 2 {
				t.Fatalf("ถนน %d เมล็ด %d ไม่ถึงเส้นชัย", n+1, seed)
			}
			if rows < 3 {
				t.Errorf("ถนน %d มีช่วงหลบแค่ %d", n+1, rows)
			}
		}
	}
}

func TestRocketBots(t *testing.T) {
	for mode := 0; mode < 3; mode++ {
		var res [5]int
		dur, wave := 0, 0
		for seed := uint64(1); seed <= 9; seed++ {
			g := newRocket(mode%2, seed*991).(*rocketGame)
			if mode == 2 {
				g.Alone()
			}
			a, b := newCPU(1, 1), newCPU(int(seed)%3, 2)
			i := 0
			for ; i < 60*1800 && g.Done() == nil; i++ {
				g.Step([2]Pad{g.think(a, 0), g.think(b, 1)})
			}
			if g.Done() == nil {
				t.Fatalf("โหมด %d เมล็ด %d ไม่จบ รอบ %d หิน %d ศัตรู %+v", mode, seed, g.wave, len(g.rock), g.foe)
			}
			res[g.Done().Win+1]++
			dur += i / 60
			wave += g.wave + 1
		}
		t.Logf("โหมด %d ผล(แพ้,P1,P2,ร่วม,เสมอ) %v เฉลี่ย %d วินาที รอบ %.1f", mode, res, dur/9, float64(wave)/9)
	}
}

func TestMazeMaps(t *testing.T) {
	for n := 0; n < mzStages; n++ {
		g := &mazeGame{m: mzBuild(n)}
		f := g.field(1, 11)
		if testing.Verbose() {
			for y := range g.m {
				t.Log(string(g.m[y][:]))
			}
		}
		for y := range g.m {
			for x := range g.m[y] {
				if g.m[y][x] == '#' {
					continue
				}
				if f[y][x] == 999 {
					t.Fatalf("ด่าน %d ช่อง %d,%d เข้าไม่ถึง", n+1, x, y)
				}
				ways := 0
				for _, d := range dirs {
					if g.open(x+int(d[0]), y+int(d[1])) {
						ways++
					}
				}
				if ways < 2 {
					t.Errorf("ด่าน %d ช่อง %d,%d เป็นทางตัน", n+1, x, y)
				}
			}
		}
	}
}

func TestMazeBots(t *testing.T) {
	for mode := 0; mode < 3; mode++ {
		var res [5]int
		dur, stage := 0, 0
		for seed := uint64(1); seed <= 9; seed++ {
			g := newMaze(mode%2, seed*991).(*mazeGame)
			if mode == 2 {
				g.Alone()
			}
			a, b := newCPU(1, 1), newCPU(int(seed)%3, 2)
			i := 0
			for ; i < 60*1800 && g.Done() == nil; i++ {
				g.Step([2]Pad{g.think(a, 0), g.think(b, 1)})
			}
			if g.Done() == nil {
				t.Fatalf("โหมด %d เมล็ด %d ไม่จบ ด่าน %d เหลือ %d %+v", mode, seed, g.stage, g.left, g.pl)
			}
			res[g.Done().Win+1]++
			dur += i / 60
			stage += g.stage + 1
		}
		t.Logf("โหมด %d ผล(แพ้,P1,P2,ร่วม,เสมอ) %v เฉลี่ย %d วินาที ด่าน %.1f", mode, res, dur/9, float64(stage)/9)
	}
}

// ทุกโหมดต้องเริ่มเล่น 1 คนได้ และข้อความหน้าเลือกโหมดต้องไม่พูดถึงเพื่อนร่วมทีม
func TestOnePlayerModes(t *testing.T) {
	old := cfg
	defer func() { cfg = old }()
	for _, ct := range carts {
		for i, m := range ct.Modes {
			if !m.VS && m.One[0] == "" {
				t.Errorf("%s: ไม่มีข้อความสำหรับ 1 คน", m.Name[0])
			}
			for _, w := range []int{plSolo, plCPU} {
				cfg.Players = w
				who := players(m.VS)
				if who == plDuo || m.VS && who != plCPU {
					t.Fatalf("%s: ผู้เล่น %d", m.Name[0], who)
				}
				g := ct.New(i, 5)
				b := setup(g, who, 1, 5)
				if (b != nil) != (who == plCPU) {
					t.Fatalf("%s: เครื่องไม่ตรงกับที่เลือก", m.Name[0])
				}
			}
		}
	}
}
