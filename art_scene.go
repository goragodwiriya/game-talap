package main

import (
	"fmt"
	"image/color"
	"math"
)

// ---------- ฉากหลังและพื้นตามธีม ----------
// 0 สวนยามเช้า 1 คลองบัว 2 ป่ากลางคืน 3 ผาตะวันตก 4 เมืองบนเมฆ
// 5 ทุ่งนา 6 ชายทะเล 7 คืนพายุ (สามอันหลังใช้ในเกมว่าว)

const (
	soilW = 96.0
	bgW   = 640.0 // ฉากหลังวนซ้ำทุกระยะนี้
)

type theme struct {
	sky              [4]uint32
	span             float64 // ยิ่งมาก ท้องฟ้าไล่สีจบสูงขึ้น
	sun              [3]float64
	sunCol           uint32
	moon, night      bool
	haze             uint32
	hz               [3]float64
	far, far2        Mat
	hill, hill2      Mat
	leaf, trunk      Mat
	soil             [3]uint32
	vein, vein2      Mat
	stone, stone2    Mat
	drip, top, blade Mat
	water, waterTop  uint32
	light            uint32  // สีแสงลอด
	amb              float64 // ความแรงของแสงลอด
	cloud            uint32
}

var (
	leafDay = mt(0x1b5f49, 0x46a04e, 0xb4e268, 8)
)

var themes = [8]theme{
	{sky: [4]uint32{0x3f74d8, 0x86b2f2, 0xffd3b0, 0xfff0b8}, span: 1.7, sun: [3]float64{300, 74, 1}, sunCol: 0xffdf9a, haze: 0xd4dcee, hz: [3]float64{0.3, 0.26, 0.1},
		far: mt(0x7f92bd, 0x9fb0cf, 0xc9cfe0, 0), far2: mt(0x6f9ca0, 0x92b9ae, 0xc2dcbc, 0), hill: mt(0x4d9c86, 0x74bd84, 0xb4e08c, 0), hill2: mt(0x3f9070, 0x66b86c, 0xa9dc78, 0),
		leaf: leafDay, trunk: mWood, soil: [3]uint32{0x7a452f, 0x9c5f3b, 0xb0713f}, vein: mt(0x6e3c2c, 0x7f4932, 0x8c5236, 0), vein2: mt(0xa8693f, 0xb87a48, 0xc98a52, 0),
		stone: mt(0x5a4658, 0x9d8a92, 0xe0d0c4, 2), stone2: mt(0x6a3626, 0xb8794c, 0xe6b078, 2),
		drip: mt(0x1c6148, 0x37904a, 0x6cbc4f, 2), top: mt(0x3c9a48, 0x7ccb4e, 0xdcf57a, 1.8), blade: mt(0x3c9a48, 0x8fd552, 0xe9fa94, 1),
		water: 0x3a9fd4, waterTop: 0xe6fbff, light: 0xffeaa0, amb: 1, cloud: 0xffffff},
	{sky: [4]uint32{0x3fa0b8, 0x8fd0c4, 0xfbe2a4, 0xffd08a}, span: 1.6, sun: [3]float64{130, 92, 1.1}, sunCol: 0xffc872, haze: 0xfbe6bd, hz: [3]float64{0.34, 0.26, 0.1},
		far: mt(0xb98f86, 0xd3ab94, 0xf0cfa8, 0), far2: mt(0x9aa07a, 0xb8bb88, 0xdcd9a0, 0), hill: mt(0x5f9a6c, 0x8dbb74, 0xc8dc88, 0), hill2: mt(0x3f8a6c, 0x6cb07a, 0xb0d488, 0),
		leaf: mt(0x23604a, 0x62a04a, 0xd0e070, 8), trunk: mWood, soil: [3]uint32{0x5c4a3a, 0x7c6448, 0x967a54}, vein: mt(0x4e3e34, 0x5e4c3c, 0x6c5844, 0), vein2: mt(0x86704c, 0x9a8258, 0xac9466, 0),
		stone: mt(0x46505a, 0x84919a, 0xd0d8d0, 2), stone2: mt(0x5a4a30, 0xa08a58, 0xdcc88c, 2),
		drip: mt(0x2c5a3c, 0x5a8a3c, 0x9ab84c, 2), top: mt(0x5c8a34, 0xa4c448, 0xf0ee80, 1.8), blade: mt(0x5c8a34, 0xb4cf4e, 0xf6f49a, 1),
		water: 0x2f9a98, waterTop: 0xd8fff0, light: 0xffd890, amb: 0.9, cloud: 0xfff4dc},
	{sky: [4]uint32{0x0c1034, 0x1a2358, 0x2c4080, 0x4a6aa4}, span: 1.25, sun: [3]float64{352, 58, 0.9}, sunCol: 0xcfdcff, moon: true, night: true, haze: 0x3a5590, hz: [3]float64{0.45, 0.4, 0.14},
		far: mt(0x1c2a5c, 0x2c4078, 0x4a64a0, 0), far2: mt(0x18305c, 0x26487a, 0x3c6a96, 0), hill: mt(0x123a54, 0x1f5a6a, 0x3c8a84, 0), hill2: mt(0x0e3450, 0x1a4c60, 0x327a78, 0),
		leaf: mt(0x0c2c44, 0x1c5a5e, 0x4aa08a, 8), trunk: mt(0x1c1a3c, 0x3c3660, 0x6a6494, 2.4), soil: [3]uint32{0x332a50, 0x463a66, 0x56487a}, vein: mt(0x2a2246, 0x362c56, 0x403464, 0), vein2: mt(0x4e4274, 0x5a4c84, 0x685a94, 0),
		stone: mt(0x2c3460, 0x5a6a9c, 0xa8bce4, 2), stone2: mt(0x3a2c5c, 0x74609c, 0xb49cd4, 2),
		drip: mt(0x0e3a4c, 0x1c6464, 0x38907c, 2), top: mt(0x1c6a68, 0x3aa488, 0xa4eebc, 1.8), blade: mt(0x1c6a68, 0x48b494, 0xb8f8cc, 1),
		water: 0x2a4c9c, waterTop: 0x9cc8ff, light: 0x9cc0ff, amb: 0.5, cloud: 0x5a70b0},
	{sky: [4]uint32{0x5a3a86, 0xc05a80, 0xff9a62, 0xffdc8c}, span: 1.45, sun: [3]float64{170, 128, 2}, sunCol: 0xffb060, haze: 0xffb888, hz: [3]float64{0.3, 0.22, 0.08},
		far: mt(0x8a4a78, 0xb0648a, 0xe09090, 0), far2: mt(0x7a3c6a, 0xa05078, 0xd07a80, 0), hill: mt(0x743a5a, 0x9c5268, 0xd88468, 0), hill2: mt(0x6a4a4a, 0x9a6a50, 0xd8a060, 0),
		leaf: mt(0x6a3c3c, 0xb8743c, 0xffd06a, 8), trunk: mWoodD, soil: [3]uint32{0x6c3440, 0x8e4a4a, 0xa85c50}, vein: mt(0x5c2c3a, 0x703a42, 0x7e444a, 0), vein2: mt(0x9c5650, 0xb06a5a, 0xc07c64, 0),
		stone: mt(0x5a3850, 0xa0707c, 0xf0b8a4, 2), stone2: mt(0x6a2c30, 0xc06a4c, 0xffb078, 2),
		drip: mt(0x7a4430, 0xb47034, 0xe0a04a, 2), top: mt(0xb06a30, 0xeeaa46, 0xfff09a, 1.8), blade: mt(0xb06a30, 0xf4bc56, 0xfff6b0, 1),
		water: 0x7c4a80, waterTop: 0xffc8a8, light: 0xffb878, amb: 1, cloud: 0xffc0a0},
	{sky: [4]uint32{0x6a80e8, 0xa8b4fa, 0xe4d4fc, 0xffe6f0}, span: 1.35, sun: [3]float64{340, 66, 0.9}, sunCol: 0xfff0d0, haze: 0xe8e4ff, hz: [3]float64{0.34, 0.22, 0.06},
		far: mt(0xb8b8ee, 0xdcdcfc, 0xffffff, 9), far2: mt(0xb8b8ee, 0xe8e4ff, 0xffffff, 9), hill: mt(0xa8a0dc, 0xe4dcfc, 0xffffff, 9), hill2: mt(0xb0b0ea, 0xf0ecff, 0xffffff, 9),
		leaf: mt(0x7a5aa8, 0xe08ac0, 0xffd8e8, 8), trunk: mt(0x6a5490, 0xa890cc, 0xe8dcff, 2.4), soil: [3]uint32{0x9484c4, 0xb4a4dc, 0xc8bcec}, vein: mt(0x8474b8, 0x9c8ccc, 0xa898d8, 0), vein2: mt(0xc4b8ec, 0xd4caf4, 0xe2daff, 0),
		stone: mt(0x8474b8, 0xd8ccf4, 0xffffff, 2), stone2: mt(0xa05c90, 0xf0b4d0, 0xffe8f0, 2),
		drip: mt(0xa8a4dc, 0xdcd8f8, 0xffffff, 2), top: mt(0xb4b0e4, 0xf6f2ff, 0xffffff, 2), blade: mt(0xb4b0e4, 0xffffff, 0xffffff, 1),
		water: 0xb0b8f8, waterTop: 0xffffff, light: 0xffffff, amb: 0.8, cloud: 0xffffff},
	{sky: [4]uint32{0x2f86e0, 0x6cb8f4, 0xb4e2f8, 0xf4f8dc}, span: 1.15, sun: [3]float64{390, 60, 1}, sunCol: 0xfff0b0, haze: 0xcfeaf6, hz: [3]float64{0.32, 0.24, 0.06},
		far: mt(0x6fa0cc, 0x98c0e0, 0xcfe4f0, 0), far2: mt(0x64a4a0, 0x8cc4a8, 0xc8e4b4, 0), hill: mt(0x4d9c6a, 0x82c46c, 0xd4ec84, 0), hill2: mt(0x5a9c44, 0x9cd052, 0xe8f48a, 0),
		leaf: leafDay, trunk: mWood, light: 0xfff4c0, amb: 0.8, cloud: 0xffffff},
	{sky: [4]uint32{0x54307c, 0xb05088, 0xff8c6c, 0xffd28a}, span: 1.35, sun: [3]float64{190, 168, 1.9}, sunCol: 0xffc070, haze: 0xffa890, hz: [3]float64{0.28, 0.2, 0.05},
		far: mt(0x7c4480, 0xa45c90, 0xd88898, 0), far2: mt(0x703a78, 0x904c84, 0xc07488, 0), hill: mt(0x503068, 0x703c74, 0xa85c7c, 0), hill2: mt(0x40285c, 0x5c3468, 0x8c4c70, 0),
		leaf: mt(0x30204c, 0x543468, 0xa05c80, 8), trunk: mt(0x2c1c40, 0x4c2c50, 0x8c5060, 2.4), water: 0x6c4a90, waterTop: 0xffd8a0, light: 0xffc080, amb: 0.9, cloud: 0xffb4a0},
	{sky: [4]uint32{0x080c28, 0x16204c, 0x2a3a74, 0x4c5c9c}, span: 1.15, sun: [3]float64{396, 62, 1}, sunCol: 0xdce4ff, moon: true, night: true, haze: 0x34487c, hz: [3]float64{0.4, 0.3, 0.08},
		far: mt(0x18244c, 0x26366c, 0x40548c, 0), far2: mt(0x142850, 0x203c68, 0x345c84, 0), hill: mt(0x102c48, 0x1a4458, 0x306c70, 0), hill2: mt(0x0c2440, 0x163a4c, 0x2a5e60, 0),
		leaf: mt(0x0a2038, 0x184450, 0x3c8478, 8), trunk: mt(0x14142c, 0x2c2c50, 0x54547c, 2.4), light: 0x9cb8ff, amb: 0.5, cloud: 0x4c5c98},
}

func tree(p *Paint, th *theme, x, y, s float64, t float64, r *RNG) {
	hz := hx(th.haze)
	w := func(m Mat) Mat { m.puff *= s; return m.Haze(hz, t) }
	p.Add(join(3*s, limb(x, y, x+1*s, y-24*s, 3.4*s, 2.2*s), limb(x+1*s, y-20*s, x-9*s, y-33*s, 1.7*s, 1*s), limb(x+1*s, y-20*s, x+11*s, y-32*s, 1.7*s, 1*s)), w(th.trunk))
	for _, q := range [][3]float64{{-15, -32, 9}, {15, -32, 9}, {-8, -42, 10}, {9, -42, 10}, {0, -34, 11}, {0, -49, 8.5}} {
		p.Add(rough(circ(x+q[0]*s, y+q[1]*s, q[2]*s), 1.2*s, 0.42/s), w(th.leaf.Tex(0.35)))
	}
	if th.night {
		return
	}
	for i := 0; i < 11; i++ {
		an, d := r.F()*6.28, r.F()
		p.Add(circ(x+math.Cos(an)*19*d*s, y-38*s+math.Sin(an)*13*d*s, 1.7*s), w(mRed.Spec(0.8)))
	}
}

func palm(p *Paint, th *theme, x, y, s float64, t float64) {
	hz := hx(th.haze)
	w := func(m Mat) Mat { return m.Haze(hz, t) }
	lf := th.leaf
	lf.puff = 2 * s
	p.Add(join(1, limb(x, y, x+4*s, y-26*s, 2.2*s, 1.7*s), limb(x+4*s, y-26*s, x+12*s, y-52*s, 1.7*s, 1.3*s)), w(th.trunk))
	tx, ty := x+12*s, y-52*s
	for i := 0; i < 8; i++ {
		an := -3.5 + float64(i)*0.56
		mx, my := tx+math.Cos(an)*12*s, ty+math.Sin(an)*9*s-3*s
		ex, ey := tx+math.Cos(an)*21*s, ty+math.Sin(an)*9*s+9*s
		p.Add(join(1*s, limb(tx, ty, mx, my, 1.1*s, 2.5*s), limb(mx, my, ex, ey, 2.5*s, 0.3*s)), w(lf))
	}
	for _, o := range []float64{-2, 1.6} {
		p.Add(circ(tx+o*s, ty+2.4*s, 2.1*s), w(mt(0x5b3a26, 0x9c7a3c, 0xdcc070, 2*s)))
	}
}

func house(p *Paint, th *theme, x, y, s float64, t float64) {
	hz := hx(th.haze)
	w := func(m Mat) Mat { return m.Haze(hz, t) }
	win := mt(0xe08a3c, 0xffd070, 0xfff2b0, 0)
	for _, o := range []float64{-13, -4, 5, 14} { // เสาเรือน
		p.Add(limb(x+o*s, y, x+o*s, y-12*s, 0.9*s, 0.9*s), w(mWoodD))
	}
	p.Add(box(x, y-12*s, 18*s, 1.3*s, 0.4*s), w(mWood))
	p.Add(box(x+1*s, y-19*s, 13.5*s, 6.5*s, 0.4*s), w(mWood))
	if th.night {
		t = 0
	}
	p.Add(box(x-4*s, y-18*s, 2.6*s, 4*s, 0.3*s), win.Haze(hz, t))
	p.Add(box(x+7*s, y-19*s, 2.6*s, 2.6*s, 0.3*s), win.Haze(hz, t))
	p.Add(poly(0.6*s, x-20*s, y-24*s, x-9*s, y-38*s, x+11*s, y-38*s, x+22*s, y-24*s), w(mt(0x7a2f35, 0xc9583f, 0xf5a26a, 3*s)))
	p.Add(limb(x-9*s, y-38*s, x-12*s, y-42*s, 0.8*s, 0.3*s), w(mGold))
	p.Add(limb(x+11*s, y-38*s, x+14*s, y-42*s, 0.8*s, 0.3*s), w(mGold))
}

// chedi เจดีย์ทรงระฆัง
func chedi(p *Paint, x, y, s float64, m Mat) {
	m.puff *= s
	for i := 0.0; i < 3; i++ {
		p.Add(box(x, y-(2+i*4)*s, (17-i*3)*s, 2.4*s, 0.8*s), m)
	}
	p.Add(join(3*s, ell(x, y-21*s, 9*s, 10*s, 0), poly(0.5*s, x-9*s, y-20*s, x+9*s, y-20*s, x+12*s, y-11*s, x-12*s, y-11*s)), m)
	p.Add(box(x, y-32*s, 4.4*s, 1.8*s, 0.4*s), m)
	for i := 0.0; i < 5; i++ {
		p.Add(ell(x, y-(35+i*2.6)*s, (3.6-i*0.5)*s, 1.5*s, 0), m)
	}
	p.Add(limb(x, y-47*s, x, y-62*s, 1.1*s, 0.2*s), m)
}

func ridge(base float64, terms ...float64) S {
	return S{func(x, y float64) float64 {
		h := base
		for i := 0; i < len(terms); i += 3 {
			h += terms[i] * math.Sin(x*2*math.Pi*terms[i+1]/bgW+terms[i+2])
		}
		return (-h - y) * 0.8
	}, 0, -base - 60, bgW, 60}
}

// karst เขาหินปูนตั้งชัน
func karst(p *Paint, x, h, w float64, m Mat, r *RNG) {
	var ss []S
	for k := 0; k < 3; k++ {
		o := (r.F() - 0.5) * w * 0.9
		hh := h * (0.6 + r.F()*0.4)
		ss = append(ss, limb(x+o, 40, x+o*0.7, -hh+w*0.35, w*(0.5+r.F()*0.2), w*(0.3+r.F()*0.12)))
	}
	m.puff = w * 0.5
	p.Add(rough(join(6, ss...), 2.6, 0.13), m.Tex(0.35))
}

func cloudBank(p *Paint, base, amp, r0 float64, n int, m Mat, seed uint64) {
	r := RNG{s: seed}
	for pass := 0.0; pass < 2; pass++ {
		for i := 0; i < n; i++ {
			x := (float64(i) + pass*0.5) * bgW / float64(n)
			p.Add(circ(x+r.F()*8, -base+pass*r0*0.7-amp*math.Sin(x*2*math.Pi*2/bgW+float64(seed)), r0*(0.75+r.F()*0.5)), m)
		}
	}
	p.Add(box(bgW/2, 60-base/2+r0, bgW, 60, 0), Mat{lo: m.mid, mid: m.mid, hi: m.mid})
}

func layerDef(id int, name string, h float64, f func(p *Paint, th *theme)) {
	if id == 2 { // ยอดไม้ในป่าสูงกว่าฉากอื่น
		h = 156
	}
	defs[fmt.Sprintf("bg%d%s", id, name)] = &artDef{x0: 0, y0: -h, x1: bgW, y1: 60, res: 3, wrap: bgW, f: func(p *Paint) { f(p, &themes[id]) }}
}

func init() {
	for id := range themes {
		id := id
		layerDef(id, "far", 130, func(p *Paint, th *theme) {
			hz, t := hx(th.haze), th.hz[0]
			switch id {
			case 3:
				r := RNG{s: 21}
				for i := 0; i < 7; i++ {
					karst(p, float64(i)*92+r.F()*30, 70+r.F()*44, 24+r.F()*16, mt(0x7a4072, 0xb0648a, 0xf0a090, 1).Haze(hz, 0.35), &r)
				}
				p.Add(ridge(30, 8, 3, 2, 5, 7, 0), th.far2.Haze(hz, 0.2))
			case 4:
				cloudBank(p, 56, 20, 24, 13, th.far.Haze(hz, 0.45), 4)
				cloudBank(p, 24, 12, 20, 15, th.far2.Haze(hz, 0.25), 9)
			case 6:
				r := RNG{s: 8}
				for i := 0; i < 4; i++ {
					karst(p, 70+float64(i)*165+r.F()*40, 40+r.F()*30, 20+r.F()*14, th.far.Haze(hz, 0.2), &r)
				}
			default:
				p.Add(ridge(74, 16, 2, 0, 9, 5, 1, 5, 9, 2), th.far.Haze(hz, t))
				p.Add(ridge(48, 12, 3, 2, 8, 7, 0, 3, 13, 1), th.far2.Haze(hz, t*0.6))
			}
		})
		layerDef(id, "mid", 120, func(p *Paint, th *theme) {
			r := RNG{s: 5}
			t := th.hz[1]
			hz := hx(th.haze)
			switch id {
			case 2:
				p.Add(ridge(34, 9, 2, 1, 4, 5, 3), th.hill.Haze(hz, t))
				for i := 0; i < 17; i++ { // ต้นไม้สูงเรียงชั้น
					x := float64(i)*37.6 + r.F()*18
					w := 1.6 + r.F()*1.6
					p.Add(limb(x, 20, x+r.F()*8-4, -116, w*1.4, w), th.trunk.Haze(hz, 0.45))
				}
				for i := 0; i < 26; i++ {
					p.Add(rough(circ(float64(i)*24.6, -112+r.F()*14, 13+r.F()*8), 2, 0.3), th.leaf.Tex(0.3).Haze(hz, 0.42))
				}
				p.Add(ridge(16, 5, 4, 0, 3, 9, 1), th.hill2.Tex(0.15).Haze(hz, 0.25))
			case 3:
				for i := 0; i < 5; i++ {
					karst(p, 30+float64(i)*131+r.F()*30, 60+r.F()*26, 26+r.F()*12, mt(0x6a3458, 0xa04e68, 0xffa078, 1).Haze(hz, 0.12), &r)
				}
				p.Add(ridge(20, 7, 3, 0, 4, 7, 1), th.hill2.Tex(0.2).Haze(hz, 0.16))
				for i := 0; i < 4; i++ {
					palm(p, th, 90+float64(i)*160, -16, 0.7, 0.2)
				}
			case 4:
				for i := 0; i < 5; i++ { // เกาะลอยมีบ้านกับเจดีย์
					x, y := 50+float64(i)*128, -34-r.F()*22
					p.Add(rough(poly(3, x-24, y, x+24, y, x+9, y+17, x-2, y+25, x-11, y+15), 1.6, 0.25), mt(0x7464ac, 0xb4a4dc, 0xf0e8ff, 8).Haze(hz, 0.25))
					p.Add(box(x, y-1, 27, 3.4, 3), mt(0x6a9c7a, 0xa4dca0, 0xf0ffd0, 3).Haze(hz, 0.2))
					if i%2 == 0 {
						chedi(p, x, y-3, 0.72, mt(0xc08a4c, 0xffd888, 0xfffbe0, 7).Spec(0.5).Haze(hz, 0.18))
					} else {
						house(p, th, x, y-3, 0.72, 0.2)
						tree(p, th, x+17, y-2, 0.36, 0.2, &r)
					}
				}
				cloudBank(p, 4, 8, 17, 18, th.hill.Haze(hz, 0.16), 3)
			case 5:
				p.Add(ridge(26, 9, 2, 1, 4, 5, 3), th.hill.Tex(0.12).Haze(hz, t))
				for i := 0; i < 8; i++ {
					x := float64(i)*80 + r.F()*20
					switch i % 4 {
					case 1:
						palm(p, th, x, -18, 0.8, 0.34)
					case 3:
						house(p, th, x, -20, 0.8, 0.3)
					default:
						tree(p, th, x, -16, 0.55, 0.36, &r)
					}
				}
				for i := 0.0; i < 5; i++ { // นาขั้นบันได
					p.Add(ridge(14-i*8, 4, 2, i*1.3, 2, 5, i), []Mat{th.hill2, mt(0x4f9444, 0x7cbc48, 0xc4e070, 0)}[int(i)%2].Haze(hz, 0.16-i*0.03))
				}
			case 6: // ทะเลกับหาด
				p.Add(box(bgW/2, 40, bgW, 58, 0), mt(0x4c3474, 0x9c5a8c, 0xffb090, 0))
				for i := 0; i < 70; i++ {
					y := -16 + r.F()*r.F()*70
					p.Add(ell(r.F()*bgW, y, 5+r.F()*14, 0.35+(y+18)*0.012, 0), mt(0xffc09a, 0xffd8a8, 0xffe8c0, 0).A(0.5))
				}
			case 7:
				p.Add(ridge(30, 11, 2, 1, 5, 5, 3), th.hill.Haze(hz, t))
				for i := 0; i < 6; i++ {
					x := float64(i)*107 + r.F()*20
					if i%3 == 1 {
						house(p, th, x, -20, 0.8, 0.3)
					} else {
						palm(p, th, x, -18, 0.9, 0.24)
					}
				}
				p.Add(ridge(8, 5, 4, 0, 3, 9, 1), th.hill2.Haze(hz, 0.12))
			default:
				p.Add(ridge(26, 9, 2, 1, 4, 5, 3), th.hill.Tex(0.12).Haze(hz, t))
				for i := 0; i < 9; i++ {
					x := float64(i)*71 + r.F()*20
					switch i % 4 {
					case 1:
						palm(p, th, x, -18, 0.95, 0.42)
					case 3:
						house(p, th, x, -20, 0.95, 0.36)
					default:
						if id == 1 {
							chedi(p, x, -18, 0.8, mt(0xa8703c, 0xf0c070, 0xfff4c0, 7).Haze(hz, 0.4))
						} else {
							tree(p, th, x, -16, 0.7, 0.42, &r)
						}
					}
				}
				p.Add(ridge(12, 5, 4, 0, 3, 9, 1), th.hill2.Tex(0.15).Haze(hz, t*0.6))
			}
		})
		layerDef(id, "near", 130, func(p *Paint, th *theme) {
			r := RNG{s: 11}
			t := th.hz[2]
			hz := hx(th.haze)
			switch id {
			case 2:
				for i := 0; i < 6; i++ {
					x := 30 + float64(i)*107 + r.F()*34
					p.Add(join(5, limb(x, 20, x+3, -140, 5, 3.6), limb(x, 0, x-9, 9, 3, 1.5), limb(x, 0, x+10, 9, 3, 1.5)), th.trunk.Tex(0.3).Haze(hz, 0.12))
					p.Add(rough(limb(x-20, -122, x+24, -126, 13, 11), 3, 0.25), th.leaf.Tex(0.35).Haze(hz, 0.1))
				}
			case 3:
				for i := 0; i < 4; i++ {
					palm(p, th, 50+float64(i)*160+r.F()*40, 4, 1.05, t)
				}
			case 4:
				cloudBank(p, -6, 5, 13, 24, th.hill2.Haze(hz, t), 6)
				return
			case 5, 7:
				for i := 0; i < 100; i++ { // รวงข้าว
					x := r.F() * bgW
					p.Add(limb(x, 14, x+r.F()*5-1, -1-r.F()*5, 0.8, 0.3), th.blade5())
				}
				p.Add(ridge(-6, 2, 3, 0, 1, 11, 2), th.hill2)
				return
			case 6:
				p.Add(ridge(-20, 5, 2, 0, 2, 7, 1), mt(0x6a3c60, 0xb87078, 0xffc09a, 0).Tex(0.12))
				for i := 0; i < 4; i++ {
					palm(p, th, 60+float64(i)*160+r.F()*40, 34, 1.05, 0.02)
				}
				return
			default:
				for i := 0; i < 5; i++ {
					x := 40 + float64(i)*128 + r.F()*30
					if i%2 == 0 {
						tree(p, th, x, 4, 1.25, t, &r)
					} else {
						palm(p, th, x, 4, 1.3, t)
					}
				}
			}
			m := th.leaf
			m.puff = 9
			for i := 0; i < 26; i++ { // แนวพุ่มไม้ติดดิน
				p.Add(rough(circ(float64(i)*bgW/26, 2+r.F()*4, 13+r.F()*5), 1.4, 0.4), m.Tex(0.3).Haze(hz, t))
			}
		})
	}
	for id := 0; id < 5; id++ {
		groundDefs(id)
	}
	for i := 0; i < 3; i++ {
		i := i
		def(fmt.Sprintf("cloud%d", i), -40, -24, 40, 12, func(p *Paint) {
			r := RNG{s: uint64(i + 3)}
			var ss []S
			for k := 0; k < 6; k++ {
				x := -24 + float64(k)*9.6
				ss = append(ss, circ(x, -2-r.F()*6*(1-abs(x)/34), 7+r.F()*6*(1-abs(x)/40)))
			}
			p.Add(both(join(4, ss...), box(0, -12, 60, 17, 3)), mt(0xa9cbe8, 0xf6fbff, 0xffffff, 11))
		})
	}
	def("sun", -16, -16, 16, 16, func(p *Paint) { p.Add(circ(0, 0, 14), mt(0xfff3c4, 0xfff9e0, 0xffffff, 0)) })
	def("moon", -16, -16, 16, 16, func(p *Paint) {
		p.Add(circ(0, 0, 14), mt(0xc4cce8, 0xf4f2e4, 0xffffff, 9))
		for _, q := range [][3]float64{{-5, -3, 3}, {4, 4, 2.4}, {5, -6, 1.8}, {-3, 7, 1.6}} {
			p.Add(circ(q[0], q[1], q[2]), mt(0xb8c0dc, 0xd8dcec, 0xf0f0f4, 0).A(0.6))
		}
	})
	def("firefly", -4, -4, 4, 5, func(p *Paint) {
		p.Add(ell(0, 1, 2.1, 2.7, 0), mt(0xf09a2a, 0xffe25a, 0xffffc4, 2).Spec(0.6))
		p.Add(circ(0, -2.2, 1.5), mInk)
	})
	def("wing", -1, -3, 6, 2, func(p *Paint) {
		p.Add(ell(2.6, -0.8, 2.6, 1.2, -0.3), mt(0xcfe8ff, 0xf0faff, 0xffffff, 0).A(0.85))
	})
	leaf := both(circ(0, 2.4, 3.8), circ(0, -2.4, 3.8))
	def("leaf0", -4, -3, 4, 3, func(p *Paint) { p.Add(leaf, gLeaf) })
	def("leaf1", -4, -3, 4, 3, func(p *Paint) { p.Add(leaf, mt(0xb06a30, 0xf4bc56, 0xfff6b0, 2)) })
	def("leaf2", -4, -3, 4, 3, func(p *Paint) { p.Add(leaf, mt(0xc87aa8, 0xffc0dc, 0xffffff, 2)) })
	for k, m := range []Mat{mt(0x0d3b38, 0x1f6b4c, 0x4fa858, 6), mt(0x06142c, 0x10304c, 0x2a6470, 6), mt(0x4a2040, 0x8a4448, 0xe08a50, 6)} {
		m := m
		def(fmt.Sprintf("frond%d", k), -10, -10, 70, 60, func(p *Paint) {
			for i := 0; i < 5; i++ {
				an := 0.12 + float64(i)*0.33
				l := 58 - float64(i)*5
				ex, ey := math.Cos(an)*l, math.Sin(an)*l
				p.Add(join(3, limb(-6, -6, ex*0.5, ey*0.45, 2, 7), limb(ex*0.5, ey*0.45, ex, ey, 7, 0.6)), m)
				p.Add(limb(-6, -6, ex*0.92, ey*0.92, 0.7, 0.3), Mat{lo: m.mid, mid: m.hi, hi: m.hi, a: 0.5})
			}
		})
	}
	raw := func(n string, w, h, ax, ay, res float64, f func(x, y float64) float64) {
		defs[n] = &artDef{x0: -ax, y0: -ay, x1: w - ax, y1: h - ay, res: res, f: func(p *Paint) {
			ink := F3{1, 1, 1}
			for j := 0; j < p.h; j++ {
				for i := 0; i < p.w; i++ {
					over(p.pix[(j*p.w+i)*4:], ink, f((float64(i)+0.5)/res, (float64(j)+0.5)/res))
				}
			}
		}}
	}
	raw("edge", 6, 16, 0, 0, 4, func(x, y float64) float64 { return 0.5 * math.Pow(1-x/6, 1.6) })
	raw("boxsh", 28, 28, 14, 14, 2, func(x, y float64) float64 { // เงาทอดของลังกับกำแพง
		q := math.Hypot(math.Max(0, abs(x-14)-5), math.Max(0, abs(y-14)-5))
		return math.Pow(clamp(1-(q-2)/6.5, 0, 1), 1.5)
	})
	raw("ray", 26, 230, 0, 0, 1, func(x, y float64) float64 {
		e := math.Sin(math.Pi * x / 26)
		return e * e * clamp(1-y/230, 0, 1)
	})
	raw("vig", W, H, 0, 0, 0.5, func(x, y float64) float64 {
		d := math.Hypot((x-W/2)/300, (y-H/2)/177)
		return clamp((d-0.72)*0.75, 0, 0.42)
	})
}

func (th *theme) blade5() Mat {
	m := th.hill2
	m.puff = 0.6
	return m
}

func groundDefs(id int) {
	th := &themes[id]
	defs[fmt.Sprintf("soil%d", id)] = &artDef{x0: 0, y0: 0, x1: soilW, y1: soilW, res: artRes, wrap: soilW, f: func(p *Paint) {
		p.Add(box(soilW/2, soilW/2, soilW, soilW, 0), Mat{lo: hx(th.soil[0]), mid: hx(th.soil[1]), hi: hx(th.soil[2]), tex: 0.5})
		r := RNG{s: 77}
		add2 := func(f func(dy float64)) {
			for _, dy := range []float64{-soilW, 0, soilW} {
				f(dy)
			}
		}
		for i := 0; i < 26; i++ { // ชั้นดินเข้มอ่อน
			x, y, w := r.F()*soilW, r.F()*soilW, 6+r.F()*14
			m := th.vein.A(0.6)
			if i%2 == 0 {
				m = th.vein2.A(0.5)
			}
			add2(func(dy float64) { p.Add(rough(ell(x, y+dy, w, 1.6+w*0.09, 0), 0.8, 0.4), m) })
		}
		for i := 0; i < 30; i++ { // ก้อนหินฝัง
			x, y, s := r.F()*soilW, r.F()*soilW, 1+r.F()*2.6
			m := th.stone
			if i%3 == 0 {
				m = th.stone2
			}
			m.puff = s
			rot := r.F() * 3
			add2(func(dy float64) { p.Add(rough(ell(x, y+dy, s*1.35, s, rot), 0.3, 0.6), m) })
		}
	}}
	for v := 0; v < 4; v++ { // ขอบหญ้าสี่แบบ ยาวเลยลงมาทับดิน
		v := v
		def(fmt.Sprintf("grass%d_%d", id, v), -2, -7, 18, 12, func(p *Paint) {
			rr := RNG{s: uint64(v*31 + 5)}
			if id == 4 { // ขอบเมฆ
				for i := 0; i < 5; i++ {
					p.Add(circ(-0.5+float64(i)*4.2, 3.4+rr.F()*2.4, 3+rr.F()*1.4), mt(0xa8a4dc, 0xdcd8f8, 0xffffff, 3))
				}
				for i := 0; i < 5; i++ {
					p.Add(circ(-0.5+float64(i)*4.2, 1.8+rr.F()*0.8, 2.8+rr.F()*0.8), mt(0xc0bcec, 0xfaf8ff, 0xffffff, 2.6))
				}
				p.Add(box(8, 1.4, 9, 1.6, 1.2), mt(0xd8d4f4, 0xffffff, 0xffffff, 1.4))
				return
			}
			var drip, top []S
			for i := 0; i < 6; i++ {
				x := -0.5 + float64(i)*3.4
				drip = append(drip, limb(x, 1.5, x+rr.F()-0.5, 4.2+rr.F()*4.6, 2, 1.1))
			}
			p.Add(join(1, append(drip, box(8, 1.6, 9, 2.2, 1.2))...), th.drip)
			for i := 0; i < 7; i++ {
				x := -0.5 + float64(i)*2.8
				top = append(top, limb(x, 1, x+rr.F()*1.4-0.7, 2.6+rr.F()*2, 1.6, 0.9))
			}
			p.Add(join(1, append(top, box(8, 0.8, 9, 1.6, 1.2))...), th.top)
			for i := 0; i < 5; i++ { // ใบหญ้าตั้ง
				x := 1 + rr.F()*14
				p.Add(limb(x, 0.4, x+rr.F()*3-1.5, -2.4-rr.F()*3.2, 0.75, 0.2), th.blade)
			}
		})
	}
	flower := func(n string, m, core Mat, h float64) {
		def(fmt.Sprintf("%s%d", n, id), -6, -16, 6, 2, func(p *Paint) {
			p.Add(limb(0, 1, 0.6, -h, 0.5, 0.4), th.drip)
			p.Add(ell(2, -h*0.4, 2.2, 1, -0.5), th.top)
			for i := 0; i < 5; i++ {
				an := float64(i)*2*math.Pi/5 - 0.3
				p.Add(circ(0.6+math.Cos(an)*2, -h-1+math.Sin(an)*2, 1.5), m)
			}
			p.Add(circ(0.6, -h-1, 1.2), core)
		})
	}
	pink, white := mt(0xc25a86, 0xff9cc0, 0xffe0ea, 1.4), mt(0xa9a0d0, 0xf4f0ff, 0xffffff, 1.4)
	switch id {
	case 1: // ดอกบัวกับธูปฤๅษี
		def("decoA1", -8, -18, 8, 2, func(p *Paint) {
			p.Add(limb(0, 1, 0.4, -9, 0.6, 0.5), th.drip)
			for _, a := range []float64{-1.15, 1.15, -0.65, 0.65, 0} {
				p.Add(ell(0.4+math.Sin(a)*2.6, -12-math.Cos(a)*1.4, 1.6, 4, a*0.8), pink)
			}
		})
		def("decoB1", -6, -24, 6, 2, func(p *Paint) {
			for _, o := range []float64{-2, 0.6, 3} {
				h := 15 + o*1.4
				p.Add(limb(o, 1, o+0.8, -h, 0.45, 0.3), th.drip)
				p.Add(limb(o+0.8, -h, o+1, -h-4.6, 1.2, 1.1), mWoodD)
			}
			p.Add(join(0.3, limb(-1, 1, -4, -10, 0.8, 0.2), limb(1, 1, 5, -9, 0.8, 0.2)), th.blade)
		})
	case 2: // เห็ดเรืองแสง
		mush := func(n string, m Mat) {
			def(n, -8, -14, 8, 2, func(p *Paint) {
				for _, q := range [][3]float64{{-2.5, 7, 4.2}, {3.4, 4, 2.8}} {
					p.Add(limb(q[0], 1, q[0]+0.3, -q[1], 1, 0.8), mt(0x7480b8, 0xc8d4f8, 0xffffff, 1.2))
					p.Add(both(ell(q[0]+0.3, -q[1], q[2], q[2]*0.95, 0), box(q[0], -q[1]-5, 9, 5.4, 0.6)), m)
					p.Add(circ(q[0]-0.8, -q[1]-2, 0.6), mt(0xffffff, 0xffffff, 0xffffff, 0).A(0.8))
				}
			})
		}
		mush("decoA2", mt(0x1c6ab0, 0x4cd0f0, 0xd8ffff, 3).Spec(0.5))
		mush("decoB2", mt(0x8a3ab0, 0xe078f0, 0xffe0ff, 3).Spec(0.5))
	case 3:
		flower("decoA", mt(0xc04a30, 0xff9a4c, 0xffe8a0, 1.4), mGold, 7)
		flower("decoB", mt(0xa8303c, 0xf06a5c, 0xffc0a0, 1.4), mGold, 5)
	case 4: // ธงกับดาวบนเมฆ
		flower("decoA", pink, mGold, 8)
		def("decoB4", -3, -22, 14, 2, func(p *Paint) {
			p.Add(limb(0, 1, 0, -20, 0.6, 0.5), mGold)
			p.Add(poly(0.4, 0.6, -20, 12, -17.4, 0.6, -13.4), mRed)
		})
	default:
		flower("decoA", pink, mGold, 8)
		flower("decoB", white, mGold, 8)
	}
	def(fmt.Sprintf("bush%d", id), -20, -20, 20, 2, func(p *Paint) {
		m := th.leaf
		m.puff = 6
		for _, q := range [][3]float64{{-12, -5, 6.5}, {12, -5, 6.5}, {-5, -10, 7.5}, {6, -10, 7}, {0, -5, 8}} {
			p.Add(rough(circ(q[0], q[1], q[2]), 0.9, 0.55), m.Tex(0.35))
		}
		if id == 2 {
			return
		}
		for _, q := range [][2]float64{{-9, -8}, {2, -13}, {9, -7}, {-1, -5}} {
			p.Add(circ(q[0], q[1], 1.5), mRed.Spec(0.9))
		}
	})
}

func bgNames(id int) []string {
	return []string{fmt.Sprintf("bg%dfar", id), fmt.Sprintf("bg%dmid", id), fmt.Sprintf("bg%dnear", id)}
}

var bgLive = -1

// useTheme ปล่อยหน่วยความจำของฉากก่อนหน้า
func useTheme(id int) *theme {
	if bgLive != id {
		if bgLive >= 0 {
			for _, n := range bgNames(bgLive) {
				defs[n].free()
			}
		}
		bgLive = id
	}
	return &themes[id]
}

func rgbF(v uint32) color.RGBA { return rgb(v) }

// Sky ท้องฟ้า ดวงอาทิตย์หรือดวงจันทร์ เมฆ พิกัดเป็นหน่วยจอเสมอ
func (c *Canvas) Sky(th *theme, cam, t float64) {
	c.Cam(0, 0)
	y0 := 0.0
	seg := H / th.span / 2.4
	for i := 0; i < 3; i++ {
		h := seg * []float64{0.8, 0.9, 0.9}[i]
		c.Box(-2, y0, W+4, h+1, 0, rgb(th.sky[i]), rgb(th.sky[i+1]), 0, cInk, 0)
		y0 += h
	}
	c.Rect(0, y0, W, H-y0+1, rgb(th.sky[3]))
	if th.night {
		for i := 0; i < 70; i++ {
			x := math.Mod(float64(i*i*137%1511)-cam*0.03+4800, W)
			y := float64(i * i * i * 31 % 151)
			tw := 0.5 + 0.5*math.Sin(t/25+float64(i)*2.1)
			c.Disc(x, y, 0.4+float64(i%5)*0.12, alpha(rgb(0xdce6ff), 0.4+0.5*tw))
			if i%9 == 0 {
				c.Glow(x, y, 5, rgb(0xa8c0ff), 0.5*tw)
			}
		}
	}
	x, y, s := th.sun[0], th.sun[1], th.sun[2]
	col := rgb(th.sunCol)
	c.Glow(x, y, 170*s, col, 0.4)
	c.Glow(x, y, 66*s, tone(col, 1.4), 0.5)
	n := "sun"
	if th.moon {
		n = "moon"
	}
	c.Spr(n, x, y, SprOp{Scale: 1.35 * s})
	a := 0.96
	if th.night {
		a = 0.5
	}
	for i := 0; i < 7; i++ {
		s := 0.95 + float64(i%3)*0.3
		x := math.Mod(float64(i*113)-cam*0.07-t*0.045+9000, W+150) - 75
		c.Spr(fmt.Sprintf("cloud%d", i%3), x, 34+float64(i*37%92), SprOp{Scale: s, Tint: rgb(th.cloud), Alpha: a})
	}
}

// Layer ฉากหลังหนึ่งชั้น วนต่อกันไปเรื่อยๆ gy คือเส้นพื้นบนจอ z คือซูม
func (c *Canvas) Layer(id int, n string, off, gy, z float64) {
	w := bgW * z
	x := -math.Mod(off*z, w)
	if x > 0 {
		x -= w
	}
	a := getArt(fmt.Sprintf("bg%d%s", id, n))
	for ; x < W; x += w {
		c.Art(a, x, gy, SprOp{Scale: z, SX: 1.0016}) // เหลื่อมกันนิดเดียว กันเห็นรอยต่อ
	}
}

// Rays ลำแสงลอดฟ้า
func (c *Canvas) Rays(th *theme, t float64) {
	for i := 0; i < 5; i++ {
		a := (0.10 + 0.04*math.Sin(t/60+float64(i)*1.7)) * th.amb
		c.Spr("ray", 393-float64(i)*66, -30, SprOp{Ang: 0.42, Scale: 1.6, Add: true, Tint: alpha(rgb(th.light), a)})
	}
}
