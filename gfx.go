package main

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// ภาพทุกเกมวาดลงผืน 480x270 แบบพิกเซล แล้วขยายเต็มหน้าต่าง
// ส่วนตัวหนังสือวาดที่ความละเอียดจริงของจอ ภาษาไทยจึงคมทุกขนาด
const (
	W = 480
	H = 270
)

//go:embed assets/ChakraPetch_700Bold.ttf
var fontTTF []byte

var fontSrc *text.GoTextFaceSource

func loadFont() error {
	s, err := text.NewGoTextFaceSource(bytes.NewReader(fontTTF))
	fontSrc = s
	return err
}

func rgb(v uint32) color.RGBA {
	return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255}
}

func alpha(c color.RGBA, a float64) color.RGBA {
	f := func(v uint8) uint8 { return uint8(float64(v) * a) }
	return color.RGBA{f(c.R), f(c.G), f(c.B), f(c.A)}
}

// จานสีเดียวใช้ทุกเกม ตัวอักษรคือรหัสสีในสไปรต์
var pal = map[byte]color.RGBA{
	'k': rgb(0x1b1726), 'w': rgb(0xfbf5ea), 'g': rgb(0x8a8699), 'G': rgb(0x56526b), 'l': rgb(0xc9c6d4),
	'r': rgb(0xe5484d), 'R': rgb(0x9c2740), 'o': rgb(0xf58a3c), 'y': rgb(0xffd166), 'Y': rgb(0xd99a2b),
	'e': rgb(0x58b368), 'E': rgb(0x2b7a4b), 't': rgb(0xa5dd7a), 'b': rgb(0x4a9de0), 'B': rgb(0x2a5fa8),
	'c': rgb(0x8ee3f0), 'p': rgb(0xa35bd0), 'P': rgb(0x62338f), 'n': rgb(0xa8683c), 'N': rgb(0x6b3f2a),
	's': rgb(0xf2c79a), 'm': rgb(0xf58fb5), 'd': rgb(0x2a2438), 'D': rgb(0x3b3350),
}

var (
	cInk   = pal['k']
	cWhite = pal['w']
	cGold  = pal['y']
	cP     = [2]color.RGBA{rgb(0xff6b61), rgb(0xc58bf0)} // สีประจำผู้เล่น 1 และ 2
)

const (
	alLeft = iota
	alCenter
	alRight
)

type textOp struct {
	s      string
	x, y   float64
	size   float64
	col    color.RGBA
	al     int
	shadow bool
}

type Canvas struct {
	px, scr   *ebiten.Image
	scale     float64
	ox, oy    float64
	texts     []textOp
	CX, CY    float64 // กล้อง
	ShX, ShY  float64 // จอสั่น
	white     *ebiten.Image
	discs     map[int]*ebiten.Image
	faceCache map[int]*text.GoTextFace
	quiet     bool // หน้าสรุปผลเปิดอยู่ ไม่ต้องวาดป้ายกลางจอซ้อน
}

func NewCanvas() *Canvas {
	w := ebiten.NewImage(3, 3)
	w.Fill(color.White)
	return &Canvas{px: ebiten.NewImage(W, H), white: w.SubImage(image.Rect(1, 1, 2, 2)).(*ebiten.Image),
		discs: map[int]*ebiten.Image{}, faceCache: map[int]*text.GoTextFace{}}
}

func (c *Canvas) Begin(scr *ebiten.Image) {
	b := scr.Bounds()
	c.scr = scr
	c.scale = math.Min(float64(b.Dx())/W, float64(b.Dy())/H)
	c.ox = math.Floor((float64(b.Dx()) - W*c.scale) / 2)
	c.oy = math.Floor((float64(b.Dy()) - H*c.scale) / 2)
	c.texts = c.texts[:0]
	c.px.Clear()
	c.Cam(0, 0)
	c.ShX, c.ShY = 0, 0
}

func (c *Canvas) Cam(x, y float64) { c.CX, c.CY = math.Round(x), math.Round(y) }

// Flush ส่งชั้นภาพที่วาดอยู่ขึ้นจอ ใช้คั่นก่อนวาดหน้าต่างทับ
func (c *Canvas) Flush() {
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterPixelated}
	op.GeoM.Scale(c.scale, c.scale)
	op.GeoM.Translate(c.ox, c.oy)
	c.scr.DrawImage(c.px, op)
	for _, t := range c.texts {
		c.drawText(t)
	}
	c.texts = c.texts[:0]
	c.px.Clear()
}

func (c *Canvas) face(px int) *text.GoTextFace {
	if px < 4 {
		px = 4
	}
	f := c.faceCache[px]
	if f == nil {
		f = &text.GoTextFace{Source: fontSrc, Size: float64(px), Language: langTag()}
		c.faceCache[px] = f
	}
	return f
}

func (c *Canvas) drawText(t textOp) {
	f := c.face(int(math.Round(t.size * c.scale)))
	x, y := c.ox+t.x*c.scale, c.oy+t.y*c.scale
	w, _ := text.Measure(t.s, f, 0)
	switch t.al {
	case alCenter:
		x -= w / 2
	case alRight:
		x -= w
	}
	x = math.Round(x)
	y = math.Round(y - f.Metrics().HAscent)
	put := func(dx, dy float64, col color.RGBA) {
		op := &text.DrawOptions{}
		op.GeoM.Translate(x+dx, y+dy)
		op.ColorScale.ScaleWithColor(col)
		text.Draw(c.scr, t.s, f, op)
	}
	if t.shadow {
		d := math.Max(1, math.Round(c.scale*t.size/14))
		for _, o := range [][2]float64{{-d, 0}, {d, 0}, {0, -d}, {-d, -d}, {d, -d}, {-d, d}, {d, d}, {0, 2 * d}} {
			put(o[0], o[1], cInk)
		}
	}
	put(0, 0, t.col)
}

// Text วางตัวหนังสือ y คือเส้นฐานของตัวอักษร พิกัดไม่ขึ้นกับกล้อง
func (c *Canvas) Text(s string, x, y, size float64, col color.RGBA, al int) {
	c.texts = append(c.texts, textOp{s, x, y, size, col, al, true})
}

func (c *Canvas) Plain(s string, x, y, size float64, col color.RGBA, al int) {
	c.texts = append(c.texts, textOp{s, x, y, size, col, al, false})
}

func (c *Canvas) TextW(s string, size float64) float64 {
	w, _ := text.Measure(s, c.face(int(math.Round(size*c.scale))), 0)
	return w / c.scale
}

func (c *Canvas) sx(x float64) float64 { return math.Round(x-c.CX) + c.ShX }
func (c *Canvas) sy(y float64) float64 { return math.Round(y-c.CY) + c.ShY }

func (c *Canvas) Rect(x, y, w, h float64, col color.RGBA) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(math.Round(w), math.Round(h))
	op.GeoM.Translate(c.sx(x), c.sy(y))
	op.ColorScale.ScaleWithColor(col)
	c.px.DrawImage(c.white, op)
}

func (c *Canvas) Frame(x, y, w, h float64, col color.RGBA) {
	c.Rect(x, y, w, 1, col)
	c.Rect(x, y+h-1, w, 1, col)
	c.Rect(x, y, 1, h, col)
	c.Rect(x+w-1, y, 1, h, col)
}

// Panel กล่องมุมตัดแบบพิกเซล
func (c *Canvas) Panel(x, y, w, h float64, fill, edge color.RGBA) {
	c.Rect(x+2, y, w-4, h, edge)
	c.Rect(x, y+2, w, h-4, edge)
	c.Rect(x+1, y+1, w-2, h-2, edge)
	c.Rect(x+3, y+2, w-6, h-4, fill)
	c.Rect(x+2, y+3, w-4, h-6, fill)
}

func (c *Canvas) Disc(x, y, r float64, col color.RGBA) {
	n := int(math.Round(r))
	if n < 1 {
		n = 1
	}
	im := c.discs[n]
	if im == nil {
		d := 2*n + 1
		src := image.NewRGBA(image.Rect(0, 0, d, d))
		for j := 0; j < d; j++ {
			for i := 0; i < d; i++ {
				dx, dy := i-n, j-n
				if dx*dx+dy*dy <= n*n+n/2 {
					src.Set(i, j, color.White)
				}
			}
		}
		im = ebiten.NewImageFromImage(src)
		c.discs[n] = im
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(c.sx(x)-float64(n), c.sy(y)-float64(n))
	op.ColorScale.ScaleWithColor(col)
	c.px.DrawImage(im, op)
}

func (c *Canvas) Line(x0, y0, x1, y1 float64, col color.RGBA) {
	n := int(math.Max(math.Abs(x1-x0), math.Abs(y1-y0))) + 1
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n)
		c.Rect(x0+(x1-x0)*t, y0+(y1-y0)*t, 1, 1, col)
	}
}

type SprOp struct {
	Flip  bool
	Rot   int     // จำนวนครั้งที่หมุน 90 องศาตามเข็ม
	Ang   float64 // หมุนอิสระ (เรเดียน)
	Scale float64
	Flash bool // ขาวทั้งตัวตอนโดนยิง
	Alpha float64
	SY    float64 // ยืดหดแนวตั้ง ยึดขอบล่าง
}

// Spr วาดสไปรต์โดยให้ x,y เป็นกึ่งกลางภาพ
func (c *Canvas) Spr(name string, x, y float64, o SprOp) {
	im := spr(name)
	b := im.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-w/2, -h/2)
	if o.Flip {
		op.GeoM.Scale(-1, 1)
	}
	if o.SY != 0 {
		op.GeoM.Translate(0, -h/2)
		op.GeoM.Scale(2-o.SY, o.SY)
		op.GeoM.Translate(0, h/2)
	}
	if o.Scale != 0 {
		op.GeoM.Scale(o.Scale, o.Scale)
	}
	switch o.Rot & 3 {
	case 1:
		op.GeoM.Concat(geom(0, -1, 1, 0))
	case 2:
		op.GeoM.Scale(-1, -1)
	case 3:
		op.GeoM.Concat(geom(0, 1, -1, 0))
	}
	if o.Ang != 0 {
		op.GeoM.Rotate(o.Ang)
	}
	hx, hy := w/2, h/2
	if o.Rot&1 == 1 {
		hx, hy = hy, hx
	}
	if o.Ang == 0 && o.Scale == 0 && o.SY == 0 {
		op.GeoM.Translate(c.sx(x-hx)+hx, c.sy(y-hy)+hy)
	} else {
		op.GeoM.Translate(c.sx(x), c.sy(y))
	}
	if o.Flash {
		op.ColorScale.Scale(0, 0, 0, 1)
		im = sprWhite(name)
		op.ColorScale.Reset()
	}
	if o.Alpha != 0 {
		op.ColorScale.ScaleAlpha(float32(o.Alpha))
	}
	c.px.DrawImage(im, op)
}

func geom(a, b, cc, d float64) ebiten.GeoM {
	var g ebiten.GeoM
	g.SetElement(0, 0, a)
	g.SetElement(0, 1, b)
	g.SetElement(1, 0, cc)
	g.SetElement(1, 1, d)
	return g
}

// ---------- เศษอนุภาค ใช้แค่ตกแต่ง ไม่มีผลกับกติกา ----------

type Part struct {
	x, y, vx, vy, g float64
	life, max       int
	size            float64
	col             color.RGBA
	txt             string
}

type Parts struct {
	p []Part
	r RNG
}

func (ps *Parts) Burst(x, y float64, n int, speed float64, cols string) {
	for i := 0; i < n; i++ {
		a := ps.r.F() * 2 * math.Pi
		v := speed * (0.3 + ps.r.F()*0.7)
		l := 14 + ps.r.N(16)
		ps.p = append(ps.p, Part{x: x, y: y, vx: math.Cos(a) * v, vy: math.Sin(a) * v, g: 0.04, life: l, max: l,
			size: 1 + float64(ps.r.N(3)), col: pal[cols[ps.r.N(len(cols))]]})
	}
}

func (ps *Parts) Pop(x, y float64, s string, col color.RGBA) {
	ps.p = append(ps.p, Part{x: x, y: y, vy: -0.5, life: 45, max: 45, col: col, txt: s})
}

func (ps *Parts) Step() {
	k := 0
	for _, p := range ps.p {
		p.x += p.vx
		p.y += p.vy
		p.vy += p.g
		p.life--
		if p.life > 0 {
			ps.p[k] = p
			k++
		}
	}
	ps.p = ps.p[:k]
}

func (ps *Parts) Draw(c *Canvas) {
	for _, p := range ps.p {
		if p.txt != "" {
			c.Text(p.txt, p.x-c.CX, p.y-c.CY, 8, p.col, alCenter)
			continue
		}
		s := p.size
		if p.life < p.max/3 {
			s = 1
		}
		c.Rect(p.x-s/2, p.y-s/2, s, s, p.col)
	}
}

// ---------- ตัวสุ่มแบบกำหนดเมล็ดได้ เกมเดินซ้ำได้เหมือนเดิมทุกครั้ง ----------

type RNG struct{ s uint64 }

func (r *RNG) next() uint64 {
	if r.s == 0 {
		r.s = 0x9E3779B97F4A7C15
	}
	r.s ^= r.s << 13
	r.s ^= r.s >> 7
	r.s ^= r.s << 17
	return r.s
}
func (r *RNG) N(n int) int { return int(r.next()>>33) % n }
func (r *RNG) F() float64  { return float64(r.next()>>40) / (1 << 24) }

func clamp(v, a, b float64) float64 { return math.Max(a, math.Min(b, v)) }
func abs(v float64) float64         { return math.Abs(v) }
func approach(v, to, d float64) float64 {
	if v < to {
		return math.Min(v+d, to)
	}
	return math.Max(v-d, to)
}
func sgn(v float64) float64 {
	if v < 0 {
		return -1
	}
	if v > 0 {
		return 1
	}
	return 0
}
