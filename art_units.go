package main

import "math"

// ---------- รถถัง แมลงมองจากบน ของช่วย ว่าว และหัวหน้าด่าน ----------

var (
	mSteel  = mt(0x34304a, 0x7c7896, 0xdcdcec, 1.4).Spec(0.6)
	mTread  = mt(0x18142a, 0x38334e, 0x6a6484, 1.2)
	mGlassW = mt(0xffffff, 0xffffff, 0xffffff, 0)
	mTeam   = [2]Mat{mt(0x7e1838, 0xe4483f, 0xffa07a, 3).Spec(0.5), mt(0x3c1758, 0x8f4cc0, 0xd8a4f6, 3).Spec(0.5)}
)

func init() {
	for id := 0; id < 2; id++ {
		id := id
		for f := 0; f < 2; f++ {
			f := f
			defRot([2][2]string{{"tank@0", "tankb@0"}, {"tank@1", "tankb@1"}}[id][f], 11, func(p *Paint) {
				m := mTeam[id]
				for _, x := range []float64{-5.9, 5.9} {
					p.Add(box(x, 0.6, 2.4, 7.8, 1.8), mTread)
					for k := 0.0; k < 7; k++ {
						y := -6.4 + k*2.4 + float64(f)*1.2
						if y < 8 {
							p.Add(limb(x-1.7, y, x+1.7, y, 0.42, 0.42), mt(0x5c5878, 0x8c88a8, 0xb8b4d0, 0))
						}
					}
				}
				p.Add(box(0, 1, 5, 6.8, 2.2), m)
				p.Add(box(0, 6, 3, 1, 0.6), mTread)
				p.Add(limb(0, -2, 0, -9.4, 1.7, 1.5), mSteel)
				p.Add(box(0, -9.2, 2.1, 1.1, 0.6), m)
				p.Add(circ(0, 0.8, 4.3), m)
				p.Add(circ(0, 0.8, 3), mt(0x2a2038, 0x4c4460, 0x7c7494, 2))
			})
		}
	}
	eye := func(p *Paint, x, y, r float64) {
		p.Add(circ(x, y, r), mWhite)
		p.Add(circ(x, y-r*0.35, r*0.55), mInk)
	}
	legs := func(p *Paint, w float64, ys ...float64) {
		for i, y := range ys {
			dy := []float64{-2.4, 0.2, 2.6}[i%3]
			for _, s := range []float64{-1, 1} {
				p.Add(join(0.2, limb(s*1.5, y, s*w*0.7, y+dy*0.4, 0.75, 0.6), limb(s*w*0.7, y+dy*0.4, s*w, y+dy*1.5, 0.6, 0.35)), mt(0x1c1026, 0x4a3344, 0x86667a, 0.7))
			}
		}
	}
	defRot("ant", 11, func(p *Paint) {
		legs(p, 7.4, -1.8, 0.4, 2.4)
		m := mt(0x6a2a1c, 0xc8683a, 0xffc890, 3).Spec(0.6)
		for _, s := range []float64{-1, 1} {
			p.Add(limb(s*1.2, -6.4, s*3.6, -9.6, 0.45, 0.35), mInk)
		}
		p.Add(ell(0, 5, 3.6, 4.4, 0), m)
		p.Add(circ(0, 0.2, 2.3), m)
		p.Add(circ(0, -4.6, 3.1), m)
		eye(p, -1.7, -5.6, 1.15)
		eye(p, 1.7, -5.6, 1.15)
	})
	defRot("cricket", 11, func(p *Paint) {
		legs(p, 5.6, -2.4, 0)
		for _, s := range []float64{-1, 1} { // ขาหลังใหญ่
			p.Add(join(0.3, limb(s*2.4, 3, s*7, -0.6, 1.5, 0.9), limb(s*7, -0.6, s*6.2, 8, 0.8, 0.4)), gDark)
			p.Add(limb(s*0.8, -6.6, s*3, -10.4, 0.4, 0.3), mInk)
		}
		p.Add(ell(0, 1.6, 3.2, 6.8, 0), mt(0x226a3a, 0x6cc04a, 0xe0f890, 3).Spec(0.5))
		p.Add(limb(0, -1, 0, 7.4, 0.3, 0.3), gDark.A(0.7))
		p.Add(circ(0, -5.2, 2.9), mt(0x226a3a, 0x7cca50, 0xe8fa9a, 3).Spec(0.5))
		eye(p, -1.8, -6, 1.2)
		eye(p, 1.8, -6, 1.2)
	})
	defRot("rhino", 11, func(p *Paint) {
		legs(p, 8.4, -2, 1.6, 4.6)
		b := mt(0x16305e, 0x3c78c4, 0xa8e0ff, 4).Spec(0.9)
		p.Add(limb(0, -5, 0, -10, 1.5, 0.6), mGold)
		p.Add(circ(0, -5, 3.3), b)
		p.Add(ell(0, 2.2, 6.2, 6.6, 0), b)
		p.Add(limb(0, -3.4, 0, 8.4, 0.4, 0.3), mt(0x102448, 0x1c3c74, 0x2c5498, 0))
		p.Add(limb(-5, -1.6, 5, -1.6, 0.35, 0.35), mt(0x102448, 0x1c3c74, 0x2c5498, 0))
		eye(p, -2.2, -5.6, 1.1)
		eye(p, 2.2, -5.6, 1.1)
	})
	defRot("spitter", 11, func(p *Paint) {
		legs(p, 7.6, -1, 1.6, 4)
		m := mt(0x43185e, 0x9a4cc4, 0xe8b0ff, 4).Spec(0.7)
		p.Add(ell(0, 3, 5, 6, 0), m)
		p.Add(circ(0, 3, 3.1), mt(0xc0702a, 0xffd050, 0xffffc0, 3).Spec(0.8))
		p.Add(circ(0, -4.2, 3.1), m)
		p.Add(limb(0, -6, 0, -9, 1.3, 1.7), m)
		p.Add(circ(0, -9.2, 1), mInk)
		eye(p, -2, -4.8, 1.1)
		eye(p, 2, -4.8, 1.1)
	})
	def("durian", -20, -24, 20, 20, func(p *Paint) {
		p.Add(limb(0, -14, 1, -21, 1.8, 2.3), mWood)
		sp := mt(0x2c6a34, 0x7cbc48, 0xf0f8a0, 1.6)
		spike := func(x, y, dx, dy, l float64) {
			n := math.Hypot(dx, dy) + 0.01
			dx, dy = dx/n, dy/n
			p.Add(poly(0.35, x-dy*2.1, y+dx*2.1, x+dx*l, y+dy*l, x+dy*2.1, y-dx*2.1), sp)
		}
		for i := 0; i < 26; i++ {
			a := float64(i) * 2 * math.Pi / 26
			spike(math.Cos(a)*13, 1+math.Sin(a)*14, math.Cos(a), math.Sin(a), 5)
		}
		p.Add(ell(0, 1, 14.2, 15, 0), mt(0x1f5a34, 0x68ac44, 0xd4ec7c, 9))
		for j := 0; j < 7; j++ { // หนามบนผิว
			for i := 0; i < 7; i++ {
				x := -12 + float64(i)*4 + float64(j%2)*2
				y := -11 + float64(j)*4
				if math.Hypot(x/12.5, (y-1)/13.5) < 1 {
					spike(x, y+1, x*0.12, -1+(y-1)*0.03, 3.6)
				}
			}
		}
		p.Add(ell(0, 4.6, 9.2, 6.8, 0), mt(0xd8b04c, 0xfff0a8, 0xffffe0, 4).Spec(0.3))
		for _, s := range []float64{-1, 1} {
			p.Add(ell(s*4, 3.6, 1.7, 2.3, 0), mInk)
			p.Add(circ(s*4-0.5, 2.8, 0.7), mGlassW)
			p.Add(ell(s*6.4, 6.6, 1.5, 0.9, 0), mt(0xff8f8f, 0xff9f96, 0xffb0a4, 0).A(0.8))
		}
		p.Add(both(ell(0, 6.4, 1.8, 1.8, 0), box(0, 8, 3, 1.6, 0)), mt(0x8a2440, 0xa92f4c, 0xc9506a, 0))
		p.Add(poly(0.6, -8, -9, -9.4, -16.6, -4.4, -12.8, 0, -18.6, 4.4, -12.8, 9.4, -16.6, 8, -9), mGold)
		for _, x := range []float64{-5, 0, 5} {
			p.Add(circ(x, -10.6, 1.1), mRed.Spec(1))
		}
	})
	def("smash", -20, -16, 20, 18, func(p *Paint) { // ราชาทุเรียนแตก
		for i := 0; i < 5; i++ {
			a := float64(i)*1.26 + 0.4
			x, y := math.Cos(a)*8, 3+math.Sin(a)*7
			p.Add(ell(x, y, 7, 4.4, a), mt(0x1f5a34, 0x68ac44, 0xd4ec7c, 3))
			p.Add(ell(x, y-0.6, 5, 2.8, a), mt(0xd8b04c, 0xffec98, 0xffffe0, 2))
		}
		p.Add(ell(0, 3, 6, 4.6, 0), mt(0xd8a03c, 0xffe070, 0xfffcc0, 4).Spec(0.4))
	})
	crate := func(broken bool) func(p *Paint) {
		return func(p *Paint) {
			fr := []Mat{mRed.Spec(0.8), mt(0xb0502a, 0xffa040, 0xffe0a0, 2).Spec(0.6), mt(0x2a7a3c, 0x7cc850, 0xe0f8a0, 2).Spec(0.6), mt(0x4a1c68, 0x9a50c0, 0xe0b0f8, 2).Spec(0.7), mGold}
			p.Add(box(0, 0.4, 7.9, 7.7, 1.2), mWoodD)
			r := RNG{s: 3}
			for j := 0; j < 2; j++ { // ผลไม้ในลัง
				for i := 0; i < 5; i++ {
					if broken && (i+j)%2 == 0 {
						continue
					}
					p.Add(circ(-5.6+float64(i)*2.8+r.F()*0.6, -5.6+float64(j)*2.6, 2), fr[(i*2+j*3)%5])
				}
			}
			for k := 0.0; k < 3; k++ { // ไม้ด้านหน้า
				y := -0.6 + k*3.2
				if broken && k == 1 {
					p.Add(box(-5, y, 2.8, 1.35, 0.4), mWood)
					p.Add(limb(1.4, y+1, 6.6, y-0.4, 1.3, 1.2), mWood)
					continue
				}
				p.Add(box(0, y, 7.6, 1.4, 0.5), mWood)
				p.Add(limb(-5+k*2, y-0.2, 1+k*2, y+0.1, 0.18, 0.12), mWoodD.A(0.6))
			}
			for _, x := range []float64{-6.7, 6.7} {
				if broken && x > 0 {
					p.Add(limb(x-1, -1.4, x+0.4, 7, 1.1, 1.1), mt(0x6d3a2a, 0xba7643, 0xf0c181, 1.2))
					continue
				}
				p.Add(box(x, 1.4, 1.2, 6.6, 0.5), mt(0x6d3a2a, 0xba7643, 0xf0c181, 1.2))
			}
			if broken {
				p.Add(poly(0.1, -2, -2, 0, 0.6, -1, 1.4, 2.4, 6, 0.6, 1.8, 1.8, 0.4), mt(0x1c1026, 0x2b1a35, 0x3b2a45, 0).A(0.75))
			}
		}
	}
	def("clay", -9, -9, 9, 9, crate(false))
	def("clay2", -9, -9, 9, 9, crate(true))
	for v := 0; v < 3; v++ {
		v := v
		def([]string{"rock0", "rock1", "rock2"}[v], -10, -11, 10, 9, func(p *Paint) {
			r := RNG{s: uint64(v*7 + 3)}
			m := mt(0x4a4664, 0x9a98b0, 0xf0eef4, 6).Tex(0.3)
			p.Add(rough(box(0, 0, 8.3, 8, 4.4), 0.7, 0.35), m)
			for i := 0; i < 2; i++ {
				p.Add(rough(ell(r.F()*7-4, -4+r.F()*5, 3.6+r.F()*1.6, 2.8+r.F(), r.F()), 0.5, 0.5), mt(0x6a6880, 0xb4b2c6, 0xfaf8fc, 2.4).Tex(0.2))
			}
			for i := 0; i < 3; i++ {
				p.Add(rough(circ(r.F()*12-6, 5+r.F()*2.6, 1.6+r.F()), 0.4, 0.8), mt(0x2a6a44, 0x64a850, 0xb8e070, 1.4))
			}
		})
	}
	for v := 0; v < 3; v++ {
		v := v
		def([]string{"foliage0", "foliage1", "foliage2"}[v], -14, -14, 14, 14, func(p *Paint) {
			r := RNG{s: uint64(v*5 + 9)}
			for i := 0; i < 26; i++ {
				a, d := r.F()*6.28, math.Sqrt(r.F())*8.5
				if i > 16 {
					d *= 0.55
				}
				x, y := math.Cos(a)*d, math.Sin(a)*d
				p.Add(ell(x, y, 4.2, 2.3, a+r.F()), []Mat{mt(0x14503f, 0x2f8a4c, 0x74c058, 1.8), mt(0x1f6b4a, 0x4fae4e, 0xb6e36a, 1.8), mt(0x2c7a48, 0x74c850, 0xdcf890, 1.8)}[min(2, i/9)])
			}
			p.Add(circ(r.F()*6-3, r.F()*6-3, 1.2), mt(0xc25a86, 0xffb0cc, 0xffffff, 1))
		})
	}
	artItems()
	artKites()
	artBoss()
	// งานวัด
	def("pillar", -11, -14, 11, 11, func(p *Paint) {
		p.Add(box(0, 2.4, 10, 7.8, 2), mt(0x2c2350, 0x54478c, 0x7c6cb8, 2.4))
		p.Add(box(0, -3, 10, 7.4, 2.4), mt(0x5c4f9c, 0x9484cc, 0xe0d4ff, 2.6).Tex(0.12))
		for i := 0; i < 8; i++ { // ลายดอกพุดตาน
			a := float64(i) * math.Pi / 4
			p.Add(ell(math.Cos(a)*3.1, -3+math.Sin(a)*2.5, 1.9, 0.9, a), mt(0x6a5cac, 0xb8a8ec, 0xf0e8ff, 0.8))
		}
		p.Add(circ(0, -3, 1.6), mGold)
		p.Add(limb(-7, 7, 7, 7, 0.5, 0.5), mGold.A(0.8))
	})
	def("puff", -10, -10, 10, 10, func(p *Paint) { // กลุ่มไฟ
		p.Add(rough(circ(0, 0, 8.4), 1.6, 0.3), mt(0xd8301c, 0xff7a24, 0xffc050, 7))
		p.Add(rough(circ(0, 0, 5.6), 1.2, 0.4), mt(0xff9424, 0xffd050, 0xfff8b0, 5))
		p.Add(rough(circ(0, 0, 3), 0.7, 0.5), mt(0xfff0a0, 0xffffe8, 0xffffff, 2))
	})
	def("boomtile", 0, 0, 40, 40, func(p *Paint) { // กระเบื้องลานวัด 2x2 ช่อง
		p.Add(box(20, 20, 22, 22, 0), mt(0x6c3c34, 0x7c4a3c, 0x8a5644, 0))
		for j := 0.0; j < 2; j++ {
			for i := 0.0; i < 2; i++ {
				m := mt(0xa8643c, 0xd89a60, 0xf4c890, 1.4).Tex(0.16)
				if i == j {
					m = mt(0x9c5836, 0xc88850, 0xe8b880, 1.4).Tex(0.16)
				}
				x, y := 10+i*20, 10+j*20
				p.Add(box(x, y, 9.7, 9.7, 1.4), m)
				if i == j {
					p.Add(cut(circ(x, y, 4.6), circ(x, y, 3.9)), mt(0xb87844, 0xe0a468, 0xf0c890, 0).A(0.55))
					p.Add(circ(x, y, 1.4), mt(0xb87844, 0xe0a468, 0xf0c890, 0).A(0.6))
				}
			}
		}
	})
	defs["boomtile"].x0, defs["boomtile"].y0, defs["boomtile"].x1, defs["boomtile"].y1 = 0, 0, 40, 40
	defs["fair"] = &artDef{x0: 0, y0: 0, x1: W, y1: H, res: 3, f: artFair}
}

// artFair งานวัดยามค่ำ
func artFair(p *Paint) {
	p.Add(box(240, 60, 300, 120, 0), mt(0x5c3c80, 0x3c2a6c, 0x141238, 0))
	p.Add(box(240, 240, 300, 80, 0), mt(0x1c1434, 0x34224c, 0x5c3c80, 0))
	r := RNG{s: 12}
	for i := 0; i < 90; i++ {
		p.Add(circ(r.F()*480, r.F()*60, 0.25+r.F()*0.5), mt(0xffffff, 0xdce4ff, 0xffffff, 0).A(0.8))
	}
	dim := mt(0x241848, 0x503880, 0x9474b8, 7)
	chedi(p, 60, 60, 0.95, dim)
	chedi(p, 420, 60, 0.95, dim)
	chedi(p, 118, 58, 0.55, dim)
	chedi(p, 362, 58, 0.55, dim)
	p.Add(ridge(-56, 4, 5, 0, 2, 13, 1), mt(0x141030, 0x201a44, 0x2c2454, 0))
	stall := func(x, w, y float64, a, b Mat) {
		p.Add(box(x, y+22, w-3, 20, 1), mt(0x5c2c30, 0xe08848, 0xffd880, 0))
		p.Add(box(x, y+36, w-1, 7, 1), mWood)
		n := 6.0
		for i := 0.0; i < n; i++ {
			m := a
			if int(i)%2 == 1 {
				m = b
			}
			x0 := x - w - 2 + i*(2*w+4)/n
			x1 := x0 + (2*w+4)/n
			p.Add(join(0, poly(0.2, x+(x0-x)*0.72, y-9, x+(x1-x)*0.72, y-9, x1, y+4, x0, y+4), circ((x0+x1)/2, y+4, (x1-x0)/2)), m)
		}
	}
	red, white, blue, yel := mt(0x8a1c3c, 0xe04848, 0xff9478, 3), mt(0xc8a8a0, 0xfff0e0, 0xffffff, 3), mt(0x1c4c8c, 0x3c94d8, 0xa0e0ff, 3), mt(0xb0702a, 0xffc048, 0xfff0a0, 3)
	for _, s := range [][3]float64{{34, 34, 70}, {446, 34, 70}, {34, 34, 176}, {446, 34, 176}} {
		if (s[0] < 200) == (s[2] < 100) {
			stall(s[0], s[1], s[2], red, white)
		} else {
			stall(s[0], s[1], s[2], blue, yel)
		}
	}
	p.Add(box(240, 270, 300, 22, 0), mt(0x1c1030, 0x3c2438, 0x6c4040, 0).A(0.8))
}

func artItems() {
	def("orb", -12, -12, 12, 12, func(p *Paint) { // ลูกแก้วใส่ของช่วย
		p.Add(circ(0, 0, 10.6), mt(0x2a4c9c, 0x58a8ec, 0xe4fcff, 5).A(0.55))
		p.Add(cut(circ(0, 0, 10.8), circ(0, 0, 9.6)), mGold)
		p.Add(both(cut(circ(0, 0, 8.8), circ(1.6, 2.2, 9)), box(-4, -4, 8, 8, 1)), mGlassW.A(0.75))
	})
	star := func(r0, r1 float64) S {
		var pt []float64
		for i := 0; i < 10; i++ {
			r := r0
			if i%2 == 1 {
				r = r1
			}
			a := float64(i)*math.Pi/5 - math.Pi/2
			pt = append(pt, math.Cos(a)*r, math.Sin(a)*r)
		}
		return poly(0.9, pt...)
	}
	def("i_star", -8, -8, 8, 8, func(p *Paint) { p.Add(star(6, 2.9), mGold.Spec(1)) })
	def("i_heart", -8, -8, 8, 8, func(p *Paint) {
		p.Add(join(0.6, circ(-2.5, -1.8, 3), circ(2.5, -1.8, 3), poly(0.5, -4.9, -0.4, 4.9, -0.4, 0, 5.2)), mt(0x9c1645, 0xf0476a, 0xffa3a8, 4).Spec(1))
	})
	def("i_shield", -8, -8, 8, 8, func(p *Paint) {
		sh := func(k float64) S {
			return join(1, box(0, -2*k, 5*k, 3.6*k, 1.2), poly(0.8, -4.4*k, 0, 4.4*k, 0, 0, 5.8*k))
		}
		p.Add(sh(1), mGold)
		p.Add(sh(0.74), mt(0x1c5ca0, 0x48b4ec, 0xd8fcff, 3).Spec(1))
	})
	def("i_freeze", -8, -8, 8, 8, func(p *Paint) {
		ice := mt(0x3c8cd0, 0xa8e8ff, 0xffffff, 0.8).Spec(0.6)
		for i := 0; i < 6; i++ {
			a := float64(i) * math.Pi / 3
			c, s := math.Cos(a), math.Sin(a)
			p.Add(limb(0, 0, c*6, s*6, 0.9, 0.7), ice)
			for _, o := range []float64{-0.6, 0.6} {
				p.Add(limb(c*3.4, s*3.4, c*3.4+math.Cos(a+o)*2.4, s*3.4+math.Sin(a+o)*2.4, 0.6, 0.45), ice)
			}
		}
		p.Add(circ(0, 0, 1.8), ice)
	})
	def("i_mine", -9, -9, 9, 9, func(p *Paint) {
		for i := 0; i < 10; i++ {
			a := float64(i) * math.Pi / 5
			p.Add(limb(math.Cos(a)*4, math.Sin(a)*4, math.Cos(a)*7.4, math.Sin(a)*7.4, 1.3, 0.25), mt(0x6a5a2c, 0xc8c060, 0xffffb0, 1))
		}
		p.Add(circ(0, 0, 5.4), mt(0x1c5434, 0x4ca44c, 0xc8f080, 4.5).Spec(0.6))
		p.Add(circ(0, 0, 2.1), mt(0x7e1838, 0xf04840, 0xffc0a0, 1.8).Spec(1))
	})
	def("i_range", -8, -9, 8, 8, func(p *Paint) {
		p.Add(join(1.4, circ(0, 2, 4.4), limb(0, 0, 1.4, -7, 3, 0.4), limb(-3, 1, -4.6, -4, 1.8, 0.3)), mt(0xb02418, 0xff6a28, 0xffc060, 3))
		p.Add(join(1, circ(0.2, 3, 2.7), limb(0.2, 2, 0.9, -2.6, 1.8, 0.3)), mt(0xffa028, 0xffe060, 0xffffc0, 2))
	})
	def("i_bomb", -9, -13, 10, 9, func(p *Paint) { // ประทัดแดงคาดทอง
		p.Add(join(0.3, limb(0.5, -5, 2.4, -8.6, 0.6, 0.5), limb(2.4, -8.6, 5.2, -9.4, 0.5, 0.4)), mt(0x6a4a34, 0xc8a878, 0xf8e8c0, 0.6))
		p.Add(box(0, 1, 5, 6.4, 1.8), mt(0x7e1430, 0xe83c3c, 0xffa080, 4.4).Spec(0.7))
		for _, y := range []float64{-3, 4.8} {
			p.Add(box(0, y, 5.1, 1, 0.5), mGold)
		}
		p.Add(circ(0, 1, 1.9), mGold)
		p.Add(ell(0, -5, 4.3, 1.3, 0), mt(0x5c1028, 0xa82838, 0xd85858, 1))
	})
	def("i_speed", -8, -9, 8, 9, func(p *Paint) {
		p.Add(poly(0.7, 1.6, -7, -4.6, 1, -0.6, 1, -2, 7, 4.8, -1.6, 0.8, -1.6, 3.6, -7), mt(0xc86a1c, 0xffd040, 0xffffb0, 1.8).Spec(0.6))
	})
	def("i_string", -8, -8, 8, 8, func(p *Paint) {
		p.Add(box(0, 0, 3.8, 5, 1), mt(0xa83c78, 0xff90c0, 0xffe0f0, 3))
		for k := -3.0; k <= 3; k += 1.5 {
			p.Add(limb(-3.6, k+0.4, 3.6, k-0.4, 0.25, 0.25), mGlassW.A(0.7))
		}
		p.Add(box(0, -5, 5.4, 1.3, 0.9), mWood)
		p.Add(box(0, 5, 5.4, 1.3, 0.9), mWood)
	})
	def("i_fix", -9, -9, 9, 9, func(p *Paint) {
		for i, q := range [][2]float64{{-3, 3.4}, {3.4, 3.4}, {0.2, -0.4}, {-3, -4}, {3.4, -4}} {
			_ = i
			p.Add(box(q[0], q[1], 2.9, 1.7, 0.6), mWood)
		}
	})
	def("gem0", -6, -6, 6, 6, func(p *Paint) { p.Add(circ(0, 0, 4.4), mt(0x201a38, 0x3c3458, 0x5c527c, 3)) })
	def("gem1", -6, -6, 6, 6, func(p *Paint) { p.Add(circ(0, 0, 4.4), mGold.Spec(1)) })
	for i := 0; i < 2; i++ {
		i := i
		def([]string{"shot0", "shot1"}[i], -9, -4, 7, 4, func(p *Paint) {
			p.Add(limb(-6, 0, 2, 0, 0.5, 2.4), mTeam[i])
			p.Add(ell(2, 0, 2.2, 1.4, 0), mGlassW)
		})
	}
	def("shotE", -5, -5, 5, 5, func(p *Paint) {
		p.Add(circ(0, 0, 3.6), mt(0xb0281c, 0xff8a28, 0xffe880, 3).Spec(0.9))
		p.Add(circ(0, 0, 1.7), mt(0xffe070, 0xfffce0, 0xffffff, 1))
	})
}

func artKites() {
	// ว่าวจุฬา หันหัวไปทางขวา
	def("kite0", -22, -22, 22, 22, func(p *Paint) {
		pt := func(a, r float64) (float64, float64) { return math.Cos(a) * r, math.Sin(a) * r }
		var v []float64
		for i := 0; i < 5; i++ {
			a := float64(i) * 2 * math.Pi / 5
			x, y := pt(a, []float64{19, 17.5, 15, 15, 17.5}[i])
			v = append(v, x, y)
			x, y = pt(a+math.Pi/5, []float64{8, 8.6, 8, 8.6, 8}[i])
			v = append(v, x, y)
		}
		p.Add(poly(1.2, v...), mt(0x8a1a38, 0xe84840, 0xffa880, 2.4))
		w := make([]float64, len(v))
		for i := range v {
			w[i] = v[i] * 0.66
		}
		p.Add(poly(0.8, w...), mt(0xc87020, 0xffc850, 0xfff4b0, 1.6))
		for i := 0; i < 5; i++ {
			x, y := pt(float64(i)*2*math.Pi/5, 14)
			p.Add(limb(0, 0, x, y, 0.45, 0.35), mWood)
			x, y = pt(float64(i)*2*math.Pi/5, 12)
			p.Add(circ(x, y, 1.6), mt(0x7e1838, 0xe0413f, 0xff8d62, 1))
		}
	})
	// ว่าวปักเป้า
	def("kite1", -20, -20, 22, 20, func(p *Paint) {
		p.Add(poly(1.4, 17, 0, 0, -15.5, -15, 0, 0, 15.5), mt(0x3c1758, 0x9a50cc, 0xe8b8ff, 2.4))
		p.Add(poly(1, 11.4, 0, 0, -10.4, -10, 0, 0, 10.4), mt(0x1c6a9c, 0x60ccec, 0xe0ffff, 1.6))
		p.Add(limb(-14, 0, 16, 0, 0.45, 0.45), mWood)
		p.Add(join(0.4, limb(0, -14, 3, 0, 0.4, 0.4), limb(3, 0, 0, 14, 0.4, 0.4)), mWood)
		for _, s := range []float64{-1, 1} {
			p.Add(limb(-13, s*1.4, -19, s*4.6, 1, 0.4), mt(0xa83c78, 0xff90c0, 0xffe0f0, 1))
		}
	})
	def("tail0", -4, -5, 4, 5, func(p *Paint) {
		p.Add(join(0.4, poly(0.5, 0, 0, -3, -3.6, 3, -3.6), poly(0.5, 0, 0, -3, 3.6, 3, 3.6)), mGold)
	})
	wing := func(p *Paint, x, y, rx, ry, a float64) {
		p.Add(ell(x, y, rx, ry, a), mt(0x8cc0e4, 0xd4f0ff, 0xffffff, 0).A(0.72))
		p.Add(ell(x, y, rx*0.7, ry*0.5, a), mGlassW.A(0.4))
	}
	def("dragonfly", -14, -13, 13, 13, func(p *Paint) {
		for _, s := range []float64{-1, 1} {
			wing(p, 1, s*6.4, 2.3, 6.6, s*0.25)
			wing(p, -2.6, s*5.6, 2, 5.8, s*0.5)
		}
		m := mt(0x7a1c30, 0xec4c40, 0xffb080, 2).Spec(0.8)
		p.Add(limb(0, 0, -12.6, 0, 1.9, 0.9), m)
		for k := 0.0; k < 4; k++ {
			p.Add(limb(-3-k*2.6, -1.4, -3-k*2.6, 1.4, 0.3, 0.3), mGold.A(0.8))
		}
		p.Add(circ(2.4, 0, 3.2), m)
		p.Add(circ(7, 0, 2.9), m)
		for _, s := range []float64{-1, 1} {
			p.Add(circ(8.2, s*1.9, 1.7), mWhite)
			p.Add(circ(8.8, s*1.9, 0.9), mInk)
		}
	})
	def("moth", -14, -14, 14, 14, func(p *Paint) {
		for _, s := range []float64{-1, 1} {
			p.Add(ell(3, s*7, 5, 6.4, -s*0.5), mt(0x7a4a2c, 0xe0a868, 0xfff0c8, 2.4))
			p.Add(ell(-4, s*5.6, 4, 5, s*0.6), mt(0x7a3c34, 0xc88058, 0xf8d0a0, 2.4))
			p.Add(circ(3.6, s*7.6, 2.2), mt(0xb0502a, 0xffb050, 0xffe8a0, 1))
			p.Add(circ(3.6, s*7.6, 1.1), mInk)
			p.Add(limb(6, s*0.8, 10.6, s*4, 0.45, 0.35), mWoodD)
		}
		p.Add(limb(-6, 0, 4, 0, 1.8, 2.2), mt(0x5a3024, 0xa06a48, 0xf0c898, 2).Tex(0.3))
		p.Add(circ(6, 0, 2.5), mt(0x5a3024, 0xb07850, 0xf8d4a8, 2))
		for _, s := range []float64{-1, 1} {
			p.Add(circ(7, s*1.3, 1), mInk)
		}
	})
	def("beetle", -13, -12, 13, 12, func(p *Paint) {
		for _, x := range []float64{-5, 0, 5} {
			for _, s := range []float64{-1, 1} {
				p.Add(limb(x, s*5, x-2, s*9.6, 0.9, 0.45), mInk)
			}
		}
		b := mt(0x14305e, 0x3478c8, 0xa0e4ff, 5).Spec(1)
		p.Add(circ(6.6, 0, 4.4), b)
		p.Add(ell(-1.6, 0, 9, 7, 0), b)
		p.Add(limb(-10, 0, 5, 0, 0.45, 0.45), mt(0x0c2048, 0x18386c, 0x285090, 0))
		for _, q := range [][2]float64{{-4, -3.6}, {-4, 3.6}, {1.6, -3.4}, {1.6, 3.4}} {
			p.Add(circ(q[0], q[1], 1.4), mGold)
		}
		for _, s := range []float64{-1, 1} {
			p.Add(circ(8.6, s*2.2, 1.6), mWhite)
			p.Add(circ(9.2, s*2.2, 0.85), mInk)
		}
	})
}

func artBoss() {
	angry := func(p *Paint, x, y, r float64) {
		p.Add(circ(x, y, r), mWhite.Spec(0.6))
		p.Add(circ(x-r*0.35, y+r*0.1, r*0.5), mt(0x7e1020, 0xe02838, 0xff8070, 0))
		p.Add(circ(x-r*0.4, y+r*0.1, r*0.24), mInk)
		p.Add(limb(x-r*1.1, y-r*0.35, x+r*0.9, y-r*1.15, r*0.28, r*0.36), mInk)
	}
	def("queen", -40, -34, 40, 26, func(p *Paint) {
		m := mt(0x3c1658, 0x8c44b8, 0xe4a8ff, 9).Spec(0.7)
		w := mt(0x8cc0e4, 0xd8f4ff, 0xffffff, 0)
		p.Add(ell(12, -20, 6, 16, 0.75), w.A(0.65))
		p.Add(ell(-2, -20, 6.4, 15, -0.2), w.A(0.7))
		p.Add(ell(-2, -20, 3.4, 11, -0.2), mGlassW.A(0.4))
		for i, x := range []float64{-10, -2, 8, 18} {
			p.Add(join(0.4, limb(x, 7, x-4, 15, 1, 0.8), limb(x-4, 15, x-8+float64(i), 23, 0.8, 0.4)), mInk)
		}
		p.Add(ell(14, 1, 21, 9.6, 0.06), m)
		for k := 0.0; k < 5; k++ {
			p.Add(both(ell(14, 1, 20.4, 9, 0.06), limb(1+k*7, -12, -1+k*7, 12, 1.5, 1.5)), mt(0xc84c80, 0xff98b8, 0xffd8e8, 2).A(0.85))
		}
		p.Add(circ(-7, 0, 9), m)
		p.Add(circ(-20, -1, 9), m)
		p.Add(limb(-26, 4, -38, 12, 1.4, 0.4), mt(0x5c1030, 0xc83850, 0xffa0a0, 1).Spec(1))
		angry(p, -22, -3, 4.6)
		p.Add(poly(0.7, -28, -8.6, -30, -19, -24.4, -13.6, -20, -21, -15.6, -13.6, -10, -19, -12, -8.6), mGold)
		for _, x := range []float64{-25, -20, -15} {
			p.Add(circ(x, -10.8, 1.2), mRed.Spec(1))
		}
	})
	def("grubhead", -24, -20, 24, 20, func(p *Paint) {
		m := mt(0xa83c1c, 0xffa040, 0xfff0a0, 12).Spec(0.6)
		for _, s := range []float64{-4, 6} {
			p.Add(limb(s, -11, s-4, -18, 0.9, 0.7), mWoodD)
			p.Add(circ(s-4, -18, 1.9), mRed.Spec(1))
		}
		p.Add(circ(0, 0, 14.4), m)
		p.Add(ell(-14, 6, 5, 2, -0.5), mWoodD)
		p.Add(ell(-14, 11, 5, 2, 0.4), mWoodD)
		angry(p, -9, -3, 4.4)
		angry(p, 2.6, -4, 4)
		p.Add(both(ell(-5, 6.4, 5, 4, 0), box(-5, 9, 7, 3, 0)), mt(0x5c1428, 0x8c2838, 0xb84450, 0))
	})
	def("grubseg", -15, -15, 15, 16, func(p *Paint) {
		for _, x := range []float64{-5, 5} {
			p.Add(limb(x, 9, x, 14, 1.6, 1.2), mWoodD)
		}
		p.Add(circ(0, 0, 12), mt(0xa03c1c, 0xf88c38, 0xffe490, 10).Spec(0.5))
		p.Add(circ(0, -1, 4.4), mt(0x3c8c3c, 0x9cd850, 0xf0ffa0, 3))
	})
	def("king", -40, -30, 40, 28, func(p *Paint) {
		for i, x := range []float64{-14, -2, 10, 22} {
			p.Add(join(0.4, limb(x, 9, x-3, 17, 1.8, 1.4), limb(x-3, 17, x-8+float64(i)*1.4, 24, 1.3, 0.7)), mTread)
		}
		p.Add(join(1, limb(-20, -6, -32, -13, 3.2, 2.2), limb(-32, -13, -36, -25, 2.2, 0.6)), mGold.Spec(1))
		p.Add(join(1, limb(-20, 5, -31, 7, 2.6, 1.8), limb(-31, 7, -38, 1, 1.8, 0.5)), mGold.Spec(1))
		m := mt(0x26243c, 0x6c6c8c, 0xe4e8f8, 11).Spec(1)
		p.Add(join(4, ell(8, -3, 25, 15.4, 0), box(8, 6, 24, 6, 5)), m)
		p.Add(ell(-15, -1, 11, 11, 0), mt(0x2c2a44, 0x7c7c9c, 0xf0f4ff, 8).Spec(1))
		dk := mt(0x1c1a30, 0x2c2a44, 0x3c3a54, 0)
		p.Add(limb(-4, -13.6, -3, 11, 0.6, 0.6), dk)
		p.Add(limb(-3, -4, 31, -6, 0.5, 0.4), dk)
		for _, q := range [][2]float64{{4, -10}, {14, -11}, {24, -8}, {4, 5}, {15, 5}, {26, 4}} {
			p.Add(circ(q[0], q[1], 1.3), mGold.Spec(1))
		}
		angry(p, -17, -3, 4.6)
	})
}
