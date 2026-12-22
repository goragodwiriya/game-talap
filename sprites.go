package main

import (
	"image"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

// สไปรต์ทั้งหมดวาดเองเป็นตัวอักษร หนึ่งตัวคือหนึ่งพิกเซล รหัสสีอยู่ใน pal
// ชื่อที่ขึ้นต้นด้วย * วาดครึ่งซ้าย แล้วสะท้อนเป็นครึ่งขวาให้เอง
// X x v คือสีเข้ม กลาง อ่อน ที่เปลี่ยนตามทีม
var art = map[string]string{
	// ตัวเอก: เงาะ กับ มังคุด
	"*hero0": `
....r..e
.r...r.E
..r.krrr
r..krrrr
.rkrrrrr
..krrwww
rrkrwwww
..krwwww
.rkrwwww
r.kRwwww
..kRrwww
.r.kRrrr
....kkkk`,
	"*hero1": `
.......E
...ee.eE
..eEeeee
..keEEEe
.kppkEEE
kppppppp
kpmppwww
kpmpwwww
kpppwwww
kPppwwww
kPPpwwww
.kPPpppp
..kkkkkk`,
	// รถถัง มองจากด้านบน หันขึ้น
	"*tank": `
.......k
......kl
......kl
kkk...kl
kGk.kkkl
kgkkXXkl
kGkXxxkl
kgkXxvkk
kGkXxvvv
kgkXxvvv
kGkXxxvv
kgkXxxxx
kGkXXxxx
kgkkXXXX
kGk.kkkk
kkk.....`,
	"*tankb": `
.......k
......kl
......kl
kkk...kl
kgk.kkkl
kGkkXXkl
kgkXxxkl
kGkXxvkk
kgkXxvvv
kGkXxvvv
kgkXxxvv
kGkXxxxx
kgkXXxxx
kGkkXXXX
kgk.kkkk
kkk.....`,
	"*ant": `
.....k..
......k.
......kk
.k...kNn
..k.kNnn
..kkkNwk
.....kNn
.k....kk
..kkkkNn
.....kNn
..kkkNno
.k..kNno
.k..kNno
.....kNn
......kk`,
	"*cricket": `
...k....
....k...
.....kkk
....kEtt
....kEkt
.....kEt
.kk.kEte
kEekkEte
kEe.kEte
.kEekEte
..kkkEte
..kEkEte
.kEk.kEt
.kk..kEt
......kk`,
	"*rhino": `
.......y
......kY
...k..kY
...kk.kY
....kkBY
.kk.kBbb
k..kBbkb
..kBBbbb
kkkBbbck
..kBbcbk
.kkBbbbk
k.kBbbbk
..kBBbbk
.kkkBBbk
k...kBBk
......kk`,
	"*spitter": `
......kk
.....kPm
......kP
.k...kPp
..kkkPyk
....kPpp
.kkkPppp
k..kPpmm
..kPpmyy
kkkPpmyy
..kPppmm
k.kkPppp
.kk.kPpp
.....kPP
......kk`,
	"*durian": `
...........nnkk.
...........kNnn.
............kNnn
.......t.....kNn
.....E.kt..t.kkk
......kEet.ket.E
....t.kEeekeeekt
....kkEeteeeteee
..E.kEeeteeteeet
...kkEteeeeeteee
.t.kEeeetyeeeety
..kkEeteeeteeete
E.kEeeeeteeeteee
.kkEetyeeeteeeee
..kEeeeteekkeeet
tkkEteeeekwkkeee
.kEeeeteekkkkeet
.kEetyeeekkkkeee
EkEeeeeteekkeeey
.kEeteeeeeeeeete
tkEeeemmeeeeeeek
.kEetemmeeetekkk
.kkEeeeeeteeeeke
E.kEeteeteeeeeee
..kEEeeteeteetee
.tkkEeeeeeeteeet
...kEEeteeteeete
..E.kEEeeeeeteee
....kkEEeteeteee
...t.kkkEEEeeeee
.....E.kkkkEEEEE
.........t.kkkkk`,
	"clay": `
.kkkkkkkkkkkkkk.
kroekoorkeerkoyk
krrrooooeeerooyk
ksssssssssssssYk
kskssssksssskssk
knnnnnnnnnnnnnNk
kkkkkkkkkkkkkkkk
ksssssssssssssYk
kskssssksssskssk
knnnnnnnnnnnnnNk
kkkkkkkkkkkkkkkk
ksssssssssssssYk
kskssssksssskssk
knnnnnnnnnnnnnNk
kNNNNNNNNNNNNNNk
.kkkkkkkkkkkkkk.`,
	"clay2": `
................
.ko..k.r..k..e..
kroo.koe.ero.ok.
ksssk.sss.kssYk.
.sksskksskssksk.
knnn..nnnn.nnNk.
kkkkk.kkkk.kkkkk
ksss..sssssk.sYk
kskssk.sksss..sk
knnnnk..nnnnk.Nk
kkkkkkk.kkkkkkkk
ks.ssssk.ssssYk.
.ksksss..ksskssk
knnn.nnnk.nnnnNk
kNNNNNNNNNNNNNNk
.kkkkkkkkkkkkkk.`,
	"rock": `
..kkkkkkkkkkkk..
.kllllllllllggk.
klwwlllllllgggGk
klwllllllllgggGk
kllllgglllggggGk
klllgllllgggggGk
kllllllllggggGGk
klllllllgggggGGk
kllllggggggGgGGk
klllgggggggggGGk
kllgggGGggggGGGk
klggggggggGGgGGk
kggggggggGGGGGGk
kgGGgggGGGGGGGGk
.kGGGGGGGGGGGGk.
..kkkkkkkkkkkk..`,
	"bush": `
...tt...ttt..t..
.tteet.teeettet.
teeeeeteetteeeet
teteeEeeeeeEeeet
.eeeEEeeteeEEee.
teeeeeeeeeeeeeet
teeteeEEeeteeeet
eeeeeEEEeeeeEeee
.eEeeeeeeteEEee.
teeeteeeeeeeeeet
teeeeeEeeeteeeet
eeteeEEEeeeeeEee
eeeeeeeeeEeeEEe.
.EeeeteeEEEeeeE.
..EEeeEE.EEeeE..
....EE.....EE...`,
	// ของช่วย 14x14 ไอคอนล้วน กรอบวาดด้วยโค้ด
	"i_star": `
.....kk.....
....kyyk....
....kyyk....
kkkkyyyykkkk
kyyyywwyyyyk
.kyyywwyyYk.
..kyyyyyYk..
..kyyyyyYk..
.kyyyYYyyYk.
.kyyYkkYyYk.
.kYYk..kYYk.
.kkk....kkk.`,
	"i_heart": `
.kkk...kkk..
krrrk.krrrk.
krwwrkrrrrRk
krwrrrrrrrRk
krrrrrrrrrRk
krrrrrrrrRRk
.krrrrrrRRk.
..krrrrRRk..
...krrRRk...
....kRRk....
.....kk.....`,
	"i_shield": `
.kkkkkkkkkk.
kccccccccbBk
kcwwcccccbBk
kcwcccccbbBk
kccccccccbBk
kccccccccbBk
kccccccccbBk
.kccccccbBk.
.kccccccbBk.
..kccccbBk..
...kccbBk...
....kkkk....`,
	"i_freeze": `
.....cc.....
.c..cccc..c.
.cc..cc..cc.
..cc.cc.cc..
.c.cccccc.c.
cccccwwccccc
cccccwwccccc
.c.cccccc.c.
..cc.cc.cc..
.cc..cc..cc.
.c..cccc..c.
.....cc.....`,
	"i_mine": `
.....t......
..t..k..t...
...kkekk....
..keetetk...
t.ketyetek.t
.keteeyeek..
.keeeteeek..
.kEteeyeEk..
t.kEeteEk..t
..kEEEEk....
...kkkk..t..
.t...t......`,
	"i_range": `
.....y......
....yo......
...yoo..y...
...yoroyo...
..yoorroyo..
.yoorrrroo..
.yorrwrroo..
.yorwwwroo..
.yorwwwro...
..yorwro....
...yooo.....`,
	"i_bomb": `
........yw..
.......n.y..
......n.....
..kkkkkk....
.krrrrrRk...
.krwrrrRk...
.kyyyyyYk...
.krrrrrRk...
.krrrrrRk...
.kyyyyyYk...
.krrrrrRk...
..kkkkkk....`,
	"i_speed": `
......kkk...
.....kyyk...
....kyyk....
...kyyk.....
..kyyykkk...
.kyyyyyyk...
.kkkkyyk....
...kyyk.....
..kyyk......
.kyyk.......
.kkk........`,
	"i_string": `
..kkkkkkkk..
.kNnnnnnnNk.
..kkkkkkkk..
..kmwmwmwk..
..kwmwmwmk..
..kmwmwmwk..
..kwmwmwmk..
..kmwmwmwk..
..kkkkkkkk..
.kNnnnnnnNk.
..kkkkkkkk..`,
	// เกมกระโดด
	"snail": `
................
.....kkkkk......
....koooook...k.
...koYYYYYok.k.k
...koYoooYok.k.k
..koYoYYoYokksk.
..koYoYooYoksssk
..koYoYYYYokskwk
..koYooooookssk.
.kkkoYYYYYkssssk
kssskkkkkkssssk.
.kkkkkkkkkkkkk..`,
	"snail2": `
................
................
.....kkkkk....k.
....koooook..k.k
...koYYYYYok.k.k
..koYYoooYokksk.
..koYoYYoYoksssk
..koYoYooYokskwk
..koYoYYYYokssk.
.kkkoooooossssk.
kssskkkkkkssssk.
.kkkkkkkkkkkkk..`,
	"hopper": `
...........k..k.
..........k..k..
..kk.....kkkk...
.kEek...kttttk..
.keEkkkketttwkk.
kkeeEtttettttkk.
keekeettteettk..
keEkEeeeeeeek...
kek.kkEEEEkk....
kek..kek.kek....
kkkk.kkkkkkkk...`,
	"hopper2": `
...........k..k.
..........k..k..
.........kkkk...
........kttttk..
....kkkketttwkk.
..kketttettttkk.
.keeEettteettk..
keeEkEeeeeeek...
keEk.kkEEEkk....
kEk....kek......
kEk...kek.......
kk....kk........`,
	"fly": `
..ccc......ccc..
.cwwcc....cwwcc.
.ccwwcc..ccwwc..
..ccwwckkcwwc...
....cckPPkcc....
...kkkPppPkkk...
..kPPkPppkwkwk..
.kPmPkPppkkkkk..
.kmPmPkPPkppk...
..kkkkkkkkkkk...
....k..k....kk..
...k..k.......k.`,
	"fly2": `
................
................
......k..k......
...cckkkkkkcc...
.cccckPPPkcccc..
cwwkkkPppPkkkwwc
.ckPPkPppkwkwkc.
.kPmPkPppkkkkk..
.kmPmPkPPkppk...
..kkkkkkkkkkk...
....k..k....kk..
...k..k.......k.`,
	"crate": `
kkkkkkkkkkkkkkkk
knnnnnnnnnnnnnNk
knNkkkkkkkkkNnNk
knknnnnnnnnNnkNk
knkNnnnnnnNsnkNk
knknNnnnnNsnnkNk
knknnNnnNsnnnkNk
knknnnNNsnnnnkNk
knknnnNsNnnnnkNk
knknnNsnnNnnnkNk
knknNsnnnnNnnkNk
knkNsnnnnnnNnkNk
knNsnnnnnnnnNkNk
knNkkkkkkkkkkNNk
kNNNNNNNNNNNNNNk
kkkkkkkkkkkkkkkk`,
	"*drum": `
..kkkkkk
kkwwwwww
kwwwwwww
kksskwww
krrkkkkk
kRrryrrr
kRrryrrr
kRryryrr
kRyrrryr
kRryryrr
kRrryrrr
kRRryrrr
kkRRyrrr
..kkkkkk`,
	"*thorn": `
.......w
...w...k
...k..kg
..kg..kg
..kg.kgl
w.kgkkgl
k.kglkgl
kkkglkgl`,
	"*lantern": `
......kk
.......k
....kkkk
..kkNNNN
.kGGGGGG
kGGgGGgG
kGGgGGgG
kGGgGGgG
kGGgGGgG
.kGGGGGG
..kkNNNN
....kkkk
......kR
......kR`,
	"*lantern2": `
......kk
.......k
....kkkk
..kkYYYY
.krroooo
krroyoow
krroyyww
krroyyww
krroyoow
.krroooo
..kkYYYY
....kkkk
......kR
......kR`,
	"*bell": `
............kkkk
............kY.k
............kkkk
..........kkYYyy
.........kYYyyyw
........kYYyyyww
........kYyyyyww
.......kYYyyyyww
.......kYyyyyyww
.......kYyyyyyww
.......kYyyyyyyw
......kYYyyyyyyw
......kYyyyyyyyy
......kkkkkkkkkk
......kYyyyyyyyy
.....kYYyyyyyyyy
.....kYyyyyyyyyy
....kYYyyyyyyyyy
...kkkkkkkkkkkkk
...kNNYYYYYYYYYY
....kkkkkkkkkkkk
.............kNn
.............kkk`,
	"fire": `
..y..
.ywy.
ywwwy
.ywy.
..y..`,
	// ว่าวจุฬา กับ ว่าวปักเป้า
	"kite0": `
.............kk...........
............krrk..........
............krrk..........
...........krrrrk.........
...........krrrrk.........
.kkkkkkkkkkrryyrrkkkkkkkk.
krrrrrrrrrryyyyyyrrrrrrrrk
.krrooooooyyyNNyyyooooorrk
..kkrroooyyyyNNyyyyoorrkk.
....kkrroyyyyNNyyyyrrkk...
......kkroyyyNNyyyrkk.....
.......kroyyyNNyyork......
......krrooyyNNyoorrk.....
......kroookkNNkkoorrk....
.....krrokk..kk..kkorrk...
.....krkk..........kkrk...
.....kk..............kk...`,
	"*kite1": `
...........ck
..........ckp
.........ckpp
........ckppp
.......ckppmm
......ckppmmm
.....ckppmmmm
....ckppmmmww
...ckppmmmwww
....ckppmmmww
.....ckppmmmm
......ckppmmm
.......ckppmm
........ckppp
.........ckpp
..........ckp
...........ck`,
	"moth": `
.kkkk......kkkk.
kNnnnk....knnnNk
knsssnk..knsssnk
knsysnnkknnsysnk
knssnnnNNnnnssnk
.knnnnkNNknnnnk.
..kkkkNwwNkkkk..
.....kNkkNk.....
..kkkkNnnNkkkk..
.knnnnNnnNnnnnk.
knsnnkNnnNknnsnk
knnnk.kNNk.knnnk
.kkk...kk...kkk.`,
	"dragonfly": `
.....cc..cc.....
....cwwccwwc....
.....cwwcwwc....
......cwccwc....
kk.....kkkkkk...
kook.kkrrrrrrkk.
.kroorrrrrrrkwwk
kook.kkrrrrrkwkk
kk.....kkkkkrrk.
......cwccwc.kk.
.....cwwcwwc....
....cwwccwwc....
.....cc..cc.....`,
	"beetle": `
....kk.....kk...
.....kk...kk....
...kkkkkkkkkk...
..kBBbbbbbbBBkk.
.kBbbccbbbbbbBkk
kBbbccbbbbbbkbbk
kBbbcbbbbbbkbwkk
kkkkkkkkkkkkbkkk
kBbbbbbbbbbkbwkk
kBBbbbbbbbbbkbbk
.kBBbbbbbbbbBkk.
..kBBBbbbbBBkk..
...kkkkkkkkkk...
.....kk...kk....
....kk.....kk...`,
	// หัวหน้าด่าน หันซ้าย
	"queen": `
.........ccc.....cccc...........
........cwwcc...cwwwcc..........
.........cwwcc.cwwwcc...........
..........cwwcccwwcc............
...y.y.y...ccwccwcc.............
...kyyyk....ckkkkkkkkk..........
..kPPPPPk.kkkPPpppppPPkkk.......
.kPpkwppPkPPppmmppmmppPPPkk.....
.kpkwwppPPpppmmppmmppmmppPPkk...
kkppkpppPkPppmmppmmppmmppmpPPk..
k.kPpppPk.kPppppppppppppmmppPPk.
k..kkkkk...kkPPPPPPPPPPpppppPPk.
k...kk.......kkkkkkkkkkPPPPPPk..
k..k..k....k..k..k...k.kkkkkk...
...k..k...k..k..k.....k.........
..k..k...k..k...k......k........`,
	"grubhead": `
......kkkkkkkk......
...kkkooooooookk....
..koooyyyyyooooRk...
.kooyyyyyyyyoooRRk..
.kowwkyyyywwkoooRk..
kkowkkyyyywkkoooRRk.
kNkwwwoyyowwwoooRRk.
kNNkoooooooooooRRRk.
.kNkkookkkkoooRRRRk.
..kkNkowkwkooRRRRk..
.kNNkooookoRRRRRRk..
kNNkkRRRRRRRRRRkk...
kkk..kkkkkkkkkk.....`,
	"grubseg": `
.....kkkkkk.....
...kkoooooRkk...
..kooyyyoooRRk..
.kooyyooooooRRk.
.koyyoooooooRRk.
koooooooooooRRRk
kooooooooooRRRRk
kooooooooooRRRRk
.koooooooRRRRRk.
.kRooooRRRRRRRk.
..kRRRRRRRRRRk..
...kkRRRRRRkk...
....kNkkkkNk....
....kk....kk....`,
	"king": `
kk..............................
kYkk............................
.kyYkk.......kkkkkkkkkkk........
..kyyYkk..kkkGGGGGGGGGGGkkk.....
...kyyyYkkGGGgggggggggGGGGGkk...
....kkyyyGggggllgggggggggGGGGk..
......kkGggrkgggkggggglggggGGGk.
.....kkGggrrkgggkgggggglggggGGk.
kkk.kGGggggkkgggkgggggggglggGGGk
kYYkkGgggggggggkkgggggggggggGGGk
.kyyyGgGGGgggggkGggggggggggGGGGk
..kkkkGGkkkgggkkGGGGGGGGGGGGGGk.
.....kkkkGGkkkk.kkkkkkkkkkkkkk..
....kGk..kGk...kGk...kGk..kGk...
...kGk..kGk...kGk...kGk..kGk....
...kk...kk....kk....kk...kk.....`,
}

var sprCache = map[string]*ebiten.Image{}

func parseArt(name string, tint func(byte) byte) *image.RGBA {
	src, ok := art[name]
	mirror := false
	if !ok {
		src, ok = art["*"+name]
		mirror = true
	}
	if !ok {
		panic("ไม่มีสไปรต์ " + name)
	}
	rows := strings.Split(strings.Trim(src, "\n"), "\n")
	w := 0
	for _, r := range rows {
		w = max(w, len(r))
	}
	full := w
	if mirror {
		full = w * 2
	}
	im := image.NewRGBA(image.Rect(0, 0, full, len(rows)))
	for y, r := range rows {
		for x := 0; x < len(r); x++ {
			ch := r[x]
			if tint != nil {
				ch = tint(ch)
			}
			if ch == '.' {
				continue
			}
			col := pal[ch]
			im.Set(x, y, col)
			if mirror {
				im.Set(full-1-x, y, col)
			}
		}
	}
	return im
}

// ชื่อแบบ "tank@0" คือสไปรต์ tank ย้อมสีทีม 0
var teams = map[byte]string{'0': "Rro", '1': "Ppm", '2': "Eet", '3': "Yyw"}

func spr(name string) *ebiten.Image {
	if im := sprCache[name]; im != nil {
		return im
	}
	base, tint := name, (func(byte) byte)(nil)
	if i := strings.IndexByte(name, '@'); i > 0 {
		base = name[:i]
		t := teams[name[i+1]]
		tint = func(b byte) byte {
			switch b {
			case 'X':
				return t[0]
			case 'x':
				return t[1]
			case 'v':
				return t[2]
			}
			return b
		}
	}
	im := ebiten.NewImageFromImage(parseArt(base, tint))
	sprCache[name] = im
	return im
}

func sprWhite(name string) *ebiten.Image {
	key := name + "#w"
	if im := sprCache[key]; im != nil {
		return im
	}
	base := name
	if i := strings.IndexByte(name, '@'); i > 0 {
		base = name[:i]
	}
	src := parseArt(base, func(b byte) byte {
		if b == 'X' || b == 'x' || b == 'v' {
			return 'w'
		}
		return b
	})
	for i := 0; i < len(src.Pix); i += 4 {
		if src.Pix[i+3] != 0 {
			src.Pix[i], src.Pix[i+1], src.Pix[i+2] = 255, 250, 240
		}
	}
	im := ebiten.NewImageFromImage(src)
	sprCache[key] = im
	return im
}

// Hero วาดเงาะ (0) หรือมังคุด (1) พร้อมตาและเท้า y คือระดับพื้นใต้เท้า
type HeroPose struct {
	Face  float64 // -1 ซ้าย 1 ขวา 0 หันหน้าตรง
	Up    bool    // หันหลัง
	Walk  int     // เฟรมก้าว 0 = ยืน
	Air   bool
	Blink bool
	Flash bool
	Alpha float64
	SY    float64
	KO    bool
}

func (c *Canvas) Hero(id int, x, y float64, p HeroPose) {
	name := [2]string{"hero0", "hero1"}[id]
	foot := pal[[2]byte{'R', 'P'}[id]]
	ink := cInk
	if p.Alpha != 0 {
		foot, ink = alpha(foot, p.Alpha), alpha(ink, p.Alpha)
	}
	l, r := 0.0, 0.0
	if p.Walk%4 == 1 {
		l = -1
	}
	if p.Walk%4 == 3 {
		r = -1
	}
	if !p.KO {
		if p.Air {
			c.Rect(x-6, y-3, 4, 2, foot)
			c.Rect(x+2, y-2, 4, 2, foot)
		} else {
			c.Rect(x-5+p.Face, y-2+l, 4, 2, foot)
			c.Rect(x+1+p.Face, y-2+r, 4, 2, foot)
		}
	}
	bob := 0.0
	if p.Walk%2 == 1 {
		bob = -1
	}
	c.Spr(name, x, y-8.5+bob, SprOp{Flash: p.Flash, Alpha: p.Alpha, SY: p.SY})
	if p.Up || p.Flash {
		if p.Up { // หันหลัง ปิดหน้าด้วยสีผิว
			c.Rect(x-5, y-10+bob, 10, 6, alpha(pal[[2]byte{'r', 'p'}[id]], orOne(p.Alpha)))
		}
		return
	}
	ex := x + p.Face*2
	ey := y - 8 + bob
	switch {
	case p.KO:
		for _, d := range []float64{-3, 2} {
			c.Rect(ex+d-1, ey, 1, 1, ink)
			c.Rect(ex+d+1, ey, 1, 1, ink)
			c.Rect(ex+d, ey+1, 1, 1, ink)
			c.Rect(ex+d-1, ey+2, 1, 1, ink)
			c.Rect(ex+d+1, ey+2, 1, 1, ink)
		}
	case p.Blink:
		c.Rect(ex-4, ey+1, 2, 1, ink)
		c.Rect(ex+2, ey+1, 2, 1, ink)
	default:
		c.Rect(ex-4, ey, 2, 3, ink)
		c.Rect(ex+2, ey, 2, 3, ink)
		c.Rect(ex-1, ey+3, 2, 1, alpha(pal['R'], orOne(p.Alpha)))
	}
}

func orOne(a float64) float64 {
	if a == 0 {
		return 1
	}
	return a
}

// ItemIcon ของช่วยในกรอบลอยขึ้นลง
func (c *Canvas) ItemIcon(icon string, x, y float64, t int) {
	d := 0.0
	if t/20%2 == 0 {
		d = -1
	}
	edge := cGold
	if t/8%2 == 0 {
		edge = cWhite
	}
	c.Panel(x-9, y-9+d, 18, 18, rgb(0x3b3350), edge)
	c.Spr(icon, x, y+d, SprOp{})
}

func appIcon() []image.Image {
	base := image.NewRGBA(image.Rect(0, 0, 32, 32))
	fill := func(x0, y0, x1, y1 int, col color.RGBA) {
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				base.Set(x, y, col)
			}
		}
	}
	// ตลับเกมกับเงาะและมังคุด
	fill(2, 1, 30, 31, cInk)
	fill(3, 2, 29, 30, pal['Y'])
	fill(4, 2, 28, 29, pal['y'])
	fill(9, 27, 23, 31, cInk)
	for i := 10; i < 22; i += 3 {
		fill(i, 28, i+2, 31, pal['l'])
	}
	fill(5, 7, 27, 24, cInk)
	fill(6, 8, 26, 23, pal['c'])
	put := func(name string, ox, oy int) {
		im := parseArt(name, nil)
		for y := 0; y < im.Rect.Dy(); y++ {
			for x := 0; x < im.Rect.Dx(); x++ {
				if im.RGBAAt(x, y).A > 0 && ox+x > 5 && ox+x < 26 {
					base.Set(ox+x, oy+y, im.RGBAAt(x, y))
				}
			}
		}
	}
	put("hero0", 2, 9)
	put("hero1", 13, 9)
	for _, x := range []int{8, 11, 19, 22} {
		fill(x, 16, x+1, 18, cInk)
	}
	var out []image.Image
	for _, k := range []int{1, 2, 4, 8} {
		im := image.NewRGBA(image.Rect(0, 0, 32*k, 32*k))
		for y := 0; y < 32*k; y++ {
			for x := 0; x < 32*k; x++ {
				im.Set(x, y, base.At(x/k, y/k))
			}
		}
		out = append(out, im)
	}
	return out
}
