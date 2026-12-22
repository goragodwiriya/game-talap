package main

import (
	"image"
	"math"
	"runtime"
	"sort"
	"sync"
	"sync/atomic"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------- เครื่องวาด: รูปทรงคณิตศาสตร์ (ระยะถึงขอบ) + แสงเงา ----------
// วาดครั้งเดียวตอนเปิดเกมที่ความละเอียดเท่าไรก็ได้ แล้วเก็บเป็นภาพ

type S struct {
	f              func(x, y float64) float64
	x0, y0, x1, y1 float64
}

func circ(x, y, r float64) S {
	return S{func(a, b float64) float64 { return math.Hypot(a-x, b-y) - r }, x - r, y - r, x + r, y + r}
}

func ell(x, y, rx, ry, rot float64) S {
	c, s := math.Cos(rot), math.Sin(rot)
	m := math.Max(rx, ry)
	return S{func(a, b float64) float64 {
		a, b = a-x, b-y
		a, b = a*c+b*s, b*c-a*s
		k0 := math.Hypot(a/rx, b/ry)
		k1 := math.Hypot(a/(rx*rx), b/(ry*ry))
		if k1 == 0 {
			return -math.Min(rx, ry)
		}
		return k0 * (k0 - 1) / k1
	}, x - m, y - m, x + m, y + m}
}

// limb แท่งปลายมน โคนกับปลายหนาไม่เท่ากันได้
func limb(ax, ay, bx, by, ra, rb float64) S {
	r := math.Max(ra, rb)
	dx, dy := bx-ax, by-ay
	l := dx*dx + dy*dy
	return S{func(x, y float64) float64 {
		t := clamp(((x-ax)*dx+(y-ay)*dy)/l, 0, 1)
		return math.Hypot(x-ax-dx*t, y-ay-dy*t) - (ra + (rb-ra)*t)
	}, math.Min(ax, bx) - r, math.Min(ay, by) - r, math.Max(ax, bx) + r, math.Max(ay, by) + r}
}

func box(x, y, hx, hy, r float64) S {
	return S{func(a, b float64) float64 {
		dx, dy := math.Abs(a-x)-hx+r, math.Abs(b-y)-hy+r
		return math.Hypot(math.Max(dx, 0), math.Max(dy, 0)) + math.Min(math.Max(dx, dy), 0) - r
	}, x - hx, y - hy, x + hx, y + hy}
}

func poly(r float64, pt ...float64) S {
	n := len(pt) / 2
	s := S{x0: 1e9, y0: 1e9, x1: -1e9, y1: -1e9}
	for i := 0; i < n; i++ {
		s.x0, s.x1 = math.Min(s.x0, pt[2*i]-r), math.Max(s.x1, pt[2*i]+r)
		s.y0, s.y1 = math.Min(s.y0, pt[2*i+1]-r), math.Max(s.y1, pt[2*i+1]+r)
	}
	s.f = func(x, y float64) float64 {
		d, sg := 1e18, 1.0
		for i, j := 0, n-1; i < n; j, i = i, i+1 {
			ax, ay, bx, by := pt[2*i], pt[2*i+1], pt[2*j], pt[2*j+1]
			ex, ey, wx, wy := bx-ax, by-ay, x-ax, y-ay
			t := clamp((wx*ex+wy*ey)/(ex*ex+ey*ey), 0, 1)
			qx, qy := wx-ex*t, wy-ey*t
			d = math.Min(d, qx*qx+qy*qy)
			a, b, c := y >= ay, y < by, ex*wy > ey*wx
			if a == b && b == c {
				sg = -sg
			}
		}
		return sg*math.Sqrt(d) - r
	}
	return s
}

func (a S) box(b S) S {
	return S{nil, math.Min(a.x0, b.x0), math.Min(a.y0, b.y0), math.Max(a.x1, b.x1), math.Max(a.y1, b.y1)}
}

// join รวมรูปทรงแบบรอยต่อนุ่ม k คือความนุ่ม
func join(k float64, ss ...S) S {
	r := ss[0]
	for _, b := range ss[1:] {
		a, b := r, b
		r = a.box(b)
		r.f = func(x, y float64) float64 {
			p, q := a.f(x, y), b.f(x, y)
			if k <= 0 {
				return math.Min(p, q)
			}
			h := math.Max(k-math.Abs(p-q), 0) / k
			return math.Min(p, q) - h*h*k/4
		}
	}
	return r
}

func cut(a, b S) S {
	r := a
	r.f = func(x, y float64) float64 { return math.Max(a.f(x, y), -b.f(x, y)) }
	return r
}

func both(a, b S) S {
	r := a
	r.f = func(x, y float64) float64 { return math.Max(a.f(x, y), b.f(x, y)) }
	return r
}

func rough(a S, amp, freq float64) S {
	r := a
	r.f = func(x, y float64) float64 { return a.f(x, y) + (vnoise(x*freq, y*freq)-0.5)*2*amp }
	r.x0, r.y0, r.x1, r.y1 = a.x0-amp, a.y0-amp, a.x1+amp, a.y1+amp
	return r
}

func hash2(x, y int) float64 {
	h := uint32(x)*374761393 + uint32(y)*668265263
	h = (h ^ h>>13) * 1274126177
	return float64(h^h>>16) / 4294967295
}

func vnoise(x, y float64) float64 {
	fx, fy := math.Floor(x), math.Floor(y)
	u, v := x-fx, y-fy
	u, v = u*u*(3-2*u), v*v*(3-2*v)
	i, j := int(fx), int(fy)
	a := hash2(i, j)*(1-u) + hash2(i+1, j)*u
	b := hash2(i, j+1)*(1-u) + hash2(i+1, j+1)*u
	return a*(1-v) + b*v
}

type F3 [3]float64

func hx(v uint32) F3 {
	return F3{float64(v>>16&255) / 255, float64(v>>8&255) / 255, float64(v&255) / 255}
}

func (a F3) mix(b F3, t float64) F3 {
	return F3{a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t, a[2] + (b[2]-a[2])*t}
}

// Mat วัสดุ: สีเงา สีหลัก สีสว่าง
type Mat struct {
	lo, mid, hi F3
	puff        float64 // ความนูน 0 = แบน
	spec        float64 // แสงสะท้อน
	tex         float64 // ลายในเนื้อ
	a           float64 // ความทึบ 0 = ทึบเต็ม
}

func mt(lo, mid, hi uint32, puff float64) Mat {
	return Mat{lo: hx(lo), mid: hx(mid), hi: hx(hi), puff: puff}
}
func (m Mat) Spec(v float64) Mat { m.spec = v; return m }
func (m Mat) Tex(v float64) Mat  { m.tex = v; return m }
func (m Mat) A(v float64) Mat    { m.a = v; return m }
func (m Mat) Haze(c F3, t float64) Mat {
	m.lo, m.mid, m.hi = m.lo.mix(c, t), m.mid.mix(c, t), m.hi.mix(c, t)
	return m
}

type Paint struct {
	w, h   int
	res    float64
	ox, oy float64
	pix    []float32
	wrap   float64 // ความกว้างที่วนต่อกันได้ 0 = ไม่วน
	rot    int     // หมุนรูปทรงทีละ 90 องศา แสงยังมาทางเดิม
}

func newPaint(x0, y0, x1, y1, res float64) *Paint {
	w, h := int(math.Ceil((x1-x0)*res)), int(math.Ceil((y1-y0)*res))
	return &Paint{w: w, h: h, res: res, ox: x0, oy: y0, pix: make([]float32, w*h*4)}
}

func (p *Paint) Add(s S, m Mat) {
	s = s.turn(p.rot)
	if p.wrap > 0 {
		for _, o := range []float64{-p.wrap, p.wrap} {
			if s.x0+o < p.ox+float64(p.w)/p.res+8 && s.x1+o > p.ox-8 {
				f := s.f
				p.add(S{func(x, y float64) float64 { return f(x-o, y) }, s.x0 + o, s.y0, s.x1 + o, s.y1}, m)
			}
		}
	}
	p.add(s, m)
}

func (p *Paint) add(s S, m Mat) {
	pad := 1.5 / p.res
	x0, y0 := max(0, int((s.x0-pad-p.ox)*p.res)), max(0, int((s.y0-pad-p.oy)*p.res))
	x1, y1 := min(p.w, int((s.x1+pad-p.ox)*p.res)+1), min(p.h, int((s.y1+pad-p.oy)*p.res)+1)
	if x0 >= x1 || y0 >= y1 {
		return
	}
	al := m.a
	if al == 0 {
		al = 1
	}
	var wg sync.WaitGroup
	n := runtime.NumCPU()
	if (x1-x0)*(y1-y0) < 4000 {
		n = 1
	}
	for k := 0; k < n; k++ {
		wg.Add(1)
		go func(k int) {
			defer wg.Done()
			for j := y0 + k; j < y1; j += n {
				y := p.oy + (float64(j)+0.5)/p.res
				for i := x0; i < x1; i++ {
					x := p.ox + (float64(i)+0.5)/p.res
					q := p.pix[(j*p.w+i)*4:]
					d := s.f(x, y)
					cov := clamp(0.5-d*p.res, 0, 1)
					if cov == 0 {
						continue
					}
					over(q, p.shade(s, m, x, y, d), cov*al)
				}
			}
		}(k)
	}
	wg.Wait()
}

func over(q []float32, c F3, a float64) {
	for k := 0; k < 3; k++ {
		q[k] = float32(c[k]*a) + q[k]*float32(1-a)
	}
	q[3] = float32(a) + q[3]*float32(1-a)
}

func (p *Paint) shade(s S, m Mat, x, y, d float64) F3 {
	e := 0.6 / p.res
	gx, gy := s.f(x+e, y)-d, s.f(x, y+e)-d
	if g := math.Hypot(gx, gy); g > 0 {
		gx, gy = gx/g, gy/g
	}
	n := 0.0
	if m.tex > 0 {
		n = (vnoise(x*0.55, y*0.55)*0.6 + vnoise(x*1.7, y*1.7)*0.4 - 0.5) * m.tex
	}
	v, sp := 0.0, 0.0
	if m.puff > 0 {
		t := clamp(-d/m.puff, 0, 1)
		nz := math.Sqrt(t * (2 - t))
		nx, ny := gx*(1-t), gy*(1-t)
		l := nx*-0.46 + ny*-0.66 + nz*0.6
		v = l*0.62 + 0.3
		if b := nx*0.6 + ny*0.75; b > 0.55 { // แสงสะท้อนจากพื้น
			v += (b - 0.55) * 0.45
		}
		sp = math.Pow(math.Max(0, nx*-0.36+ny*-0.52+nz*0.78), 34) * m.spec
	} else {
		v = 0.78 - 0.56*clamp((y-s.y0)/(s.y1-s.y0+0.01), 0, 1)
	}
	v = clamp(v+n, 0, 1)
	var c F3
	if v < 0.5 {
		c = m.lo.mix(m.mid, v*2)
	} else {
		c = m.mid.mix(m.hi, v*2-1)
	}
	return c.mix(F3{1, 1, 0.97}, clamp(sp, 0, 0.9))
}

func (p *Paint) image() *image.RGBA {
	im := image.NewRGBA(image.Rect(0, 0, p.w, p.h))
	for i, v := range p.pix {
		im.Pix[i] = uint8(clamp(float64(v), 0, 1)*255 + 0.5)
	}
	return im
}

// turn หมุนรูปทรงรอบจุด 0,0 ตามเข็มนาฬิกาทีละ 90 องศา
func (a S) turn(n int) S {
	for ; n > 0; n-- {
		f := a.f
		a = S{func(x, y float64) float64 { return f(y, -x) }, -a.y1, a.x0, -a.y0, a.x1}
	}
	return a
}

// ---------- คลังภาพ ----------
// แต่ละภาพลงทะเบียนวิธีวาดไว้ก่อน แล้วค่อยวาดจริงตอนใช้ครั้งแรก
// prewarm วาดล่วงหน้าในเบื้องหลัง จะได้ไม่สะดุดตอนเข้าเกม

// Art ภาพที่วาดเสร็จแล้ว พร้อมจุดหมุน (หน่วยเกม)
type Art struct {
	im     *ebiten.Image
	res    float64
	ax, ay float64
}

type artDef struct {
	x0, y0, x1, y1, res, wrap float64
	rot                       int
	f                         func(p *Paint)
	mu                        sync.Mutex
	im                        *image.RGBA
	art                       *Art
}

var defs = map[string]*artDef{}

func (d *artDef) build() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.im != nil || d.art != nil {
		return
	}
	p := newPaint(d.x0, d.y0, d.x1, d.y1, d.res)
	p.wrap, p.rot = d.wrap, d.rot
	d.f(p)
	d.im = p.image()
}

// get ใช้จากเธรดวาดภาพเท่านั้น
func (d *artDef) get() *Art {
	if d.art == nil {
		d.build()
		d.mu.Lock()
		d.art = &Art{ebiten.NewImageFromImage(d.im), d.res, -d.x0, -d.y0}
		d.im = nil
		d.mu.Unlock()
	}
	return d.art
}

func (d *artDef) free() {
	d.mu.Lock()
	if d.art != nil {
		d.art.im.Deallocate()
	}
	d.art, d.im = nil, nil
	d.mu.Unlock()
}

const artRes = 6.0

// def ลงทะเบียนภาพ เผื่อขอบไว้ 1 หน่วยให้ขอบเนียน
func def(name string, x0, y0, x1, y1 float64, f func(p *Paint)) {
	defs[name] = &artDef{x0: x0 - 1, y0: y0 - 1, x1: x1 + 1, y1: y1 + 1, res: artRes, f: f}
}

// defRot ภาพมองจากด้านบน หันได้สี่ทิศ 0 ขึ้น 1 ขวา 2 ลง 3 ซ้าย
func defRot(name string, r float64, f func(p *Paint)) {
	for k := 0; k < 4; k++ {
		def(name+"^"+string(rune('0'+k)), -r, -r, r, r, f)
		defs[name+"^"+string(rune('0'+k))].rot = k
	}
}

func getArt(name string) *Art {
	d := defs[name]
	if d == nil {
		panic("ไม่มีภาพ " + name)
	}
	return d.get()
}

// warming จำนวนงานวาดเบื้องหลังที่ยังไม่เสร็จ
var warming atomic.Int32

// prewarm วาดภาพในเบื้องหลังตามรายชื่อ ถ้าไม่ระบุคือภาพเล็กทั้งหมด
func prewarm(names ...string) {
	if len(names) == 0 {
		for n, d := range defs {
			if (d.x1-d.x0)*(d.y1-d.y0) < 12000 {
				names = append(names, n)
			}
		}
		sort.Strings(names)
	}
	ch := make(chan *artDef, len(names))
	for _, n := range names {
		ch <- defs[n]
	}
	close(ch)
	for k := 0; k < max(1, runtime.NumCPU()-1); k++ {
		warming.Add(1)
		go func() {
			defer warming.Add(-1)
			for d := range ch {
				d.build()
			}
		}()
	}
}
