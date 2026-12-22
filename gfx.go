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

// ทุกเกมคิดพิกัดเป็นผืน 480x270 แต่วาดที่ความละเอียดจริงของจอ ภาพและตัวหนังสือจึงคมทุกขนาด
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

// จานสีเดียวใช้ทุกเกม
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

// Canvas วาดตรงที่ความละเอียดจริงของจอ พิกัดทุกอย่างเป็นหน่วยเกม 480x270
type Canvas struct {
	scr       *ebiten.Image // เฉพาะพื้นที่เกม ไม่รวมแถบดำ
	scale     float64
	ox, oy    float64
	texts     []textOp
	CX, CY    float64 // กล้อง
	Z         float64 // ซูม
	ShX, ShY  float64 // จอสั่น
	white     *ebiten.Image
	glow, bar *ebiten.Image
	dot       *ebiten.Image
	faceCache map[int]*text.GoTextFace
	rr        *ebiten.Shader
	back      *ebiten.Image
	lite      bool // เครื่องวาดไม่ทัน ลดแสงกับความละเอียดฉากหลัง
	who       int  // จำนวนคนเล่นตอนนี้ plDuo plSolo plCPU ใช้เลือกป้ายที่จะวาด
	quiet     bool // หน้าสรุปผลเปิดอยู่ ไม่ต้องวาดป้ายกลางจอซ้อน
}

// rrShader กล่องมุมมน ไล่สี มีขอบ หรือเบลอเป็นเงา
var rrShader = []byte(`//kage:unit pixels
package main

var Pos vec2
var Half vec2
var Rad float
var Bw float
var Soft float
var Top vec4
var Bot vec4
var Edge vec4

func Fragment(dst vec4, src vec2, col vec4) vec4 {
	p := dst.xy - imageDstOrigin() - Pos
	q := abs(p) - Half + vec2(Rad)
	d := length(max(q, vec2(0))) + min(max(q.x, q.y), 0) - Rad
	t := clamp((p.y+Half.y)/(2*Half.y), 0, 1)
	c := mix(Top, Bot, t)
	if Bw > 0 {
		e := Edge * mix(1.18, 0.82, t)
		e.a = Edge.a
		c = mix(c, e, clamp(d+Bw+0.5, 0, 1))
	}
	if Soft > 0 {
		a := clamp(0.5-d/Soft, 0, 1)
		return c * (a * a)
	}
	return c * clamp(0.5-d, 0, 1)
}
`)

func NewCanvas() *Canvas {
	w := ebiten.NewImage(3, 3)
	w.Fill(color.White)
	c := &Canvas{white: w.SubImage(image.Rect(1, 1, 2, 2)).(*ebiten.Image), faceCache: map[int]*text.GoTextFace{}, Z: 1}
	const n = 128
	mk := func(w, h int, f func(x, y float64) float64) *ebiten.Image {
		pix := make([]byte, w*h*4)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				v := uint8(clamp(f((float64(x)+0.5)/float64(w)*2-1, (float64(y)+0.5)/float64(h)*2-1), 0, 1) * 255)
				for k := 0; k < 4; k++ {
					pix[(y*w+x)*4+k] = v
				}
			}
		}
		im := ebiten.NewImage(w, h)
		im.WritePixels(pix)
		return im
	}
	c.glow = mk(n, n, func(x, y float64) float64 { v := math.Max(0, 1-math.Hypot(x, y)); return v * v })
	c.dot = mk(n, n, func(x, y float64) float64 { return (1 - 0.03 - math.Hypot(x, y)) * 64 })
	c.bar = mk(8, 64, func(x, y float64) float64 { return (0.9 - math.Abs(y)) * 12 })
	var err error
	if c.rr, err = ebiten.NewShader(rrShader); err != nil {
		panic(err)
	}
	return c
}

func (c *Canvas) Begin(scr *ebiten.Image) {
	b := scr.Bounds()
	c.scale = math.Min(float64(b.Dx())/W, float64(b.Dy())/H)
	c.ox = math.Floor((float64(b.Dx()) - W*c.scale) / 2)
	c.oy = math.Floor((float64(b.Dy()) - H*c.scale) / 2)
	c.scr = scr.SubImage(image.Rect(int(c.ox), int(c.oy), int(math.Ceil(c.ox+W*c.scale)), int(math.Ceil(c.oy+H*c.scale)))).(*ebiten.Image)
	c.texts = c.texts[:0]
	c.Cam(0, 0)
	c.ShX, c.ShY = 0, 0
}

func (c *Canvas) Cam(x, y float64) { c.CX, c.CY, c.Z = x, y, 1 }

// Flush วาดตัวหนังสือที่ค้างอยู่ ใช้คั่นก่อนวาดหน้าต่างทับ
func (c *Canvas) Flush() {
	for _, t := range c.texts {
		c.drawText(t)
	}
	c.texts = c.texts[:0]
}

// Back วาดฉากหลังลงผืนที่ละเอียดน้อยกว่าจอ แล้วขยายมาวางทีเดียว
// ฉากไกลเป็นภาพนุ่มอยู่แล้วจึงไม่เห็นความต่าง แต่การ์ดจอทำงานน้อยลงมาก
func (c *Canvas) Back(f func()) {
	k := math.Min(c.scale, 2.7)
	if c.lite {
		k *= 0.5
	}
	w, h := int(math.Ceil(W*k)), int(math.Ceil(H*k))
	if c.back == nil || c.back.Bounds().Dx() != w || c.back.Bounds().Dy() != h {
		if c.back != nil {
			c.back.Deallocate()
		}
		c.back = ebiten.NewImage(w, h)
	}
	scr, sc, ox, oy := c.scr, c.scale, c.ox, c.oy
	c.scr, c.scale, c.ox, c.oy = c.back, k, 0, 0
	f()
	c.scr, c.scale, c.ox, c.oy = scr, sc, ox, oy
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear, Blend: ebiten.BlendCopy}
	op.GeoM.Translate(-float64(w)/2, -float64(h)/2)
	op.GeoM.Scale(sc/k*1.004, sc/k*1.004)
	op.GeoM.Translate(ox+W*sc/2, oy+H*sc/2)
	scr.DrawImage(c.back, op)
}

// Clip วาดเฉพาะในกรอบนี้ ใช้กับภาพย่อบนตลับ
func (c *Canvas) Clip(x, y, w, h float64, f func()) {
	old := c.scr
	c.scr = old.SubImage(image.Rect(int(c.X(x)), int(c.Y(y)), int(math.Ceil(c.X(x+w))), int(math.Ceil(c.Y(y+h))))).(*ebiten.Image)
	f()
	c.scr = old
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
		d := math.Max(1, c.scale*(0.35+t.size/26))
		for i := 0; i < 10; i++ { // ขอบมนรอบตัวอักษร
			a := float64(i) * math.Pi / 5
			put(math.Cos(a)*d, math.Sin(a)*d+d*0.35, cInk)
		}
		put(0, d*1.9, alpha(cInk, 0.6))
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

func (c *Canvas) K() float64          { return c.scale * c.Z }
func (c *Canvas) X(x float64) float64 { return c.ox + ((x-c.CX)*c.Z+c.ShX)*c.scale }
func (c *Canvas) Y(y float64) float64 { return c.oy + ((y-c.CY)*c.Z+c.ShY)*c.scale }

func (c *Canvas) Rect(x, y, w, h float64, col color.RGBA) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(w*c.K(), h*c.K())
	op.GeoM.Translate(c.X(x), c.Y(y))
	op.ColorScale.ScaleWithColor(col)
	c.scr.DrawImage(c.white, op)
}

func f4(c color.RGBA) []float32 {
	return []float32{float32(c.R) / 255, float32(c.G) / 255, float32(c.B) / 255, float32(c.A) / 255}
}

// Box กล่องมุมมนไล่สีบนลงล่าง bw คือความหนาขอบ soft คือความฟุ้ง (ใช้เป็นเงา)
func (c *Canvas) Box(x, y, w, h, r float64, top, bot color.RGBA, bw float64, edge color.RGBA, soft float64) {
	k := c.K()
	pad := 2 + soft*k
	op := &ebiten.DrawRectShaderOptions{}
	X, Y := math.Floor(c.X(x)-pad), math.Floor(c.Y(y)-pad)
	op.GeoM.Translate(X, Y)
	b := c.scr.Bounds().Min
	op.Uniforms = map[string]any{
		"Pos":  []float32{float32(c.X(x+w/2)) - float32(b.X), float32(c.Y(y+h/2)) - float32(b.Y)},
		"Half": []float32{float32(w * k / 2), float32(h * k / 2)}, "Rad": float32(math.Min(r, math.Min(w, h)/2) * k),
		"Bw": float32(bw * k), "Soft": float32(soft * k), "Top": f4(top), "Bot": f4(bot), "Edge": f4(edge),
	}
	c.scr.DrawRectShader(int(w*k+2*pad)+2, int(h*k+2*pad)+2, c.rr, op)
}

func tone(c color.RGBA, k float64) color.RGBA {
	f := func(v uint8) uint8 {
		if k > 1 {
			return uint8(float64(v) + (float64(c.A)-float64(v))*(k-1))
		}
		return uint8(float64(v) * k)
	}
	return color.RGBA{f(c.R), f(c.G), f(c.B), c.A}
}

// Panel แผ่นนูนมุมมนมีเงา
func (c *Canvas) Panel(x, y, w, h float64, fill, edge color.RGBA) {
	r := math.Min(7, h*0.42)
	c.Box(x+0.5, y+2, w-1, h, r, alpha(cInk, 0.55), alpha(cInk, 0.55), 0, cInk, 4)
	c.Box(x, y, w, h, r, tone(fill, 1.22), tone(fill, 0.78), 1.3, edge, 0)
	c.Box(x+2.6, y+2, w-5.2, h*0.36, r*0.7, alpha(cWhite, 0.20), alpha(cWhite, 0.03), 0, cInk, 0)
}

func (c *Canvas) stamp(im *ebiten.Image, x, y, rx, ry, ang float64, col color.RGBA, add bool) {
	b := im.Bounds()
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-float64(b.Dx())/2, -float64(b.Dy())/2)
	op.GeoM.Scale(2*rx*c.K()/float64(b.Dx()), 2*ry*c.K()/float64(b.Dy()))
	op.GeoM.Rotate(ang)
	op.GeoM.Translate(c.X(x), c.Y(y))
	op.ColorScale.ScaleWithColor(col)
	if add {
		op.Blend = ebiten.BlendLighter
	}
	c.scr.DrawImage(im, op)
}

func (c *Canvas) Disc(x, y, r float64, col color.RGBA) { c.stamp(c.dot, x, y, r, r, 0, col, false) }

// Glow แสงฟุ้งบวกทับภาพ
func (c *Canvas) Glow(x, y, r float64, col color.RGBA, a float64) {
	if c.lite && r*c.Z > 90 {
		return
	}
	c.stamp(c.glow, x, y, r, r, 0, alpha(col, a), true)
}

// Shade เงานุ่มใต้ตัวละคร
func (c *Canvas) Shade(x, y, rx, ry, a float64) {
	c.stamp(c.glow, x, y, rx*1.5, ry*1.5, 0, alpha(cInk, a), false)
}

func (c *Canvas) Line(x0, y0, x1, y1, w float64, col color.RGBA) {
	c.stamp(c.bar, (x0+x1)/2, (y0+y1)/2, math.Hypot(x1-x0, y1-y0)/2, w/2, math.Atan2(y1-y0, x1-x0), col, false)
}

type SprOp struct {
	Flip   bool
	Rot    int     // ทิศของภาพมองจากด้านบน
	Ang    float64 // หมุนอิสระ (เรเดียน)
	Scale  float64
	Flash  bool // สว่างวาบตอนโดนยิง
	Alpha  float64
	SX, SY float64 // ยืดหด
	Add    bool
	Tint   color.RGBA
}

// Spr วาดภาพโดยให้จุดหมุนของภาพอยู่ที่ x,y
func (c *Canvas) Spr(name string, x, y float64, o SprOp) {
	if c.lite && (name == "vig" || name == "ray") {
		return
	}
	if defs[name] == nil {
		name += "^" + string(rune('0'+o.Rot&3))
	}
	c.Art(getArt(name), x, y, o)
}

func (c *Canvas) Art(a *Art, x, y float64, o SprOp) {
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-a.ax*a.res, -a.ay*a.res)
	s := c.K() / a.res
	if o.Scale != 0 {
		s *= o.Scale
	}
	sx, sy := s, s
	if o.SX != 0 {
		sx *= o.SX
	}
	if o.SY != 0 {
		sy *= o.SY
	}
	if o.Flip {
		sx = -sx
	}
	op.GeoM.Scale(sx, sy)
	if o.Ang != 0 {
		op.GeoM.Rotate(o.Ang)
	}
	op.GeoM.Translate(c.X(x), c.Y(y))
	if o.Tint.A != 0 {
		op.ColorScale.ScaleWithColor(o.Tint)
	}
	if o.Alpha != 0 {
		op.ColorScale.ScaleAlpha(float32(o.Alpha))
	}
	if o.Add {
		op.Blend = ebiten.BlendLighter
	}
	c.scr.DrawImage(a.im, op)
	if o.Flash {
		op.ColorScale.Scale(0.9, 0.9, 0.9, 1)
		op.Blend = ebiten.BlendLighter
		c.scr.DrawImage(a.im, op)
	}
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
			c.Text(p.txt, (p.x-c.CX)*c.Z, (p.y-c.CY)*c.Z, 9, p.col, alCenter)
			continue
		}
		t := float64(p.life) / float64(p.max)
		s := (0.5 + p.size*0.55) * math.Min(1, t*1.6)
		c.Glow(p.x, p.y, s*2.6, p.col, 0.35*t)
		c.Disc(p.x, p.y, s, p.col)
		c.Disc(p.x-s*0.25, p.y-s*0.3, s*0.4, alpha(cWhite, 0.6))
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
