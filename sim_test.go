package main

import (
	"fmt"
	"testing"
)

// robot กดปุ่มแบบสุ่มแต่ค้างนานพอจะเดินได้จริง ใช้หาอาการค้างหรือพัง
type robot struct {
	r    RNG
	pad  Pad
	left int
}

func (b *robot) next() Pad {
	old := b.pad.Held
	if b.left--; b.left <= 0 {
		b.left = 8 + b.r.N(40)
		for i := 0; i < 4; i++ {
			b.pad.Held[i] = false
		}
		if n := b.r.N(6); n < 4 {
			b.pad.Held[n] = true
		} else {
			b.pad.Held[kRight] = true
		}
	}
	b.pad.Held[kA] = b.r.N(100) < 60
	b.pad.Held[kB] = b.r.N(100) < 6
	for i := range old {
		b.pad.Hit[i] = b.pad.Held[i] && !old[i]
	}
	return b.pad
}

// open เปิดเกมแบบเดียวกับที่แอปทำ
func open(ct Cart, m, who, skill int, seed uint64) (Game, *cpu) {
	g := ct.New(m, seed)
	return g, setup(g, who, skill, seed)
}

// ทุกโหมดของทุกเกม ต้องเล่นด้วยปุ่มมั่วสองคนพร้อมกันได้นาน 6 นาทีเกมโดยไม่พัง
func TestEveryModeSurvivesRandomPlay(t *testing.T) {
	for _, ct := range carts {
		for m := range ct.Modes {
			for seed := uint64(1); seed <= 9; seed++ {
				ct, m, seed := ct, m, seed
				who := int(seed % 3)
				if ct.Modes[m].VS && who == plSolo {
					continue
				}
				t.Run(fmt.Sprintf("%s/%d/%d", ct.ID, m, seed), func(t *testing.T) {
					t.Parallel()
					g, c := open(ct, m, who, int(seed/3)%3, seed*7919)
					a, b := robot{r: RNG{s: seed * 3}}, robot{r: RNG{s: seed * 5}}
					for i := 0; i < 60*360; i++ {
						in := [2]Pad{a.next()}
						if c != nil {
							in[1] = g.(Botter).Bot(c)
						} else if who == plDuo {
							in[1] = b.next()
						}
						g.Step(in)
						if r := g.Done(); r != nil {
							t.Logf("จบที่ %d วินาที ผล %d %v", i/60, r.Win, r.Lines)
							return
						}
					}
				})
			}
		}
	}
}

// ปุ่มชุดเดียวกันกับเมล็ดเดียวกัน ต้องได้ผลเหมือนกันทุกครั้ง (จำเป็นถ้าจะเล่นผ่านเน็ต)
func TestDeterministic(t *testing.T) {
	for _, ct := range carts {
		for m := range ct.Modes {
			run := func() string {
				g, c := open(ct, m, plCPU, 1, 42)
				a := robot{r: RNG{s: 11}}
				for i := 0; i < 6000 && g.Done() == nil; i++ {
					g.Step([2]Pad{a.next(), g.(Botter).Bot(c)})
				}
				switch v := g.(type) {
				case *tankGame:
					return fmt.Sprint(v.pl, v.en, v.sh, v.score)
				case *hopGame:
					return fmt.Sprint(v.pl, v.en, v.cam)
				case *boomGame:
					return fmt.Sprint(v.pl, v.cr, v.wins)
				case *kiteGame:
					return fmt.Sprint(v.pl, v.en, v.sh)
				case *raceGame:
					return fmt.Sprint(v.c, v.ob, v.it)
				case *rocketGame:
					return fmt.Sprint(v.pl, v.rock, v.foe)
				case *mazeGame:
					return fmt.Sprint(v.pl, v.gh, v.left)
				case *snakeGame:
					return fmt.Sprint(v.pl, v.fr, v.bug, v.wins)
				}
				t.Fatalf("%s ไม่มีสถานะให้เทียบ", ct.ID)
				return ""
			}
			if run() != run() {
				t.Errorf("%s โหมด %d ได้ผลไม่เหมือนกัน", ct.ID, m)
			}
		}
	}
}

func TestTankMaps(t *testing.T) {
	for s := range tkMaps {
		g := newTank(0, 1).(*tankGame)
		g.stage = s
		g.load()
		if len(g.spawns) < 2 {
			t.Errorf("ด่าน %d มีจุดเกิดศัตรู %d", s+1, len(g.spawns))
		}
		for _, p := range g.spawns {
			if g.flow[p[1]][p[0]] >= 1<<20 {
				t.Errorf("ด่าน %d ศัตรูจาก %v เข้าไม่ถึงทุเรียน", s+1, p)
			}
		}
		for _, p := range g.starts {
			if g.solid(p[0], p[1]) || g.flow[p[1]][p[0]] >= 1<<20 {
				t.Errorf("ด่าน %d จุดเริ่ม %v ใช้ไม่ได้", s+1, p)
			}
		}
	}
	for s := range tkDuelMaps {
		g := newTank(1, 1).(*tankGame)
		g.stage = s
		g.load()
		// ต้องมีทางขับถึงกันโดยเจาะลังได้
		seen := map[[2]int]bool{g.starts[0]: true}
		q := [][2]int{g.starts[0]}
		for len(q) > 0 {
			c := q[0]
			q = q[1:]
			for _, d := range dirs {
				n := [2]int{c[0] + int(d[0]), c[1] + int(d[1])}
				if ch := g.at(n[0], n[1]); ch != '@' && ch != '~' && !seen[n] {
					seen[n] = true
					q = append(q, n)
				}
			}
		}
		if !seen[g.starts[1]] {
			t.Errorf("สนามดวล %d ไปหากันไม่ได้", s+1)
		}
	}
}

// จบด่านสุดท้ายแล้วต้องขึ้นผลชนะร่วมกัน และแพ้ครบแล้วต้องขึ้นผลแพ้
func TestTankEndings(t *testing.T) {
	g := newTank(0, 3).(*tankGame)
	g.stage = len(tkMaps) - 1
	g.load()
	for i := 0; i < 2000 && g.Done() == nil; i++ {
		g.Step([2]Pad{})
		g.queue, g.en = nil, nil
	}
	if r := g.Done(); r == nil || r.Win != 2 {
		t.Fatalf("จบด่านสุดท้ายแล้วได้ %v", r)
	}
	g = newTank(0, 3).(*tankGame)
	n := 0
	for i := 0; i < 5000 && g.Done() == nil; i++ {
		g.Step([2]Pad{})
		if g.state == 1 && g.st == 5 {
			g.base = 0
			n++
		}
	}
	if r := g.Done(); r == nil || r.Win != -1 || n != 4 {
		t.Fatalf("แพ้ %d ครั้งแล้วได้ %v", n, r)
	}
}

func TestHopEndings(t *testing.T) {
	for _, race := range []int{0, 1} {
		g := newHop(race, 3).(*hopGame)
		g.lv = len(hopLevels) - 1
		g.load()
		for i := 0; i < 2000 && g.Done() == nil; i++ {
			if g.state == 1 && g.st == 10 {
				g.pl[1].x, g.pl[0].x = g.bellX, g.bellX-60
				g.pl[1].flies = 9
			}
			g.Step([2]Pad{})
		}
		want := 2 - race
		if r := g.Done(); r == nil || r.Win != want {
			t.Fatalf("โหมด %d ได้ %v", race, r)
		}
	}
}
