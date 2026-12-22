package main

import (
	"strings"
	"testing"
)

func padOf(x int, a, aHit, b bool) Pad {
	var p Pad
	p.Held[kLeft], p.Held[kRight] = x < 0, x > 0
	p.Held[kA], p.Hit[kA] = a, aHit
	p.Hit[kB], p.Held[kB] = b, b
	return p
}

// ค้นหาจริงด้วยฟิสิกส์ของเกม ว่าผู้เล่นคนเดียวไปถึงระฆังได้ทุกด่าน
func TestHopLevelsReachable(t *testing.T) {
	for lv := range hopLevels {
		lv := lv
		t.Run(hopLevels[lv].name[1], func(t *testing.T) {
			t.Parallel()
			g := newHop(0, 1).(*hopGame)
			g.lv = lv
			g.load()
			for y := range g.g { // ลังพังได้ด้วยการพุ่งอยู่แล้ว
				g.g[y] = []byte(strings.ReplaceAll(string(g.g[y]), "X", "."))
			}
			type node struct {
				q hopP
				t int
			}
			type key struct{ x, y, vx, vy, ph, d int16 }
			seen := map[key]bool{}
			var st []node
			push := func(n node) {
				ph := 0
				for _, r := range g.rafts {
					if n.q.x > r.x-60 && n.q.x < r.x+15*hpS {
						ph = n.t % 360 / 12
					}
				}
				d := 0
				if n.q.dcool > 0 {
					d = 1
				}
				if n.q.ground {
					d += 2
				}
				k := key{int16(n.q.x / 5), int16(n.q.y / 5), int16(n.q.vx * 1.5), int16(n.q.vy), int16(ph), int16(d)}
				if !seen[k] {
					seen[k] = true
					st = append(st, n)
				}
			}
			push(node{g.pl[0], 0})
			best := 0.0
			for len(st) > 0 {
				n := st[len(st)-1]
				st = st[:len(st)-1]
				if n.q.x > best {
					best = n.q.x
				}
				if n.q.x > g.bellX-10 {
					t.Logf("ถึงระฆังใน %d เฟรม ตรวจ %d สถานะ", n.t, len(seen))
					return
				}
				for _, a := range [][3]int{{-1, 0, 0}, {0, 0, 0}, {1, 0, 1}, {0, 1, 0}, {1, 0, 0}, {1, 1, 0}} {
					q, tk, ok := n.q, n.t, true
					for i := 0; i < 8 && ok; i++ {
						tk++
						g.move(&q, padOf(a[0], a[1] == 1, a[1] == 1 && i == 0 && q.ground, a[2] == 1 && i == 0), nil, tk)
						if q.y > hpH*hpS {
							ok = false
						}
						tx, ty := int(q.x/hpS), int((q.y-1)/hpS)
						if ty >= 0 && g.tile(tx, ty) == '^' && q.y > float64(ty)*hpS+9 {
							ok = false
						}
					}
					if ok {
						push(node{q, tk})
					}
				}
			}
			t.Fatalf("ไปได้ไกลสุดช่อง %d (ท่อน %s) จาก %d", int(best/hpS), strings.Fields(hopLevels[lv].c)[int(best/hpS)/20], g.w)
		})
	}
}

func TestHopChunksShape(t *testing.T) {
	for n, s := range hopChunks {
		for _, r := range strings.Split(strings.Trim(s, "\n"), "\n") {
			if len(r) != 20 {
				t.Errorf("%s: แถวยาว %d %q", n, len(r), r)
			}
		}
	}
}
