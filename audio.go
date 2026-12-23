package main

import (
	"bytes"
	"math"
	"strings"
	"sync"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

// เสียงและเพลงทั้งหมดสังเคราะห์ตอนเปิดแอป ไม่มีไฟล์เสียงจากที่อื่น
const rate = 44100

type Sound struct {
	ctx    *audio.Context
	mu     sync.Mutex
	sfx    map[string][]byte
	music  map[string][]byte
	cur    *audio.Player
	curKey string
	want   string
	live   []*audio.Player
	last   map[string]int
	tick   int
}

var snd *Sound

func NewSound() *Sound {
	s := &Sound{ctx: audio.NewContext(rate), sfx: map[string][]byte{}, music: map[string][]byte{}, last: map[string]int{}}
	go func() {
		for k, f := range sfxDefs {
			b := f()
			s.mu.Lock()
			s.sfx[k] = b
			s.mu.Unlock()
		}
		for k, t := range tunes {
			b := t.render()
			s.mu.Lock()
			s.music[k] = b
			s.mu.Unlock()
		}
	}()
	return s
}

// play เรียกจากเกมได้ทุกที่ ตอนทดสอบไม่มีเสียงก็ไม่ทำอะไร
func play(name string) {
	if snd == nil || cfg.Sound == 0 {
		return
	}
	s := snd
	if t, ok := s.last[name]; ok && s.tick-t < 3 {
		return
	}
	s.last[name] = s.tick
	s.mu.Lock()
	b := s.sfx[name]
	s.mu.Unlock()
	if b == nil || len(s.live) > 24 {
		return
	}
	p := s.ctx.NewPlayerFromBytes(b)
	p.SetVolume(float64(cfg.Sound) / 10 * 0.6)
	p.Play()
	s.live = append(s.live, p)
}

func (s *Sound) Music(k string) { s.want = k }

func (s *Sound) Update() {
	s.tick++
	k := 0
	for _, p := range s.live {
		if p.IsPlaying() {
			s.live[k] = p
			k++
		} else {
			p.Close()
		}
	}
	s.live = s.live[:k]
	if s.want != s.curKey {
		s.mu.Lock()
		b := s.music[s.want]
		s.mu.Unlock()
		if b != nil || s.want == "" {
			if s.cur != nil {
				s.cur.Close()
				s.cur = nil
			}
			s.curKey = s.want
			if b != nil {
				if p, err := s.ctx.NewPlayer(audio.NewInfiniteLoop(bytes.NewReader(b), int64(len(b)))); err == nil {
					s.cur = p
					p.SetVolume(float64(cfg.Music) / 10 * 0.45)
					p.Play()
				}
			}
		}
	}
	if s.cur != nil {
		s.cur.SetVolume(float64(cfg.Music) / 10 * 0.45)
	}
}

func pcm(buf []float64) []byte {
	out := make([]byte, len(buf)*4)
	for i, v := range buf {
		n := int16(clamp(v, -1, 1) * 32000)
		out[i*4], out[i*4+1] = byte(n), byte(n>>8)
		out[i*4+2], out[i*4+3] = byte(n), byte(n>>8)
	}
	return out
}

func osc(kind byte, ph float64) float64 {
	ph -= math.Floor(ph)
	switch kind {
	case 's':
		if ph < 0.5 {
			return 0.6
		}
		return -0.6
	case 'q':
		if ph < 0.25 {
			return 0.6
		}
		return -0.35
	case 't':
		return 4*math.Abs(ph-0.5) - 1
	}
	return math.Sin(2 * math.Pi * ph)
}

// sweep เสียงไล่ความถี่จาก f0 ไป f1 ผสมเสียงซ่าตามสัดส่วน nz
func sweep(kind byte, f0, f1, dur, nz float64) func() []byte {
	return func() []byte {
		n := int(dur * rate)
		buf := make([]float64, n)
		r := RNG{s: uint64(f0*77 + f1 + dur*1000)}
		ph, hold, noise := 0.0, 0, 0.0
		for i := range buf {
			t := float64(i) / float64(n)
			f := f0 * math.Pow(f1/f0, t)
			ph += f / rate
			if hold--; hold <= 0 {
				noise = r.F()*2 - 1
				hold = int(clamp(rate/(f*8), 1, 60))
			}
			env := (1 - t) * math.Min(1, float64(i)/60)
			buf[i] = (osc(kind, ph)*(1-nz) + noise*nz) * env * 0.8
		}
		return pcm(buf)
	}
}

// arp เสียงโน้ตสั้นเรียงกัน
func arp(kind byte, step float64, notes ...string) func() []byte {
	return func() []byte {
		n := int(step * rate)
		tail := n * 2
		buf := make([]float64, n*len(notes)+tail)
		for k, nt := range notes {
			f := freq(nt)
			for i := 0; i < n+tail; i++ {
				t := float64(i) / rate
				buf[k*n+i] += osc(kind, f*t) * math.Exp(-t*14) * 0.5 * math.Min(1, float64(i)/40)
			}
		}
		return pcm(buf)
	}
}

var sfxDefs = map[string]func() []byte{
	"move":    arp('t', 0.03, "e5"),
	"ok":      arp('q', 0.06, "c5", "g5"),
	"back":    arp('q', 0.06, "g4", "d4"),
	"count":   arp('s', 0.1, "a4"),
	"go":      arp('s', 0.09, "a5", "e6"),
	"shoot":   sweep('s', 700, 180, 0.11, 0.25),
	"pew":     sweep('q', 1300, 500, 0.06, 0),
	"clink":   sweep('t', 2200, 1500, 0.06, 0.1),
	"crack":   sweep('s', 320, 90, 0.12, 0.7),
	"boom":    sweep('s', 180, 35, 0.45, 0.8),
	"bigboom": sweep('s', 140, 25, 1.0, 0.85),
	"hurt":    sweep('s', 420, 110, 0.28, 0.3),
	"jump":    sweep('t', 280, 640, 0.13, 0),
	"dash":    sweep('t', 900, 300, 0.14, 0.6),
	"stomp":   sweep('q', 500, 150, 0.1, 0.2),
	"drum":    sweep('t', 160, 420, 0.22, 0),
	"glow":    arp('t', 0.045, "b5", "f#6"),
	"power":   arp('q', 0.055, "d5", "f#5", "a5", "c#6"),
	"life":    arp('q', 0.07, "g4", "c5", "e5", "g5", "b5"),
	"place":   sweep('t', 220, 330, 0.07, 0),
	"bell":    arp('t', 0.16, "e5", "b5", "g#6", "b5", "e6"),
	"clear":   arp('q', 0.11, "a4", "c#5", "e5", "f#5", "a5", "c#6", "e6"),
	"over":    arp('q', 0.17, "a4", "g4", "e4", "d4", "a3"),
	"warn":    arp('s', 0.12, "f5", "c5", "f5", "c5"),
	"horn":    arp('s', 0.09, "a4", "c#5", "a4"),
	"twang":   sweep('q', 210, 190, 0.05, 0.1),
	"revive":  arp('t', 0.06, "e4", "a4", "c#5", "e5"),
}

var semis = map[byte]int{'c': 0, 'd': 2, 'e': 4, 'f': 5, 'g': 7, 'a': 9, 'b': 11}

func freq(n string) float64 {
	s := semis[n[0]]
	o := int(n[len(n)-1] - '0')
	if strings.Contains(n, "#") {
		s++
	}
	return 440 * math.Pow(2, float64(s-9)/12+float64(o-4))
}

// Tune เพลงแต่งใหม่ จดเป็นโน้ตเขบ็ต  '-' ลากเสียง  '.' เงียบ  '|' คั่นห้องให้อ่านง่าย
type Tune struct {
	bpm          float64
	lead         byte
	mel, bas, dr string
}

func (t Tune) render() []byte {
	step := int(60 / t.bpm / 2 * rate)
	mel, bas, dr := strings.Fields(strings.ReplaceAll(t.mel, "|", " ")), strings.Fields(strings.ReplaceAll(t.bas, "|", " ")), strings.ReplaceAll(t.dr, " ", "")
	buf := make([]float64, step*len(mel))
	voice := func(seq []string, kind byte, vol, decay float64) {
		for i := 0; i < len(mel); i++ {
			nt := seq[i%len(seq)]
			if nt == "-" || nt == "." {
				continue
			}
			l := 1
			for i+l < len(mel) && seq[(i+l)%len(seq)] == "-" {
				l++
			}
			f := freq(nt)
			n := l * step
			for j := 0; j < n; j++ {
				ti := float64(j) / rate
				vib := 0.0
				if ti > 0.2 {
					vib = 0.004 * math.Sin(ti*34)
				}
				env := math.Min(1, float64(j)/80) * math.Min(1, float64(n-j)/500) * math.Exp(-ti*decay)
				v := osc(kind, f*ti+vib) * env * vol
				at := i*step + j
				buf[at] += v
				if kind != 't' && at+step*3 < len(buf) { // เสียงสะท้อนเบาๆ
					buf[at+step*3] += v * 0.22
				}
			}
		}
	}
	voice(mel, t.lead, 0.42, 2.2)
	voice(bas, 't', 0.55, 1.6)
	r := RNG{s: 99}
	for i := range mel {
		var f0, nz, dur, vol float64
		switch dr[i%len(dr)] {
		case 'x':
			f0, nz, dur, vol = 130, 0.05, 0.12, 0.75
		case 'o':
			f0, nz, dur, vol = 230, 0.75, 0.11, 0.5
		case 'h':
			f0, nz, dur, vol = 4000, 1, 0.03, 0.22
		default:
			continue
		}
		ph := 0.0
		for j := 0; j < int(dur*rate) && i*step+j < len(buf); j++ {
			e := 1 - float64(j)/(dur*rate)
			ph += f0 * (0.4 + 0.6*e) / rate
			buf[i*step+j] += (math.Sin(2*math.Pi*ph)*(1-nz) + (r.F()*2-1)*nz) * e * e * vol
		}
	}
	for i, v := range buf { // กดยอดเสียงให้นุ่ม ไม่แตก
		buf[i] = math.Tanh(v*0.85) * 0.9
	}
	return pcm(buf)
}

var tunes = map[string]Tune{
	"menu": {104, 'q',
		`a4 - c5 e5 - d5 c5 a4 | g4 - a4 c5 - - . . | d5 - e5 g5 - e5 d5 c5 | a4 - - - . e4 g4 .
		 a4 - c5 e5 - g5 e5 d5 | c5 - d5 a4 - - . . | g4 a4 c5 d5 e5 - d5 c5 | a4 - - - - - . .`,
		`a2 . a3 . e3 . a3 . | f2 . f3 . c3 . f3 . | d3 . a3 . d3 . a3 . | a2 . e3 . a2 . g2 .
		 a2 . a3 . e3 . a3 . | f2 . f3 . c3 . f3 . | g2 . g3 . e3 . e2 . | a2 . e3 . a2 . . .`,
		`x.h.o.h.`},
	"tank": {132, 's',
		`d4 . d4 f4 . a4 . g4 | f4 - d4 . c4 d4 - . | d4 . d4 f4 . a4 . c5 | a#4 - a4 - g4 - . .
		 a4 . a4 c5 . d5 . c5 | a4 - g4 . f4 g4 - . | f4 g4 a4 f4 - d4 c4 . | d4 - - - . . . .`,
		`d2 d2 d3 d2 d2 d3 d2 d3 | d2 d2 d3 d2 c2 c2 c3 c2 | a#2 a#2 a#3 a#2 a#2 a#3 a#2 a#3 | g2 g2 g3 g2 a2 a2 a3 a2`,
		`x.hhoxh.x.hhoxoh`},
	"hop": {148, 'q',
		`g4 b4 . d5 . b4 e5 - | d5 . b4 g4 - . a4 . | c5 . a4 c5 . e5 d5 . | b4 - - . d4 g4 a4 .
		 b4 . b4 d5 . g5 - e5 | d5 . e5 b4 - . g4 . | a4 b4 c5 a4 . f#4 d4 . | g4 - - . . . . .`,
		`g2 . d3 . g3 . d3 . | e3 . b3 . e3 . b2 . | c3 . g3 . c3 . e3 . | g2 . d3 . d3 . f#3 .`,
		`x.hho.h.x.hxo.hh`},
	"boom": {140, 's',
		`e4 . g4 . a#4 a4 . g4 | e4 . d4 e4 . . b3 . | e4 . g4 . a#4 a4 . d5 | c#5 - a4 . . . . .
		 g4 . a4 . c5 b4 . a4 | f#4 . e4 f#4 . . d4 . | g4 f#4 e4 . b4 . a4 g4 | e4 - - . . . . .`,
		`e2 . e3 e2 . e3 . e2 | e2 . e3 e2 . d3 . b2 | c3 . c4 c3 . c4 . c3 | a2 . a3 a2 . b2 . d3`,
		`x.hxo.h.xxh.o.ho`},
	"kite": {126, 'q',
		`c5 - g4 a4 - c5 d5 - | e5 - - d5 c5 - a4 - | f4 - a4 c5 - a4 g4 - | d5 - - - . . g4 .
		 c5 - d5 e5 - g5 e5 - | d5 - c5 a4 - - g4 a4 | c5 - a4 f4 - g4 a4 - | c5 - - - - - . .`,
		`c3 . g3 c3 . g3 c3 . | a2 . e3 a2 . e3 a2 . | f2 . c3 f2 . c3 f2 . | g2 . d3 g2 . d3 b2 .`,
		`x.h.ohh.x.x.ohho`},
	"snake": {118, 'q',
		`e4 . f4 a4 . b4 a4 - | f4 . e4 . c4 - . . | e4 . f4 a4 . c5 b4 - | a4 - - . e4 f4 . .
		 a4 . b4 c5 . e5 c5 - | b4 . a4 . f4 - . . | f4 . a4 b4 . a4 f4 . | e4 - - . . . . .`,
		`a2 . e3 a2 . a3 e3 . | f2 . c3 f2 . f3 c3 . | a2 . e3 a2 . a3 e3 . | e2 . b2 e2 . e3 b2 .`,
		`x.oh.xh.x.oh.xoh`},
	"race": {152, 's',
		`a4 . c5 . e5 . c5 e5 | d5 - . b4 g4 . b4 . | a4 . c5 . e5 . g5 e5 | d5 - - . e5 d5 b4 .
		 f4 . a4 . c5 . a4 c5 | b4 - . g4 d4 . g4 . | a4 b4 c5 d5 e5 . d5 b4 | a4 - - . . . . .`,
		`a2 a2 a3 a2 a2 a3 a2 a3 | g2 g2 g3 g2 g2 g3 g2 g3 | f2 f2 f3 f2 f2 f3 f2 f3 | e2 e2 e3 e2 e2 e3 e2 e3`,
		`xhohxhohxhohxhoo`},
	"rocket": {112, 'q',
		`d5 - - a4 - - f4 - | g4 - a4 - - - . . | c5 - - g4 - - e4 - | f4 - e4 - d4 - . .
		 d5 - - a4 - - c5 - | b4 - g4 - - - . . | a4 - f4 g4 - a4 c5 - | d5 - - - - - . .`,
		`d2 . a2 d3 . a2 d2 . | g2 . d3 g3 . d3 g2 . | c3 . g3 c4 . g3 c3 . | a2 . e3 a3 . e3 a2 .`,
		`x..ho.h.x.xho..h`},
	"maze": {136, 't',
		`e5 . b4 . g4 . b4 . | c5 . a4 . e4 - . . | d5 . a4 . f#4 . a4 . | b4 - g4 - e4 - . .
		 e5 . g5 . e5 . b4 . | c5 . e5 . c5 - a4 . | b4 . a4 g4 f#4 . d#4 . | e4 - - . . . . .`,
		`e2 . e3 . b2 . e3 . | a2 . a3 . e3 . a3 . | d3 . d4 . a2 . d3 . | b2 . b3 . b2 . d#3 .`,
		`x.h.oxh.x.hxo.hh`},
	"boss": {156, 's',
		`a4 . a4 a#4 . a4 . e4 | a4 . a4 c5 . b4 . a4 | d5 . d5 c5 . a4 . f4 | e4 . f4 e4 . g#4 b4 .`,
		`a2 a2 a3 a2 a2 a3 a2 a2 | a2 a2 a3 a2 a2 a3 a2 a2 | d3 d3 d4 d3 d3 d4 d3 d3 | e2 e2 e3 e2 e2 e3 g#2 b2`,
		`xhhxoxhhxhhxoxoo`},
}
