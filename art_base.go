package main

import "math"

// ---------- ตัวเอก ของในฉาก และแมลงของเกมกระโดด ----------

func init() {
	artHeroes()
	artThings()
	artBugs()
}

var (
	gLeaf  = mt(0x1f6b4a, 0x4fae4e, 0xb6e36a, 2)
	gDark  = mt(0x14503f, 0x2f8a4c, 0x7cc75a, 2)
	mWood  = mt(0x5b2f26, 0xa9683c, 0xe8b274, 2.4).Tex(0.25)
	mWoodD = mt(0x3e1f22, 0x7d4630, 0xb97a4c, 2)
	mGold  = mt(0xa4521f, 0xf0ae33, 0xffeb94, 3).Spec(0.9)
	mRed   = mt(0x7e1838, 0xe0413f, 0xff8d62, 2).Spec(0.35)
	mWhite = mt(0xd9b9a0, 0xfff3df, 0xffffff, 2)
	mInk   = mt(0x1c1026, 0x2b1a35, 0x4a3355, 0)
)

// eyes ดวงตาใช้ร่วมกันทั้งสองตัว
func eyes(p *Paint, x, y float64) {
	for _, o := range []float64{-3.1, 3.1} {
		p.Add(ell(x+o, y, 1.55, 2.15, 0), mInk)
		p.Add(circ(x+o-0.45, y-0.75, 0.62), mt(0xffffff, 0xffffff, 0xffffff, 0))
		p.Add(circ(x+o+0.5, y+0.9, 0.3), mt(0xffffff, 0xffffff, 0xffffff, 0).A(0.7))
	}
}

func artHeroes() {
	// เงาะ: ขนนุ่มโค้งปลายเขียวรอบตัว
	hair := func(p *Paint, n int, r0, r1 float64, off float64, front bool) {
		for i := 0; i < n; i++ {
			an := off + float64(i)*2*math.Pi/float64(n)
			c, s := math.Cos(an), math.Sin(an)
			if front && s > -0.25 {
				continue
			}
			l := r1 * (0.92 + 0.16*hash2(i, n))
			mx, my := c*(r0+l)/2, s*(r0+l)/2
			bend := 0.16
			ex, ey := l*math.Cos(an+bend), l*math.Sin(an+bend)
			p.Add(join(0.6, limb(c*r0, s*r0, mx, my, 1.35, 0.95), limb(mx, my, ex, ey, 0.95, 0.4)), mRed)
			p.Add(limb((mx+ex*2)/3, (my+ey*2)/3, ex, ey, 0.6, 0.38), mt(0x6f8a2c, 0xb9cf4a, 0xf0f39a, 1))
		}
	}
	def("hero0", -15, -15, 15, 13, func(p *Paint) {
		hair(p, 26, 6, 13.2, 0.1, false)
		p.Add(circ(0, 0, 8.9), mt(0x8a1a3c, 0xe5463f, 0xff9a63, 7).Spec(0.3))
		hair(p, 17, 6.6, 10.4, 0.3, true)
		p.Add(rough(ell(0.6, 1.6, 7.1, 5.7, 0), 0.25, 0.8), mt(0xc9566a, 0xf08a7f, 0xffb3a0, 1))
		p.Add(ell(0.6, 1.8, 6.4, 5.0, 0), mt(0xe3c4b4, 0xfff6ea, 0xffffff, 4).Spec(0.5))
		for _, o := range []float64{-4.6, 5.8} {
			p.Add(ell(o, 3.6, 1.5, 0.95, 0), mt(0xff8f8f, 0xff9f96, 0xffb0a4, 0).A(0.75))
		}
		p.Add(both(ell(0.7, 3.6, 1.5, 1.5, 0), box(0.7, 5, 3, 1.35, 0)), mt(0x8a2440, 0xa92f4c, 0xc9506a, 0))
		p.Add(limb(0, -8, 0.6, -11, 0.9, 0.7), mWoodD)
		p.Add(join(0.2, ell(3.4, -11.2, 3.3, 1.5, -0.35), limb(0.6, -10.4, 3, -11, 0.5, 0.5)), gLeaf)
	})
	def("hero1", -14, -15, 14, 13, func(p *Paint) {
		p.Add(ell(0, 0.6, 11.2, 9.6, 0), mt(0x38124f, 0x7d3aa6, 0xc487e6, 8).Spec(0.75))
		p.Add(rough(ell(0.6, 2, 7.9, 6, 0), 0.25, 0.8), mt(0x9a3f7a, 0xd06f9e, 0xf0a0bd, 1))
		p.Add(ell(0.6, 2.2, 7.2, 5.3, 0), mt(0xe3c4c4, 0xfff6ee, 0xffffff, 4).Spec(0.4))
		for _, o := range []float64{-5.2, 6.4} {
			p.Add(ell(o, 4, 1.5, 0.95, 0), mt(0xff8f8f, 0xff9fa6, 0xffb0b4, 0).A(0.75))
		}
		p.Add(both(ell(0.7, 4, 1.5, 1.5, 0), box(0.7, 5.4, 3, 1.35, 0)), mt(0x7a2450, 0x9a2f5c, 0xc9507a, 0))
		mangoCap(p)
	})
	// ด้านหลัง ใช้ตอนเดินขึ้นในเกมมองจากบน
	def("back0", -15, -15, 15, 13, func(p *Paint) {
		hair(p, 26, 6, 13.2, 0.1, false)
		p.Add(circ(0, 0, 8.9), mt(0x8a1a3c, 0xe5463f, 0xff9a63, 7).Spec(0.3))
		for _, r := range []float64{7.6, 4.6, 1.8} {
			hair(p, int(6+r*1.6), r*0.5, r+2.6, r, false)
		}
		p.Add(limb(0, -8, 0.6, -11, 0.9, 0.7), mWoodD)
		p.Add(join(0.2, ell(3.4, -11.2, 3.3, 1.5, -0.35), limb(0.6, -10.4, 3, -11, 0.5, 0.5)), gLeaf)
	})
	def("back1", -14, -15, 14, 13, func(p *Paint) {
		p.Add(ell(0, 0.6, 11.2, 9.6, 0), mt(0x38124f, 0x7d3aa6, 0xc487e6, 8).Spec(0.75))
		mangoCap(p)
	})
	def("ko", -6, -4, 6, 4, func(p *Paint) {
		for _, o := range []float64{-3.1, 3.1} {
			p.Add(limb(o-1.3, -1.3, o+1.3, 1.3, 0.5, 0.5), mInk)
			p.Add(limb(o+1.3, -1.3, o-1.3, 1.3, 0.5, 0.5), mInk)
		}
	})
	def("eyes", -6, -4, 6, 4, func(p *Paint) { eyes(p, 0, 0) })
	def("blink", -6, -4, 6, 4, func(p *Paint) {
		for _, o := range []float64{-3.1, 3.1} {
			p.Add(cut(circ(o, -0.6, 1.9), circ(o, -1.5, 2)), mInk)
		}
	})
	def("foot0", -4, -3, 5, 3, func(p *Paint) { p.Add(ell(0.5, 0, 3.3, 2.1, 0), mt(0x5e1230, 0xa92540, 0xe45a55, 2).Spec(0.3)) })
	def("foot1", -4, -3, 5, 3, func(p *Paint) { p.Add(ell(0.5, 0, 3.3, 2.1, 0), mt(0x2a0d3d, 0x5a2680, 0x9a5cc4, 2).Spec(0.3)) })
	def("hand0", -3, -3, 3, 3, func(p *Paint) { p.Add(circ(0, 0, 1.9), mRed) })
	def("hand1", -3, -3, 3, 3, func(p *Paint) { p.Add(circ(0, 0, 1.9), mt(0x38124f, 0x7d3aa6, 0xc487e6, 2)) })
}

// mangoCap กลีบเลี้ยงกับขั้วมังคุด
func mangoCap(p *Paint) {
	for _, q := range [][5]float64{{-7.2, -6.2, 4.6, 2.7, -0.35}, {7.2, -6.2, 4.6, 2.7, 0.35}, {-2.6, -8.4, 4.3, 2.7, 0.15}, {3.4, -8.2, 4.2, 2.6, -0.1}, {0.2, -5.6, 3.7, 2.5, 0}} {
		p.Add(ell(q[0], q[1], q[2], q[3], q[4]), mt(0x1d6b48, 0x57b254, 0xc4ea76, 2.6).Spec(0.25))
	}
	p.Add(limb(0.2, -9, 0.6, -12.6, 1.3, 1.6), mWood)
}

func artThings() {
	def("crate", 0, 0, 16, 16, func(p *Paint) {
		p.Add(box(8, 8, 8, 8, 1.4), mWoodD)
		for i := 0.0; i < 3; i++ {
			p.Add(box(8, 3.9+i*4.1, 6.6, 1.85, 0.5), mWood)
		}
		p.Add(limb(3, 12.6, 13, 3.4, 1.25, 1.25), mt(0x6d3a2a, 0xc98549, 0xf6cd8c, 1.3).Tex(0.2))
		for _, o := range []float64{1.5, 14.5} {
			p.Add(box(o, 8, 1.5, 8, 0.7), mt(0x6d3a2a, 0xba7643, 0xf0c181, 1.5).Tex(0.2))
			for _, q := range []float64{2.2, 13.8} {
				p.Add(circ(o, q, 0.6), mt(0x4a2a2a, 0xf4d9a4, 0xffffff, 0))
			}
		}
	})
	for i, n := range []string{"plankL", "plankM", "plankR"} {
		i := i
		def(n, 0, -1, 16, 9, func(p *Paint) {
			x0, x1 := 0.0, 16.0
			if i == 0 {
				x0 = 0.5
			}
			if i == 2 {
				x1 = 15.5
			}
			p.Add(box((x0+x1)/2, 3.2, (x1-x0)/2+0.2, 3.0, 1.2), mWood)
			for k := 0.0; k < 3; k++ {
				y := 1.8 + k*1.5
				p.Add(limb(2+k*3, y, 7+k*3, y+0.2, 0.22, 0.12), mWoodD.A(0.7))
			}
			if i != 1 {
				rx := 3.5 + float64(i)*4.5
				p.Add(box(rx, 3.2, 1.3, 3.7, 0.9), mt(0x8a6a3a, 0xe2c27c, 0xfff0bd, 1.2))
				p.Add(limb(rx-1, 2.4, rx+1, 1.8, 0.2, 0.2), mWoodD.A(0.6))
				p.Add(limb(rx-1, 4.6, rx+1, 4, 0.2, 0.2), mWoodD.A(0.6))
			}
		})
	}
	def("rotten", 0, -1, 16, 9, func(p *Paint) { // ไม้ผุ แตกเป็นท่อน
		old := mt(0x6e5a44, 0xc4a878, 0xf6e6b8, 2).Tex(0.4)
		p.Add(rough(box(3.9, 3.2, 3.6, 2.8, 0.8), 0.4, 0.7), old)
		p.Add(rough(box(11.9, 3.5, 3.5, 2.6, 0.8), 0.4, 0.7), old)
		p.Add(limb(7.4, 0.8, 8.2, 5.6, 0.3, 0.2), mInk.A(0.7))
		p.Add(limb(2, 2.4, 5, 4.6, 0.3, 0.15), mWoodD.A(0.8))
		p.Add(limb(10.6, 4.6, 13.6, 2.2, 0.3, 0.15), mWoodD.A(0.8))
	})
	def("firefly2", -7, -8, 7, 8, func(p *Paint) { // ไอคอนหิ่งห้อย
		for _, s := range []float64{-1, 1} {
			p.Add(ell(s*3.4, -2.4, 3.6, 1.8, s*-0.5), mt(0xb0d8f8, 0xecf8ff, 0xffffff, 0).A(0.9))
		}
		p.Add(ell(0, 1.4, 3.4, 4.6, 0), mt(0xf09a2a, 0xffe25a, 0xffffc4, 3).Spec(0.8))
		p.Add(circ(0, -4, 2.5), mt(0x2a1a38, 0x4c3860, 0x7c6494, 2))
	})
	def("thorn", 0, 2, 16, 17, func(p *Paint) {
		for i, q := range [][3]float64{{2.5, 5.5, -0.8}, {8, 3.5, 0.2}, {13.4, 5.2, 0.9}} {
			p.Add(poly(0.5, q[0]-2.2, 17, q[0]+q[2], q[1], q[0]+2.2, 17), mt(0x3e2350, 0x8e5a86, 0xf3c4bd, 2.4).Spec(0.4))
			_ = i
		}
	})
	def("drum", -1, -1, 17, 17, func(p *Paint) {
		p.Add(join(0, box(8, 9, 7.2, 6.8, 3.2)), mRed)
		for i := 0.0; i < 5; i++ {
			p.Add(limb(2+i*3, 5, 3.4+i*3, 13.6, 0.3, 0.3), mGold)
			p.Add(limb(3.4+i*3, 5, 2+i*3, 13.6, 0.3, 0.3), mGold)
		}
		p.Add(ell(8, 3.2, 8, 2.9, 0), mWoodD)
		p.Add(ell(8, 2.6, 7.3, 2.3, 0), mt(0xd9a878, 0xffecc9, 0xffffff, 1.5))
		p.Add(ell(8, 2.6, 2.6, 0.9, 0), mt(0x5b2f26, 0x8a5038, 0xa96a48, 0))
	})
	def("post", -2, -34, 18, 2, func(p *Paint) {
		p.Add(limb(0, 1, 0, -30, 1.5, 1.1), mWood)
		p.Add(join(1, limb(0, -29, 14, -31.5, 0.9, 0.8), limb(0, -22, 6, -30, 0.6, 0.6)), mWood)
		p.Add(ell(0, 0.8, 4, 1.4, 0), gDark)
	})
	for i, n := range []string{"lamp0", "lamp1"} {
		i := i
		def(n, -9, -1, 9, 21, func(p *Paint) {
			body := mt(0x4a4058, 0x8b7f96, 0xc3b8c6, 6)
			if i == 1 {
				body = mt(0xe0452e, 0xffa23c, 0xfff2a6, 6).Spec(0.3)
			}
			p.Add(limb(0, 0, 0, 3, 0.35, 0.35), mInk)
			p.Add(ell(0, 9, 7.6, 6.2, 0), body)
			for _, o := range []float64{-4.4, 0, 4.4} {
				w := 6.0 - abs(o)*0.22
				p.Add(limb(o*0.75, 9-w, o*0.75+0.01, 9+w, 0.28, 0.28), mRed.A(0.55))
			}
			p.Add(box(0, 3.1, 3.8, 1, 0.5), mGold)
			p.Add(box(0, 14.9, 3.8, 1, 0.5), mGold)
			for _, o := range []float64{-1.4, 0, 1.4} {
				p.Add(limb(o, 16, o*1.3, 20, 0.4, 0.3), mRed)
			}
		})
	}
	def("gate", -30, -48, 30, 1, func(p *Paint) {
		for _, x := range []float64{-20, 20} {
			p.Add(box(x, -17, 2.2, 18, 0.8), mt(0x7e1f2f, 0xd8453f, 0xff9a6b, 2.2))
			p.Add(box(x, -1.5, 3.8, 2.5, 0.8), mt(0x6e6480, 0xb9aec6, 0xf2ecf4, 1.5))
			p.Add(box(x, -31, 3, 1, 0.5), mGold)
		}
		roof := func(y, w, h float64) {
			p.Add(poly(0.6, -w-4, y-1.5, -w+2, y-2.4, -w*0.42, y-h, w*0.42, y-h, w-2, y-2.4, w+4, y-1.5, w-1, y+1, -w+1, y+1), mt(0x2c6a52, 0x4fae6a, 0xc0ec92, 2.2))
			for k := -w + 5; k <= w-5; k += 3.4 {
				p.Add(limb(k*0.55, y-h+1, k, y-0.4, 0.22, 0.3), gDark.A(0.6))
			}
			p.Add(box(0, y+0.9, w-1, 0.8, 0.4), mGold)
		}
		roof(-32, 24, 7)
		roof(-38.6, 14, 6.4)
		p.Add(limb(0, -44, 0, -47.5, 0.9, 0.3), mGold)
	})
	def("bell", -10, -1, 10, 21, func(p *Paint) {
		p.Add(cut(circ(0, 2, 2.2), circ(0, 2, 1.1)), mWoodD)
		p.Add(circ(0, 18.6, 1.8), mWoodD)
		p.Add(join(1.5, ell(0, 8.5, 5.8, 5.6, 0), poly(0.6, -5.7, 8, 5.7, 8, 7.8, 16.6, -7.8, 16.6)), mt(0xa4521f, 0xf0ae33, 0xffeb94, 6).Spec(1))
		p.Add(box(0, 16.6, 8.8, 1.3, 1.1), mGold)
		p.Add(box(0, 11.6, 6.4, 0.45, 0.4), mt(0x8a4a1c, 0xc4801f, 0xe0a030, 0))
	})
	def("heart", -8, -8, 8, 8, func(p *Paint) {
		p.Add(join(0.6, circ(-2.9, -2, 3.4), circ(2.9, -2, 3.4), poly(0.5, -5.6, -0.4, 5.6, -0.4, 0, 6)), mt(0x9c1645, 0xf0476a, 0xffa3a8, 4).Spec(1))
	})
	def("raft", 0, -1, 48, 11, func(p *Paint) {
		for i := 0.0; i < 3; i++ {
			p.Add(box(24, 2+i*3, 23.8, 1.8, 1.7), mt(0x2f7a48, 0x79c257, 0xe0f59a, 1.8))
		}
		for _, x := range []float64{9, 24, 39} {
			p.Add(box(x, 5, 1.4, 5.4, 0.8), mt(0x8a6a3a, 0xe2c27c, 0xfff0bd, 1.2))
		}
	})
}

func artBugs() {
	shell := func(p *Paint) {
		p.Add(circ(-1, -8.6, 6.6), mt(0x7a2f2a, 0xf08a3c, 0xffdf8f, 5.5).Spec(0.7))
		var sp []S
		for i := 0; i < 26; i++ { // ก้นหอย
			t := float64(i) / 26
			an := t*11 + 0.6
			r := 5.2 * (1 - t)
			sp = append(sp, circ(-1+math.Cos(an)*r, -8.6+math.Sin(an)*r, 0.62-0.2*t))
		}
		p.Add(join(0.5, sp...), mt(0x8a3a2a, 0xb9552c, 0xd97a3c, 0))
	}
	def("snail", -11, -18, 13, 1, func(p *Paint) {
		p.Add(join(1.2, limb(-9.5, -1.2, 7, -2, 1, 2.2), limb(7, -2, 9.6, -6.6, 2.3, 2.6)), mt(0xa8674e, 0xf4c795, 0xfff0cf, 2.4).Spec(0.3))
		shell(p)
		for _, o := range [][2]float64{{8.6, -13.2}, {11.4, -12.6}} {
			p.Add(limb(9.8, -8, o[0], o[1], 0.6, 0.5), mt(0xa8674e, 0xf4c795, 0xfff0cf, 1))
			p.Add(circ(o[0], o[1], 1.3), mWhite)
			p.Add(circ(o[0]+0.35, o[1], 0.7), mInk)
		}
	})
	hop := func(up bool) func(p *Paint) {
		return func(p *Paint) {
			kx, ky := -7.0, -12.0
			if up {
				kx, ky = -11, -3
			}
			g := mt(0x22683a, 0x6cc04a, 0xdcf58a, 3).Spec(0.35)
			p.Add(join(0.4, limb(-2, -5, kx, ky, 1.7, 0.9), limb(kx, ky, kx-3.5, ky+10.5*map[bool]float64{true: 0.35, false: 1}[up], 0.8, 0.6)), gDark)
			p.Add(limb(3, -3, 5.5, 0, 0.7, 0.5), gDark)
			p.Add(join(1.5, ell(-1.5, -5.4, 8.6, 3.4, -0.12), circ(7, -7.6, 3.7)), g)
			p.Add(poly(0.5, -10, -5.4, 3, -8.8, 1, -4.6), mt(0x2f8a4c, 0x9ad85a, 0xeefaa8, 1))
			p.Add(join(0.2, limb(8, -10.6, 10.4, -15, 0.35, 0.3), limb(10.4, -15, 13, -15.6, 0.3, 0.25)), gDark)
			p.Add(circ(8.6, -8.4, 1.7), mWhite)
			p.Add(circ(9, -8.3, 0.95), mInk)
		}
	}
	def("hopper", -13, -17, 14, 2, hop(false))
	def("hopper2", -17, -17, 14, 4, hop(true))
	for i, n := range []string{"fly", "fly2"} {
		dy := -5.0 + float64(i)*6
		def(n, -13, -14, 13, 8, func(p *Paint) {
			for _, o := range []float64{-3.5, 2} {
				p.Add(ell(o, -5+dy*0.6, 3, 6, map[bool]float64{true: -0.5, false: 0.5}[o < 0]), mt(0x9fc8e6, 0xd8f0ff, 0xffffff, 0).A(0.75))
			}
			p.Add(ell(-3.5, 1, 6.4, 3.3, -0.1), mt(0x38124f, 0x8a4bb0, 0xd79af0, 3).Spec(0.4))
			for _, o := range []float64{-7, -4, -1} {
				p.Add(limb(o, -1.6, o-0.4, 3.6, 0.45, 0.45), mt(0xf0a0bd, 0xf7b9cf, 0xffd6e2, 0).A(0.8))
			}
			p.Add(circ(4.6, 0, 3.4), mt(0x38124f, 0x7d3aa6, 0xc487e6, 3).Spec(0.3))
			p.Add(limb(7, 1.4, 11.6, 3.6, 0.6, 0.2), mInk)
			p.Add(circ(5.9, -0.8, 1.7), mWhite)
			p.Add(circ(6.4, -0.7, 0.9), mInk)
		})
	}
}
