package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// เขียนสคริปต์กดปุ่มจากบอต ไปเล่นซ้ำในแอปจริงผ่านคีย์บอร์ดจำลอง
// ใช้เมื่อกำหนด REPLAY_DIR เท่านั้น
func TestWriteReplays(t *testing.T) {
	dir := os.Getenv("REPLAY_DIR")
	if dir == "" {
		t.Skip("ไม่ได้กำหนด REPLAY_DIR")
	}
	keys := [2][kCount]string{{"W", "S", "A", "D", "F", "G"}, {"ArrowUp", "ArrowDown", "ArrowLeft", "ArrowRight", "Slash", "Period"}}
	const base = 7
	for ci, ct := range carts {
		for m := range ct.Modes {
			g := ct.New(m, nextSeed(base))
			var sb strings.Builder
			fmt.Fprintf(&sb, "t 20\n%st 12\ns %s%d_mode\n%s", strings.Repeat("tap D\n", ci)+"tap Enter\n", ct.ID, m, strings.Repeat("tap S\n", m)+"tap Enter\n")
			var held [2][kCount]bool
			var k [2]keyer
			var hop [2][]string
			if h, ok := g.(*hopGame); ok {
				b, _ := os.ReadFile(dir + "/hop1.txt")
				hop[0] = strings.Fields(string(b))
				_ = h
			}
			idle, shot, tick := 0, 0, 0
			for i := 0; i < 6; i++ { // เฟรมที่ผ่านไประหว่างกดยืนยัน
				g.Step([2]Pad{})
				tick++
			}
			hi := 0
			for ; tick < 60*420 && g.Done() == nil; tick++ {
				var h [2][kCount]bool
				switch v := g.(type) {
				case *tankGame:
					h[0], h[1] = tankBot(v, 0), tankBot(v, 1)
				case *kiteGame:
					h[0], h[1] = kiteBot(v, 0), kiteBot(v, 1)
				case *boomGame:
					if v.state == 1 {
						for p := 0; p < 2; p++ {
							if v.pl[p].alive {
								keep := v.r // บอตฝั่งทดสอบใช้ตัวสุ่มแยก เกมจะได้เดินตรงกับในแอป
								v.r = RNG{s: uint64(tick*2 + p + 1)}
								dir := v.pl[p].d
								x := v.think(p)
								v.pl[p].d = dir
								v.r = keep
								for j := range x.Held {
									h[p][j] = x.Held[j] || (x.Hit[j] && !k[p].prev[j])
								}
							}
						}
					}
				case *hopGame:
					if v.state >= 1 && hi/8 < len(hop[0]) {
						a := [][3]int{{-1, 0, 0}, {0, 0, 0}, {1, 0, 1}, {0, 1, 0}, {1, 0, 0}, {1, 1, 0}}[int(hop[0][hi/8][0]-'0')]
						for p := range h {
							h[p][kLeft], h[p][kRight], h[p][kA] = a[0] < 0, a[0] > 0, a[1] == 1
							h[p][kB] = a[2] == 1 && hi%8 == 0
						}
						hi++
					}
					if v.lv == 1 {
						goto end
					}
				}
				diff := ""
				for p := range h {
					for j := range h[p] {
						if h[p][j] != held[p][j] {
							diff += map[bool]string{true: "d ", false: "u "}[h[p][j]] + keys[p][j] + "\n"
						}
					}
				}
				if diff != "" {
					if idle > 0 {
						fmt.Fprintf(&sb, "t %d\n", idle)
					}
					idle = 0
					sb.WriteString(diff)
					held = h
				}
				g.Step([2]Pad{k[0].pad(h[0]), k[1].pad(h[1])})
				idle++
				if tick%420 == 400 && shot < 60 {
					fmt.Fprintf(&sb, "t %d\ns %s%d_%02d\n", idle, ct.ID, m, shot)
					idle = 0
					shot++
				}
			}
		end:
			fmt.Fprintf(&sb, "t %d\ns %s%d_end\nt 70\ns %s%d_end2\n", idle, ct.ID, m, ct.ID, m)
			os.WriteFile(fmt.Sprintf("%s/%s%d.drv", dir, ct.ID, m), []byte(sb.String()), 0o644)
			st := ""
			switch v := g.(type) {
			case *tankGame:
				st = fmt.Sprint(v.stage+1, v.lives, v.score, v.kills)
			case *kiteGame:
				st = fmt.Sprint(v.stage+1, v.pl[0].score, v.pl[1].score)
			case *boomGame:
				st = fmt.Sprint(v.round+1, v.wins)
			case *hopGame:
				st = fmt.Sprint(v.lv+1, v.pl[0].flies, v.pl[1].flies)
			}
			t.Logf("%s%d %d เฟรม ผล %v สถานะ %s", ct.ID, m, tick, g.Done(), st)
		}
	}
}
