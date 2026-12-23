package main

import (
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
)

func (g *hopGame) clone() *hopGame {
	n := *g
	for y := range g.g {
		n.g[y] = append([]byte{}, g.g[y]...)
	}
	n.crumb = map[[2]int]int{}
	for k, v := range g.crumb {
		n.crumb[k] = v
	}
	n.lit = map[int]bool{}
	for k, v := range g.lit {
		n.lit[k] = v
	}
	n.en = append([]critter{}, g.en...)
	n.fx.p = nil
	return &n
}

// ผ่านด่านจริงทั้งเกม มีศัตรูครบ สองคนกดพร้อมกัน เก็บลำดับปุ่มไว้เล่นซ้ำในแอปจริงได้
func TestHopFullClear(t *testing.T) {
	for lv := range hopLevels {
		lv := lv
		t.Run(hopLevels[lv].name[1], func(t *testing.T) {
			t.Parallel()
			g := newHop(0, 1).(*hopGame)
			g.lv = lv
			g.load()
			for g.state == 0 {
				g.Step([2]Pad{})
			}
			type node struct {
				g    *hopGame
				par  *node
				act  int
				held bool
			}
			acts := [][3]int{{-1, 0, 0}, {0, 0, 0}, {1, 0, 1}, {0, 1, 0}, {1, 0, 0}, {1, 1, 0}}
			seen := map[string]bool{}
			st := []*node{{g: g}}
			best := 0.0
			defer func() {
				t.Logf("ไกลสุดช่อง %d ท่อน %s", int(best/hpS), strings.Fields(hopLevels[lv].c)[int(best/hpS)/20])
			}()
			for len(st) > 0 && len(seen) < 300000 {
				n := st[len(st)-1]
				st = st[:len(st)-1]
				best = math.Max(best, n.g.pl[0].x)
				if n.g.state == 2 {
					var path []string
					for m := n; m.par != nil; m = m.par {
						path = append([]string{fmt.Sprint(m.act)}, path...)
					}
					t.Logf("ผ่านใน %d วินาที ตรวจ %d สถานะ หัวใจ %d %d", len(path)*8/60, len(seen), n.g.pl[0].hp, n.g.pl[1].hp)
					if d := os.Getenv("HOP_PATHS"); d != "" {
						os.WriteFile(fmt.Sprintf("%s/hop%d.txt", d, lv+1), []byte(strings.Join(path, " ")), 0o644)
						r := newHop(0, 1).(*hopGame) // เดินซ้ำเพื่อจดจุดที่เท้าแตะพื้น ใช้ทำ hop_route.go
						r.lv = lv
						r.load()
						for r.state == 0 {
							r.Step([2]Pad{})
						}
						out, held := "", false
						lx, ly := 0.0, 0.0
						for _, p := range path {
							a := int(p[0] - '0')
							for i := 0; i < 8; i++ {
								pd := padOf(acts[a][0], acts[a][1] == 1, acts[a][1] == 1 && i == 0 && !held, acts[a][2] == 1 && i == 0)
								r.Step([2]Pad{pd, pd})
								q := &r.pl[0]
								if q.onMate { // ยืนบนหัวเพื่อนอยู่ ใช้จุดที่เพื่อนยืนแทน
									q = &r.pl[1]
								}
								if q.ground && q.raft < 0 && !q.onMate && math.Abs(q.x-lx)+math.Abs(q.y-ly) > 26 {
									lx, ly = q.x, q.y
									out += fmt.Sprintf("{%.0f, %.0f}, ", lx, ly)
								}
							}
							held = acts[a][1] == 1
						}
						os.WriteFile(fmt.Sprintf("%s/route%d.txt", d, lv+1), []byte(out), 0o644)
					}
					return
				}
				src := n.g
				n.g = nil // คืนหน่วยความจำ เก็บไว้แค่ลำดับปุ่ม
				for a, v := range acts {
					c := src.clone()
					ok := true
					for i := 0; i < 8 && ok; i++ {
						pd := padOf(v[0], v[1] == 1, v[1] == 1 && i == 0 && !n.held, v[2] == 1 && i == 0)
						c.Step([2]Pad{pd, pd})
						ok = c.pl[0].hp >= src.pl[0].hp && c.pl[0].dead == 0 && !c.pl[0].out
					}
					if !ok {
						continue
					}
					if c.state == 2 || c.pl[0].done { // ถึงระฆังแล้ว ไม่ต้องลองทางอื่นต่อ
						st = append(st, &node{c, n, a, false})
						break
					}
					q := &c.pl[0]
					k := fmt.Sprintf("%d %d %d %d %v %v %v", int(q.x/6), int(q.y/6), int(q.vx*1.5), int(q.vy), q.ground, q.dcool > 0, v[1] == 1)
					if q.done {
						k = fmt.Sprint("done", c.bell/8)
					}
					for _, r := range c.rafts {
						if math.Abs(q.x-r.x-60) < 200 {
							k += fmt.Sprint(" ", c.t%360/12)
							break
						}
					}
					if !seen[k] {
						seen[k] = true
						st = append(st, &node{c, n, a, v[1] == 1})
					}
				}
			}
			t.Fatalf("ผ่านไม่ได้ ตรวจ %d สถานะ", len(seen))
		})
	}
}
