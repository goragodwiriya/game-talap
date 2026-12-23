package main

import (
	"fmt"
	"image/color"
	"math"
	"os"
	"strconv"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Game คือเกมหนึ่งตลับ เพิ่มเกมใหม่ได้โดยทำให้ครบสามเมธอดนี้แล้วใส่ใน carts
type Game interface {
	Step(in [2]Pad)
	Draw(c *Canvas)
	Done() *Result // nil แปลว่ายังเล่นอยู่
}

type Result struct {
	Win    int // 0, 1 ผู้เล่นที่ชนะ, 2 ชนะด้วยกัน, 3 เสมอ, -1 แพ้
	Lines  [][3]string
	BestID string // คีย์สถิติ ว่างถ้าไม่เก็บ
	Score  int
}

type Mode struct {
	Name, Desc [2]string
	One        [4]string // ชื่อและคำอธิบายตอนเล่น 1 คน ไทย อังกฤษ ไทย อังกฤษ
	VS         bool      // แข่งกันสองฝ่าย เล่นคนเดียวไม่ได้ ต้องมีเครื่องเป็นคู่แข่ง
}

type Cart struct {
	ID         string
	Name, Tag  [2]string
	A, B       [2]string
	How        [][2]string
	Modes      []Mode
	Body, Edge color.RGBA
	Label      func(c *Canvas, x, y float64, t int)
	Tune       string
	New        func(mode int, seed uint64) Game
	Warm       func() // เตรียมภาพใหญ่ในเบื้องหลังตอนเปิดหน้าโหมด
}

func tt(p [2]string) string { return T(p[0], p[1]) }

const (
	scMenu = iota
	scWho  // เลือก 1 หรือ 2 คน
	scMode
	scPlay
	scPause
	scResult
	scSettings
)

type App struct {
	c       *Canvas
	in      Input
	sc      int
	t       int
	sel     int
	mode    int
	item    int
	game    Game
	cpu     *cpu
	scroll  float64
	res     *Result
	newBest bool
	resT    int
	seed    uint64
	from    int // หน้าที่เปิดหน้าตั้งค่ามา
	bindP   int
	bindK   int
	binding bool
	fade    int
	paceT   int
	slow    int
}

func NewApp() *App {
	a := &App{c: NewCanvas(), seed: uint64(time.Now().UnixNano())}
	if v, err := strconv.ParseUint(os.Getenv("TALAP_SEED"), 10, 64); err == nil {
		a.seed = v // ใช้ตอนทดสอบ ให้เกมเดินซ้ำเดิมทุกครั้ง
	}
	return a
}

func nextSeed(s uint64) uint64 { return s*6364136223846793005 + 1442695040888963407 }

func (a *App) Layout(w, h int) (int, int) { return w, h }
func (a *App) LayoutF(w, h float64) (float64, float64) {
	s := ebiten.Monitor().DeviceScaleFactor()
	return math.Ceil(w * s), math.Ceil(h * s)
}

func (a *App) Update() error {
	a.t++
	if a.fade > 0 {
		a.fade--
	}
	a.in.Update()
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) || (ebiten.IsKeyPressed(ebiten.KeyAlt) && inpututil.IsKeyJustPressed(ebiten.KeyEnter)) {
		a.toggleFull()
		if a.sc != scPlay {
			return nil
		}
	}
	if snd != nil {
		snd.Update()
	}
	switch a.sc {
	case scMenu:
		return a.upMenu()
	case scWho:
		a.upWho()
	case scMode:
		a.upMode()
	case scPlay:
		a.upPlay()
	case scPause:
		a.upPause()
	case scResult:
		a.upResult()
	case scSettings:
		a.upSettings()
	}
	return nil
}

func (a *App) goTo(sc int) { a.sc, a.item, a.fade = sc, 0, 10 }

func (a *App) toggleFull() {
	cfg.Full = !ebiten.IsFullscreen()
	ebiten.SetFullscreen(cfg.Full)
	saveConfig()
}

func (a *App) music(k string) {
	if snd != nil {
		snd.Music(k)
	}
}

// focus ตลับที่กำลังชี้ หรือใบล่าสุดถ้าอยู่ที่ปุ่มด้านล่าง
func (a *App) focus() int {
	if a.item < len(carts) {
		return a.item
	}
	return a.sel
}

const (
	gridCols = 4
	gridRows = 2 // แถวที่เห็นพร้อมกัน มีเกมมากกว่านี้จะเลื่อนแถวให้เอง
)

// slide เลื่อนตารางให้แถวที่ชี้อยู่เห็นเต็มแถว หน่วยเป็นแถว
func (a *App) slide() {
	f, n := float64(a.focus()/gridCols), float64((len(carts)+gridCols-1)/gridCols)
	to := clamp(clamp(a.scroll, f-gridRows+1, f), 0, math.Max(0, n-gridRows))
	if abs(a.scroll-to) < 0.002 {
		a.scroll = to
	}
	a.scroll += (to - a.scroll) * 0.22
}

// menuMove ขยับในตาราง n ใบ คืน n เมื่อเลยขอบบนหรือล่างไปที่แถวปุ่ม
func menuMove(i, n, dx, dy int) int {
	switch {
	case dx != 0:
		return (i + n + dx) % n
	case dy < 0 && i < gridCols:
		return n
	case dy < 0:
		return i - gridCols
	case dy > 0 && i/gridCols == (n-1)/gridCols:
		return n
	case dy > 0:
		return min(i+gridCols, n-1)
	}
	return i
}

func (a *App) upMenu() error {
	defer a.slide()
	a.music("menu")
	n := len(carts)
	total := n + 2 // เกมทั้งหมด + ตั้งค่า + ออก
	old := a.item
	if a.item < n {
		dx, dy := 0, 0
		switch {
		case a.in.any(kLeft):
			dx = -1
		case a.in.any(kRight):
			dx = 1
		case a.in.any(kUp):
			dy = -1
		case a.in.any(kDown):
			dy = 1
		}
		a.sel = a.item
		a.item = menuMove(a.item, n, dx, dy)
	} else {
		if a.in.any(kLeft) || a.in.any(kRight) {
			a.item = n + (a.item-n+1)%(total-n)
		}
		col := a.sel % gridCols
		if a.in.any(kUp) { // กลับขึ้นแถวล่างสุด คอลัมน์เดิม
			a.item = min((n-1)/gridCols*gridCols+col, n-1)
		} else if a.in.any(kDown) {
			a.item = min(col, n-1)
		}
	}
	if a.item != old {
		play("move")
	}
	if a.in.Confirm() {
		play("ok")
		switch {
		case a.item < n:
			a.sel = a.item
			if w := carts[a.sel].Warm; w != nil {
				w()
			}
			a.openWho()
		case a.item == n:
			a.from = scMenu
			a.goTo(scSettings)
		default:
			return ebiten.Termination
		}
	}
	return nil
}

func (a *App) list(n int) bool {
	old := a.item
	if a.in.any(kUp) {
		a.item = (a.item + n - 1) % n
	}
	if a.in.any(kDown) {
		a.item = (a.item + 1) % n
	}
	if a.item != old {
		play("move")
	}
	if a.in.Confirm() {
		play("ok")
		return true
	}
	return false
}

// openWho หน้าแรกหลังเลือกเกม ถามก่อนว่าเล่นกี่คน
func (a *App) openWho() {
	a.goTo(scWho)
	if cfg.Players == plDuo {
		a.item = 1
	}
}

func (a *App) upWho() {
	old := a.item
	if a.in.any(kLeft) || a.in.any(kUp) {
		a.item = 0
	}
	if a.in.any(kRight) || a.in.any(kDown) {
		a.item = 1
	}
	if a.item != old {
		play("move")
	}
	ok := a.in.Confirm()
	for i, k := range []ebiten.Key{ebiten.KeyDigit1, ebiten.KeyDigit2} { // กดเลขได้เลย
		if !keyUsed(k) && inpututil.IsKeyJustPressed(k) {
			a.item, ok = i, true
		}
	}
	if ok {
		play("ok")
		if a.item == 1 {
			cfg.Players = plDuo
		} else if cfg.Players == plDuo {
			cfg.Players = plSolo
		}
		saveConfig()
		a.goTo(scMode)
		return
	}
	if a.in.Back() {
		play("back")
		s := a.sel
		a.goTo(scMenu)
		a.item = s
	}
}

func (a *App) upMode() {
	ct := carts[a.sel]
	if d := a.in.any(kRight); (d || a.in.any(kLeft)) && cfg.Players != plDuo {
		if ct.Modes[a.item].VS { // ปรับความเก่งของคู่แข่ง
			if d {
				cfg.Skill = (cfg.Skill + 1) % 3
			} else {
				cfg.Skill = (cfg.Skill + 2) % 3
			}
		} else {
			cfg.Players = plSolo + plCPU - cfg.Players
		}
		play("move")
		saveConfig()
	}
	if a.list(len(ct.Modes)) {
		a.mode = a.item
		a.start()
		return
	}
	if a.in.Back() {
		play("back")
		a.openWho()
	}
}

// players จำนวนคนเล่นที่ใช้จริง โหมดแข่งไม่มีเล่นคนเดียว ให้เครื่องเป็นคู่แข่งแทน
func players(vs bool) int {
	if vs && cfg.Players == plSolo {
		return plCPU
	}
	return cfg.Players
}

func (a *App) start() {
	a.seed = nextSeed(a.seed)
	a.game = carts[a.sel].New(a.mode, a.seed)
	a.c.who = players(carts[a.sel].Modes[a.mode].VS)
	a.cpu = setup(a.game, a.c.who, cfg.Skill, a.seed)
	a.res = nil
	a.goTo(scPlay)
}

// autoplay ให้เครื่องเล่นแทนผู้เล่น 1 ใช้ตอนถ่ายภาพทดสอบเท่านั้น
var autoplay func(g Game, in *[2]Pad, who int)

type tuner interface{ Tune() string }

func (a *App) upPlay() {
	k := carts[a.sel].Tune
	if g, ok := a.game.(tuner); ok {
		k = g.Tune()
	}
	a.music(k)
	if a.in.Start || !ebiten.IsFocused() && a.t%30 == 0 && !headless() {
		play("back")
		a.goTo(scPause)
		return
	}
	in := a.in.P
	if a.c.who != plDuo { // คนเดียวใช้ปุ่มชุดไหนก็ได้
		in = [2]Pad{both2(in[0], in[1])}
	}
	if a.cpu != nil {
		in[1] = a.game.(Botter).Bot(a.cpu)
	}
	if autoplay != nil {
		autoplay(a.game, &in, a.c.who)
	}
	a.game.Step(in)
	if r := a.game.Done(); r != nil {
		a.res, a.resT = r, 0
		if r.BestID != "" { // สถิติแยกตามจำนวนคนเล่น
			r.BestID += []string{"", "-solo", "-cpu"}[a.c.who]
		}
		a.newBest = r.BestID != "" && r.Score > 0 && record(r.BestID, r.Score)
		if r.Win >= 0 {
			play("clear")
		} else {
			play("over")
		}
		a.goTo(scResult)
	}
}

// ตอนทดสอบอัตโนมัติไม่มีหน้าต่างให้โฟกัส
func headless() bool { return os.Getenv("TALAP_NOPAUSE") != "" }

func (a *App) upPause() {
	if a.in.Start {
		play("ok")
		a.goTo(scPlay)
		return
	}
	if a.list(4) {
		switch a.item {
		case 0:
			a.goTo(scPlay)
		case 1:
			a.start()
		case 2:
			a.from = scPause
			a.goTo(scSettings)
		case 3:
			a.goTo(scMenu)
			a.item = a.sel
		}
	}
}

func (a *App) upResult() {
	a.resT++
	a.music("")
	if a.resT < 40 { // กันกดปุ่มค้างจากเกมแล้วข้ามหน้านี้
		return
	}
	if a.list(3) {
		switch a.item {
		case 0:
			a.start()
		case 1:
			a.goTo(scMode)
		case 2:
			a.goTo(scMenu)
			a.item = a.sel
		}
	}
}

// ---------- หน้าตั้งค่า ----------

const (
	seLang = iota
	seMusic
	seSound
	seFull
	seSwap
	seSkill
	seKeys1
	seKeys2
	seReset
	seBack
	seCount
)

func (a *App) upSettings() {
	if a.binding {
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			a.binding = false
			a.in.Start = false
			return
		}
		ks := inpututil.AppendJustPressedKeys(nil)
		if len(ks) == 0 {
			return
		}
		k := ks[0]
		if k == ebiten.KeyF11 || k == ebiten.KeyEnter {
			play("hurt")
			return
		}
		// ปุ่มซ้ำกับช่องอื่น ให้สลับกัน จะได้ไม่มีช่องไหนว่างหรือชนกัน
		old := cfg.Keys[a.bindP][a.bindK]
		for p := range cfg.Keys {
			for i := range cfg.Keys[p] {
				if cfg.Keys[p][i] == k {
					cfg.Keys[p][i] = old
				}
			}
		}
		cfg.Keys[a.bindP][a.bindK] = k
		// ถือว่าปุ่มที่กดค้างอยู่ถูกกดไปแล้ว จะได้ไม่สั่งเมนูต่อทันที
		for p := range a.in.prev {
			for i := range a.in.prev[p] {
				a.in.prev[p][i] = true
			}
		}
		play("glow")
		a.bindK++
		if a.bindK == kCount {
			a.binding = false
			saveConfig()
		}
		return
	}
	d := 0
	if a.in.any(kLeft) {
		d = -1
	}
	if a.in.any(kRight) {
		d = 1
	}
	ok := a.list(seCount)
	if a.in.Back() && !ok {
		play("back")
		a.leaveSettings()
		return
	}
	if d != 0 {
		play("move")
	}
	step := func(v int) int { return int(clamp(float64(v+d), 0, 10)) }
	switch a.item {
	case seLang:
		if ok || d != 0 {
			if cfg.Lang == "en" {
				cfg.Lang = "th"
			} else {
				cfg.Lang = "en"
			}
			ebiten.SetWindowTitle(T(appTH, appEN))
		}
	case seMusic:
		cfg.Music = step(cfg.Music)
	case seSound:
		cfg.Sound = step(cfg.Sound)
	case seFull:
		if ok || d != 0 {
			a.toggleFull()
		}
	case seSwap:
		if ok || d != 0 {
			cfg.SwapPads = !cfg.SwapPads
		}
	case seSkill:
		if d < 0 {
			cfg.Skill = (cfg.Skill + 2) % 3
		} else if ok || d > 0 {
			cfg.Skill = (cfg.Skill + 1) % 3
		}
	case seKeys1, seKeys2:
		if ok {
			a.binding, a.bindP, a.bindK = true, a.item-seKeys1, 0
		}
	case seReset:
		if ok {
			cfg.Keys = defaultKeys
		}
	case seBack:
		if ok {
			a.leaveSettings()
		}
	}
	if ok || d != 0 {
		saveConfig()
	}
}

func (a *App) leaveSettings() {
	saveConfig()
	n := 2
	if a.from == scMenu {
		n = len(carts)
	}
	a.goTo(a.from)
	a.item = n
}

// ---------- วาด ----------

// pace ดูว่าเครื่องวาดทันไหม ถ้าช้าต่อเนื่องราวสามวินาทีให้ลดแสงลงเอง
func (a *App) pace() {
	if a.c.lite || a.t < 180 || a.t < a.paceT+30 || warming.Load() > 0 || !ebiten.IsFocused() || os.Getenv("TALAP_SEED") != "" {
		return
	}
	a.paceT = a.t
	if ebiten.ActualFPS() > 48 {
		a.slow = 0
		return
	}
	if a.slow++; a.slow >= 6 {
		a.c.lite = true
	}
}

func (a *App) Draw(scr *ebiten.Image) {
	c := a.c
	a.pace()
	scr.Fill(rgb(0x0e0b16))
	c.Begin(scr)
	c.quiet = a.sc == scResult
	switch a.sc {
	case scMenu:
		a.drawMenu(c)
	case scWho:
		a.drawWho(c)
	case scMode:
		a.drawMode(c)
	case scPlay:
		a.game.Draw(c)
	case scPause:
		a.game.Draw(c)
		a.drawPause(c)
	case scResult:
		a.game.Draw(c)
		a.drawResult(c)
	case scSettings:
		a.drawSettings(c)
	}
	if a.fade > 0 && a.sc != scPause && a.sc != scResult {
		c.Flush()
		c.Cam(0, 0)
		c.ShX, c.ShY = 0, 0
		c.Rect(0, 0, W, H, alpha(rgb(0x0e0b16), float64(a.fade)/10))
	}
	c.Flush()
}

// backdrop สวนยามเช้าเลื่อนช้าๆ อยู่หลังเมนู dark คือความมืดที่ทับ
func (a *App) backdrop(c *Canvas, dark float64) {
	th := useTheme(0)
	t := float64(a.t)
	c.Back(func() {
		c.Sky(th, t*0.3, t)
		c.Layer(0, "far", t*0.03, 226, 1.1)
		c.Layer(0, "mid", t*0.08, 236, 1.1)
		c.Layer(0, "near", t*0.16, 246, 1.2)
		c.Rays(th, t)
	})
	for i := 0; i < 18; i++ {
		x := math.Mod(hash2(i, 1)*600+t*(0.15+hash2(i, 2)*0.3), W+40) - 20
		y := math.Mod(hash2(i, 3)*330+t*(0.12+hash2(i, 4)*0.15), H+40) - 20
		if i%3 == 0 {
			c.Glow(x, y, 6, rgb(th.light), 0.5)
			continue
		}
		c.Spr("leaf0", x, y, SprOp{Ang: t/40 + hash2(i, 5)*6, SY: math.Cos(t/25 + float64(i))})
	}
	c.Box(0, 0, W, H, 0, alpha(rgb(0x1c1440), dark*0.7), alpha(rgb(0x120c28), dark), 0, cInk, 0)
	c.Spr("vig", 0, 0, SprOp{Tint: rgb(0x140c30)})
}

func (a *App) cart(c *Canvas, i int, x, y float64, on bool) {
	ct := carts[i]
	const w, h = 100, 114
	c.Box(x+2, y+5, w-4, h, 10, alpha(cInk, 0.7), alpha(cInk, 0.7), 0, cInk, 10)
	if on {
		c.Glow(x+w/2, y+h/2, 100, cGold, 0.45+0.1*math.Sin(float64(a.t)/12))
		c.Box(x-3, y-3, w+6, h+6, 12, cGold, rgb(0xe08a30), 0, cInk, 0)
	}
	c.Box(x, y, w, h, 9, tone(ct.Body, 1.25), tone(ct.Body, 0.66), 1.4, tone(ct.Edge, 1.1), 0)
	c.Box(x+4, y+2.6, w-8, 7, 3.5, alpha(cWhite, 0.45), alpha(cWhite, 0.05), 0, cInk, 0)
	for k := 0.0; k < 5; k++ { // ร่องจับ
		c.Box(x+32+k*7.6, y+5, 5, 3, 1.5, alpha(cInk, 0.5), alpha(cInk, 0.2), 0, cInk, 0)
	}
	c.Box(x+22, y+h-10, w-44, 9, 3, rgb(0x2a1e44), rgb(0x120c22), 0, cInk, 0) // ขั้วตลับ
	for k := 0.0; k < 9; k++ {
		c.Box(x+25.5+k*5.6, y+h-8, 3.6, 7, 1, rgb(0xfff0a0), rgb(0xc8862c), 0, cInk, 0)
	}
	c.Box(x+6, y+11, w-12, h-24, 5, rgb(0x241a3c), rgb(0x382a58), 0, cInk, 0)
	c.Clip(x+8, y+13, w-16, 56, func() { ct.Label(c, x+8, y+13, a.t) })
	c.Box(x+7, y+12, w-14, 58, 4, color.RGBA{}, color.RGBA{}, 1.6, rgb(0x241a3c), 0)
	c.Box(x+8, y+70, w-16, h-85, 4, rgb(0xfffdf4), rgb(0xf0dcc0), 0, cInk, 0)
	nm := tt(ct.Name)
	size := 11.0
	for c.TextW(nm, size) > w-20 {
		size -= 0.5
	}
	c.Plain(nm, x+w/2, y+88, size, rgb(0x34204c), alCenter)
}

// card ตลับใบเล็กในตารางเลือกเกม
func (a *App) card(c *Canvas, i int, x, y float64, on bool) {
	ct := carts[i]
	const w, h = 104, 74
	c.Box(x+2, y+4, w-4, h, 9, alpha(cInk, 0.6), alpha(cInk, 0.6), 0, cInk, 8)
	if on {
		c.Glow(x+w/2, y+h/2, 86, cGold, 0.5+0.1*math.Sin(float64(a.t)/12))
		c.Box(x-3, y-3, w+6, h+6, 11, cWhite, cGold, 0, cInk, 0)
	}
	c.Box(x, y, w, h, 8, tone(ct.Body, 1.25), tone(ct.Body, 0.66), 1.3, tone(ct.Edge, 1.1), 0)
	c.Clip(x+10, y+5, 84, 50, func() { ct.Label(c, x+10, y, a.t) })
	c.Box(x+9, y+4, 86, 52, 4, color.RGBA{}, color.RGBA{}, 1.6, rgb(0x241a3c), 0)
	c.Box(x+5, y+57, w-10, 14, 4, rgb(0xfffdf4), rgb(0xf0dcc0), 0, cInk, 0)
	nm, size := tt(ct.Name), 10.5
	for c.TextW(nm, size) > w-15 {
		size -= 0.25
	}
	c.Plain(nm, x+w/2, y+67.6, size, rgb(0x34204c), alCenter)
}

func (a *App) drawMenu(c *Canvas) {
	a.backdrop(c, 0.42)
	t := float64(a.t)
	c.Glow(240, 24, 130, cGold, 0.28)
	c.Text(T(appTH, appEN), 240, 27, 25, cGold, alCenter)
	c.Hero(0, 150, 35, HeroPose{Face: 1, Walk: t/7 + 0.01, Scale: 0.85, Blink: a.t/6%30 == 3})
	c.Hero(1, 330, 35, HeroPose{Face: -1, Walk: t/7 + 1.5, Scale: 0.85, Blink: a.t/6%30 == 17})
	c.Text(T("ทุกเกมเล่นได้ทั้ง 1 คน และ 2 คน", "Every game plays with 1 or 2 players"), 240, 41, 8.8, cWhite, alCenter)
	n := len(carts)
	const stepX, stepY, y0 = 112.0, 80.0, 48.0
	x0 := (W - (gridCols*stepX - 8)) / 2
	for pass := 0; pass < 2; pass++ { // ใบที่ชี้อยู่วาดทีหลัง จะได้ไม่โดนทับ
		for i := range carts {
			on := a.item == i
			x, y := x0+float64(i%gridCols)*stepX, y0+(float64(i/gridCols)-a.scroll)*stepY
			if on != (pass == 1) || y < y0-stepY*0.6 || y > y0+stepY*(gridRows-0.4) {
				continue
			}
			if on {
				y -= 1 + math.Sin(t/14)
			}
			a.card(c, i, x, y, on)
		}
	}
	if rows := (n + gridCols - 1) / gridCols; rows > gridRows { // บอกว่ายังมีแถวอื่น
		for i := 0; i < rows; i++ {
			cl := alpha(cWhite, 0.35)
			if i == a.focus()/gridCols {
				cl = cGold
			}
			c.Disc(470, 125+(float64(i)-float64(rows-1)/2)*9, 2.2, cl)
		}
	}
	if a.item < n {
		c.Text(tt(carts[a.item].Tag), 240, 213.5, 10, cWhite, alCenter)
	}
	for k, s := range []string{T("ตั้งค่า", "Settings"), T("ออก", "Quit")} {
		x := 196 + float64(k)*88
		on := a.item == n+k
		col, edge := rgb(0x4a3c74), rgb(0x8a78c0)
		if on {
			col, edge = rgb(0xf0a838), cWhite
		}
		c.Panel(x-38, 219, 76, 16, col, edge)
		c.Text(s, x, 230.8, 10, cWhite, alCenter)
	}
	a.legend(c)
}

func skillName() string {
	return []string{T("ง่าย", "Easy"), T("ปกติ", "Normal"), T("เก่ง", "Hard")}[cfg.Skill]
}

func keysLine(p int) (string, string, string) {
	k := cfg.Keys[p]
	mv := keyName(k[kUp]) + " " + keyName(k[kLeft]) + " " + keyName(k[kDown]) + " " + keyName(k[kRight])
	return mv, keyName(k[kA]), keyName(k[kB])
}

func (a *App) legendWho() int {
	switch a.sc {
	case scWho:
		if a.item == 0 {
			return plSolo
		}
	case scMode:
		return players(carts[a.sel].Modes[a.item].VS)
	case scPause:
		return a.c.who
	}
	return plDuo
}

func (a *App) legend(c *Canvas) {
	for p := 0; p < 2; p++ {
		x := 16 + float64(p)*236
		hp, name := p, fmt.Sprintf(T("ผู้เล่น %d", "Player %d"), p+1)
		if p == 1 && a.legendWho() != plDuo {
			hp, name = 0, T("หรือใช้ปุ่มชุดนี้ก็ได้", "Or use these keys")
		}
		c.Box(x-8, 239, 228, 28, 8, alpha(rgb(0x3c2f68), 0.8), alpha(rgb(0x1c1438), 0.8), 1, alpha(cP[hp], 0.7), 0)
		c.Hero(hp, x+6, 260, HeroPose{Scale: 0.68, Head: true})
		mv, ka, kb := keysLine(p)
		c.Text(name, x+20, 250, 9, cP[hp], alLeft)
		c.Text(fmt.Sprintf(T("เดิน %s   ปุ่ม A = %s   ปุ่ม B = %s", "Move %s   A = %s   B = %s"), mv, ka, kb), x+20, 261.5, 9, cWhite, alLeft)
	}
}

func (a *App) drawWho(c *Canvas) {
	a.backdrop(c, 0.72)
	c.Text(tt(carts[a.sel].Name), 240, 32, 18, cGold, alCenter)
	c.Text(T("เล่นกี่คน", "How many players?"), 240, 60, 22, cWhite, alCenter)
	for i := 0; i < 2; i++ {
		x, y, w, h := 60+float64(i)*188, 74.0, 172.0, 122.0
		on := a.item == i
		fill, edge := rgb(0x44366e), rgb(0x7a68b0)
		if on {
			fill, edge = rgb(0xa04cb8), cGold
			y -= 2 + math.Sin(float64(a.t)/14)
			c.Glow(x+w/2, y+h/2, 120, cGold, 0.35)
		}
		c.Panel(x, y, w, h, fill, edge)
		walk := 0.0
		if on {
			walk = float64(a.t)/6 + 0.01
		}
		if i == 0 {
			c.Hero(0, x+w/2, y+62, HeroPose{Face: 1, Walk: walk, Scale: 1.7})
		} else {
			c.Hero(0, x+w/2-30, y+62, HeroPose{Face: 1, Walk: walk, Scale: 1.7})
			c.Hero(1, x+w/2+30, y+62, HeroPose{Face: -1, Walk: walk, Scale: 1.7})
		}
		c.Text([]string{T("1 คน", "1 player"), T("2 คน", "2 players")}[i], x+w/2, y+90, 22, cWhite, alCenter)
		c.Text([]string{T("เล่นคนเดียว หรือให้เครื่องร่วมเล่น", "Solo, or with the computer"), T("นั่งเล่นด้วยกันบนเครื่องนี้", "Together on this computer")}[i], x+w/2, y+108, 9.5, pal['l'], alCenter)
	}
	c.Text(T("ซ้ายขวาเลือก แล้วกด A หรือ Enter   กด B ย้อนกลับ", "Left/right to choose, then A or Enter.   B goes back"), 240, 218, 10, cWhite, alCenter)
	a.legend(c)
}

func (a *App) drawMode(c *Canvas) {
	a.backdrop(c, 0.72)
	ct := carts[a.sel]
	a.cart(c, a.sel, 24, 48, false)
	c.Text(tt(ct.Name), 146, 36, 22, cGold, alLeft)
	c.Text(tt(ct.Tag), 146, 57, 10, cWhite, alLeft)
	pill := func(x, w float64, n string, on bool) {
		fill, edge, col := rgb(0x2c2450), rgb(0x5c4c90), pal['l']
		if on {
			fill, edge, col = rgb(0xe89030), cWhite, cWhite
		}
		c.Panel(x, 64, w, 17, fill, edge)
		c.Text(n, x+w/2, 76, 10, col, alCenter)
	}
	one := cfg.Players != plDuo
	switch {
	case !one:
		pill(146, 310, T("เล่น 2 คน   (กด B เพื่อเปลี่ยนจำนวนคน)", "2 players   (press B to change)"), true)
	case ct.Modes[a.item].VS:
		pill(146, 310, T("เล่น 1 คน   คู่แข่งคือเครื่อง ระดับ", "1 player   versus the computer, ")+skillName(), true)
	default:
		pill(146, 153, T("เล่นคนเดียว", "On your own"), cfg.Players == plSolo)
		pill(303, 153, T("เล่นกับเครื่อง", "With the computer"), cfg.Players == plCPU)
	}
	if one {
		c.Text("<", 139, 76.5, 12, cGold, alCenter)
		c.Text(">", 463, 76.5, 12, cGold, alCenter)
	}
	y := 87.0
	for i, m := range ct.Modes {
		on := a.item == i
		fill, edge := rgb(0x44366e), rgb(0x7a68b0)
		if on {
			fill, edge = rgb(0xa04cb8), cGold
		}
		nm, ds := tt(m.Name), tt(m.Desc)
		if one && m.One[0] != "" {
			nm, ds = T(m.One[0], m.One[1]), T(m.One[2], m.One[3])
		}
		c.Panel(146, y, 310, 30, fill, edge)
		c.Text(nm, 158, y+13.5, 12, cWhite, alLeft)
		c.Text(ds, 158, y+25, 8.6, pal['l'], alLeft)
		if on && a.t/16%2 == 0 {
			c.Text(">", 444, y+20, 14, cGold, alCenter)
		}
		y += 33
	}
	c.Text("A  "+tt(ct.A), 24, 199, 10, pal['c'], alLeft)
	c.Text("B  "+tt(ct.B), 24+math.Max(130, c.TextW("A  "+tt(ct.A), 10)+20), 199, 10, pal['m'], alLeft)
	for i, h := range ct.How {
		c.Text(tt(h), 24, 213+float64(i)*12.5, 9, pal['l'], alLeft)
	}
	a.legend(c)
}

func (a *App) dim(c *Canvas, v float64) {
	c.Flush()
	c.Cam(0, 0)
	c.ShX, c.ShY = 0, 0
	c.Rect(0, 0, W, H, alpha(rgb(0x0e0b16), v))
}

func (a *App) buttons(c *Canvas, y float64, items ...string) {
	for i, s := range items {
		on := a.item == i
		fill, edge := rgb(0x44366e), rgb(0x7a68b0)
		if on {
			fill, edge = rgb(0xa04cb8), cGold
		}
		c.Panel(165, y+float64(i)*22, 150, 19, fill, edge)
		c.Text(s, 240, y+13+float64(i)*22, 11, cWhite, alCenter)
	}
}

func (a *App) drawPause(c *Canvas) {
	a.dim(c, 0.7)
	c.Text(T("พักเกม", "Paused"), 240, 80, 24, cGold, alCenter)
	a.buttons(c, 98, T("เล่นต่อ", "Resume"), T("เริ่มใหม่", "Restart"), T("ตั้งค่า", "Settings"), T("กลับหน้าเลือกเกม", "Back to games"))
	a.legend(c)
}

func (a *App) drawResult(c *Canvas) {
	a.dim(c, math.Min(0.78, float64(a.resT)/40))
	r := a.res
	title, col := "", cGold
	switch r.Win {
	case 0, 1:
		title, col = T("ผู้เล่น "+fmt.Sprint(r.Win+1)+" ชนะ!", "Player "+fmt.Sprint(r.Win+1)+" wins!"), cP[r.Win]
		if c.who != plDuo {
			title = T("คุณชนะ!", "You win!")
			if r.Win == 1 {
				title = T("เครื่องชนะ", "The computer wins")
			}
		}
	case 2:
		title = T("สำเร็จ! เก่งมากทั้งคู่", "You did it together!")
		if c.who == plSolo {
			title = T("สำเร็จ! เก่งมาก", "You did it!")
		}
	case 3:
		title = T("เสมอกัน", "It's a draw")
	default:
		title, col = T("จบเกม", "Game over"), pal['o']
	}
	c.Text(title, 240, 62, 26, col, alCenter)
	for p := 0; p < 2; p++ {
		if p == 1 && c.who == plSolo {
			continue
		}
		happy := r.Win == p || r.Win == 2
		y := 106.0
		if happy {
			y -= math.Abs(math.Sin(float64(a.t)/10+float64(p))) * 8
		}
		c.Glow(96+float64(p)*288, y-14, 60, cP[p], 0.35)
		c.Hero(p, 96+float64(p)*288, y, HeroPose{Air: happy, Face: 1 - 2*float64(p), KO: r.Win == -1 || r.Win == 1-p, Scale: 1.7})
	}
	y := 92.0
	for _, l := range r.Lines {
		c.Text(l[0], 240, y, 10, pal['l'], alCenter)
		c.Text(l[1], 162, y, 12, cP[0], alCenter)
		if c.who != plSolo {
			c.Text(l[2], 318, y, 12, cP[1], alCenter)
		}
		y += 15
	}
	if r.BestID != "" {
		s := fmt.Sprintf(T("คะแนนรวม %d   สถิติ %d", "Total score %d   Best %d"), r.Score, cfg.Best[r.BestID])
		cl := cWhite
		if a.newBest {
			s = fmt.Sprintf(T("สถิติใหม่! %d คะแนน", "New record! %d points"), r.Score)
			if a.t/12%2 == 0 {
				cl = cGold
			}
		}
		c.Text(s, 240, y+4, 12, cl, alCenter)
	}
	if a.resT >= 40 {
		a.buttons(c, 164, T("เล่นอีกครั้ง", "Play again"), T("เปลี่ยนโหมด", "Change mode"), T("กลับหน้าเลือกเกม", "Back to games"))
	}
}

func (a *App) drawSettings(c *Canvas) {
	a.backdrop(c, 0.78)
	c.Text(T("ตั้งค่า", "Settings"), 240, 26, 20, cGold, alCenter)
	onoff := func(b bool) string {
		if b {
			return T("เปิด", "On")
		}
		return T("ปิด", "Off")
	}
	first := func() string {
		if cfg.SwapPads {
			return T("ผู้เล่น 2", "Player 2")
		}
		return T("ผู้เล่น 1", "Player 1")
	}
	row := func(p int) string {
		mv, ka, kb := keysLine(p)
		return mv + "    A = " + ka + "    B = " + kb
	}
	lang := "ไทย"
	if cfg.Lang == "en" {
		lang = "English"
	}
	rows := [seCount][2]string{
		{T("ภาษา", "Language"), lang},
		{T("เสียงเพลง", "Music"), ""},
		{T("เสียงเอฟเฟกต์", "Sound effects"), ""},
		{T("เต็มจอ (F11)", "Fullscreen (F11)"), onoff(ebiten.IsFullscreen())},
		{T("จอยตัวแรกเป็นของ", "First gamepad belongs to"), first()},
		{T("ความเก่งของเครื่อง", "Computer skill"), skillName()},
		{T("ปุ่มผู้เล่น 1", "Player 1 keys"), row(0)},
		{T("ปุ่มผู้เล่น 2", "Player 2 keys"), row(1)},
		{T("คืนค่าปุ่มเดิม", "Reset keys"), ""},
		{T("กลับ", "Back"), ""},
	}
	for i, r := range rows {
		y := 36 + float64(i)*20.4
		fill, edge := rgb(0x44366e), rgb(0x7a68b0)
		if a.item == i {
			fill, edge = rgb(0xa04cb8), cGold
		}
		c.Panel(60, y, 360, 18.4, fill, edge)
		c.Text(r[0], 72, y+13, 11, cWhite, alLeft)
		c.Text(r[1], 408, y+13, 10, pal['c'], alRight)
		if i == seMusic || i == seSound {
			v := cfg.Music
			if i == seSound {
				v = cfg.Sound
			}
			meter(c, 306, y+5, 102, 9, float64(v)/10, rgb(0xffe080), rgb(0xf0a030))
		}
	}
	if a.binding {
		a.dim(c, 0.8)
		names := [kCount]string{T("ขึ้น", "Up"), T("ลง", "Down"), T("ซ้าย", "Left"), T("ขวา", "Right"), T("ปุ่ม A", "Button A"), T("ปุ่ม B", "Button B")}
		c.Hero(a.bindP, 240, 94, HeroPose{Scale: 1.5})
		c.Text(fmt.Sprintf(T("ผู้เล่น %d กดปุ่มที่จะใช้เป็น", "Player %d, press the key for"), a.bindP+1), 240, 116, 13, cWhite, alCenter)
		c.Text(names[a.bindK], 240, 146, 24, cGold, alCenter)
		c.Text(T("Esc = หยุดตั้งปุ่ม", "Esc = stop"), 240, 172, 10, pal['l'], alCenter)
		return
	}
	pads := fmt.Sprintf(T("เจอจอย %d ตัว   จอยใช้ปุ่มล่างเป็น A ปุ่มขวาเป็น B และ Start เพื่อพัก", "%d gamepad(s) found. Bottom button is A, right button is B, Start pauses"), len(a.in.pads))
	c.Text(pads, 240, 256, 9, cWhite, alCenter)
}

// meter หลอดค่าพลัง v อยู่ระหว่าง 0 ถึง 1
func meter(c *Canvas, x, y, w, h, v float64, top, bot color.RGBA) {
	c.Box(x-1.4, y-1.4, w+2.8, h+2.8, h/2+1.4, rgb(0x120c24), rgb(0x2c2048), 0.8, alpha(cWhite, 0.55), 0)
	v = clamp(v, 0, 1)
	if v > 0.01 {
		vw := math.Max(h, w*v)
		c.Box(x, y, vw, h, h/2, top, bot, 0, cInk, 0)
		c.Box(x+2, y+1, vw-4, h*0.34, h*0.17, alpha(cWhite, 0.7), alpha(cWhite, 0.2), 0, cInk, 0)
	}
}

// banner ข้อความใหญ่กลางจอพร้อมแถบมืด
func banner(c *Canvas, big, small string) {
	if c.quiet {
		return
	}
	c.Flush()
	c.Cam(0, 0)
	c.ShX, c.ShY = 0, 0
	w := math.Min(W-24, math.Max(c.TextW(big, 25), c.TextW(small, 11))+56)
	x, h := (W-w)/2, 58.0
	if small == "" {
		h = 46
	}
	c.Box(x, 107, w, h, 14, alpha(cInk, 0.7), alpha(cInk, 0.7), 0, cInk, 12)
	c.Box(x, 104, w, h, 14, alpha(rgb(0x5a3c8c), 0.93), alpha(rgb(0x241848), 0.95), 1.8, cGold, 0)
	c.Box(x+6, 107, w-12, 14, 8, alpha(cWhite, 0.18), alpha(cWhite, 0.02), 0, cInk, 0)
	c.Text(big, 240, 136, 25, cGold, alCenter)
	if small != "" {
		c.Text(small, 240, 153, 11, cWhite, alCenter)
	}
}
