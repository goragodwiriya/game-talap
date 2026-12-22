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
}

func tt(p [2]string) string { return T(p[0], p[1]) }

const (
	scMenu = iota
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
	res     *Result
	newBest bool
	resT    int
	seed    uint64
	from    int // หน้าที่เปิดหน้าตั้งค่ามา
	bindP   int
	bindK   int
	binding bool
	fade    int
}

func NewApp() *App {
	a := &App{c: NewCanvas(), seed: uint64(time.Now().UnixNano())}
	if v, err := strconv.ParseUint(os.Getenv("TALAPKHU_SEED"), 10, 64); err == nil {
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

func (a *App) upMenu() error {
	a.music("menu")
	n := len(carts)
	total := n + 2 // เกมทั้งหมด + ตั้งค่า + ออก
	old := a.item
	if a.item < n {
		if a.in.any(kLeft) {
			a.item = (a.item + n - 1) % n
		}
		if a.in.any(kRight) {
			a.item = (a.item + 1) % n
		}
		if a.in.any(kDown) {
			a.sel = a.item
			a.item = n
		}
	} else {
		if a.in.any(kLeft) || a.in.any(kRight) {
			a.item = n + (a.item-n+1)%(total-n)
		}
		if a.in.any(kUp) {
			a.item = a.sel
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
			a.goTo(scMode)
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

func (a *App) upMode() {
	ct := carts[a.sel]
	if a.list(len(ct.Modes)) {
		a.mode = a.item
		a.start()
		return
	}
	if a.in.Back() {
		play("back")
		s := a.sel
		a.goTo(scMenu)
		a.item = s
	}
}

func (a *App) start() {
	a.seed = nextSeed(a.seed)
	a.game = carts[a.sel].New(a.mode, a.seed)
	a.res = nil
	a.goTo(scPlay)
}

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
	a.game.Step(a.in.P)
	if r := a.game.Done(); r != nil {
		a.res, a.resT = r, 0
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
func headless() bool { return os.Getenv("TALAPKHU_NOPAUSE") != "" }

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
			ebiten.SetWindowTitle(T("ตลับคู่", "Talap Khu"))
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

func (a *App) Draw(scr *ebiten.Image) {
	c := a.c
	scr.Fill(rgb(0x0e0b16))
	c.Begin(scr)
	c.quiet = a.sc == scResult
	switch a.sc {
	case scMenu:
		a.drawMenu(c)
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

func (a *App) backdrop(c *Canvas) {
	c.Rect(0, 0, W, H, rgb(0x241d38))
	for i := 0; i < 9; i++ { // แถบเฉียงเลื่อนช้าๆ
		x := math.Mod(float64(i)*64+float64(a.t)*0.25, 576) - 80
		for k := 0; k < 27; k++ {
			c.Rect(x+float64(26-k)*3, float64(k)*10, 30, 10, rgb(0x2b2342))
		}
	}
	c.Rect(0, 236, W, 34, rgb(0x171226))
	c.Rect(0, 236, W, 1, rgb(0x4a3f6b))
}

func (a *App) cart(c *Canvas, i int, x, y float64, on bool) {
	ct := carts[i]
	const w, h = 100, 112
	if on {
		c.Panel(x-3, y-3, w+6, h+6, cGold, cGold)
	}
	c.Rect(x+3, y+4, w, h, alpha(rgb(0x0e0b16), 0.5))
	c.Panel(x, y, w, h, ct.Body, cInk)
	c.Rect(x+3, y+2, w-6, 2, ct.Edge)
	for k := 0.0; k < 4; k++ { // ร่องจับ
		c.Rect(x+34+k*8, y+6, 5, 2, alpha(cInk, 0.45))
	}
	c.Rect(x+24, y+h-9, w-48, 8, cInk) // ขั้วตลับ
	for k := 0.0; k < 10; k++ {
		c.Rect(x+26+k*5, y+h-7, 3, 6, cGold)
	}
	c.Rect(x+7, y+12, w-14, h-26, cInk)
	c.Rect(x+8, y+13, w-16, 56, rgb(0x3b3350))
	ct.Label(c, x+8, y+13, a.t)
	c.Rect(x+8, y+69, w-16, h-84, cWhite)
	nm := tt(ct.Name)
	size := 11.0
	for c.TextW(nm, size) > w-20 {
		size -= 0.5
	}
	c.Plain(nm, x+w/2, y+87, size, cInk, alCenter)
}

func (a *App) drawMenu(c *Canvas) {
	a.backdrop(c)
	c.Text(T("ตลับคู่", "Talap Khu"), 240, 37, 30, cGold, alCenter)
	c.Hero(0, 146, 42, HeroPose{Face: 1, Walk: a.t / 8 % 4})
	c.Hero(1, 334, 42, HeroPose{Face: -1, Walk: a.t/8%4 + 2})
	c.Text(T("เสียบตลับ แล้วชวนอีกคนมานั่งข้างๆ", "Pick a cartridge and grab the seat next to a friend"), 240, 61, 10, cWhite, alCenter)
	n := len(carts)
	gap := 12.0
	x0 := (W - (float64(n)*100 + float64(n-1)*gap)) / 2
	for i := range carts {
		y := 74.0
		on := a.item == i
		if on {
			y -= 4 + math.Round(math.Sin(float64(a.t)/14)*1.5)
		}
		a.cart(c, i, x0+float64(i)*(100+gap), y, on)
	}
	if a.item < n {
		c.Text(tt(carts[a.item].Tag), 240, 210, 11, cWhite, alCenter)
	}
	for k, s := range []string{T("ตั้งค่า", "Settings"), T("ออก", "Quit")} {
		x := 196 + float64(k)*88
		on := a.item == n+k
		col, edge := rgb(0x3b3350), rgb(0x5a4d80)
		tc := cWhite
		if on {
			col, edge, tc = cGold, cWhite, cInk
		}
		c.Panel(x-38, 217, 76, 16, col, edge)
		if on {
			c.Plain(s, x, 229, 10, tc, alCenter)
		} else {
			c.Text(s, x, 229, 10, tc, alCenter)
		}
	}
	a.legend(c)
}

func keysLine(p int) (string, string, string) {
	k := cfg.Keys[p]
	mv := keyName(k[kUp]) + " " + keyName(k[kLeft]) + " " + keyName(k[kDown]) + " " + keyName(k[kRight])
	return mv, keyName(k[kA]), keyName(k[kB])
}

func (a *App) legend(c *Canvas) {
	for p := 0; p < 2; p++ {
		x := 16 + float64(p)*236
		c.Hero(p, x+6, 262, HeroPose{})
		mv, ka, kb := keysLine(p)
		c.Text(fmt.Sprintf(T("ผู้เล่น %d", "Player %d"), p+1), x+20, 251, 9, cP[p], alLeft)
		c.Text(fmt.Sprintf(T("เดิน %s   ปุ่ม A = %s   ปุ่ม B = %s", "Move %s   A = %s   B = %s"), mv, ka, kb), x+20, 263, 9, cWhite, alLeft)
	}
}

func (a *App) drawMode(c *Canvas) {
	a.backdrop(c)
	ct := carts[a.sel]
	a.cart(c, a.sel, 24, 48, false)
	c.Text(tt(ct.Name), 146, 36, 22, cGold, alLeft)
	c.Text(tt(ct.Tag), 146, 57, 10, cWhite, alLeft)
	y := 64.0
	for i, m := range ct.Modes {
		on := a.item == i
		fill, edge := rgb(0x3b3350), rgb(0x5a4d80)
		if on {
			fill, edge = rgb(0x5b3a7d), cGold
		}
		c.Panel(146, y, 310, 34, fill, edge)
		c.Text(tt(m.Name), 158, y+15, 13, cWhite, alLeft)
		c.Text(tt(m.Desc), 158, y+28, 9, pal['l'], alLeft)
		if on && a.t/16%2 == 0 {
			c.Text(">", 442, y+22, 14, cGold, alCenter)
		}
		y += 38
	}
	y = math.Max(y+6, 176)
	yy := 176.0
	c.Text("A  "+tt(ct.A), 24, yy, 10, pal['c'], alLeft)
	c.Text("B  "+tt(ct.B), 24, yy+14, 10, pal['m'], alLeft)
	y += 0
	for i, h := range ct.How {
		c.Text(tt(h), 24, yy+30+float64(i)*13, 9, pal['l'], alLeft)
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
		fill, edge := rgb(0x3b3350), rgb(0x5a4d80)
		if on {
			fill, edge = rgb(0x5b3a7d), cGold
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
	case 2:
		title = T("สำเร็จ! เก่งมากทั้งคู่", "You did it together!")
	case 3:
		title = T("เสมอกัน", "It's a draw")
	default:
		title, col = T("จบเกม", "Game over"), pal['o']
	}
	c.Text(title, 240, 62, 26, col, alCenter)
	for p := 0; p < 2; p++ {
		happy := r.Win == p || r.Win == 2
		y := 98.0
		if happy {
			y -= math.Abs(math.Sin(float64(a.t)/10+float64(p))) * 8
		}
		c.Hero(p, 96+float64(p)*288, y, HeroPose{Air: happy, KO: r.Win == -1 || r.Win == 1-p})
	}
	y := 92.0
	for _, l := range r.Lines {
		c.Text(l[0], 240, y, 10, pal['l'], alCenter)
		c.Text(l[1], 162, y, 12, cP[0], alCenter)
		c.Text(l[2], 318, y, 12, cP[1], alCenter)
		y += 15
	}
	if r.BestID != "" {
		s := fmt.Sprintf(T("คะแนนรวม %d   สถิติ %d", "Team score %d   Best %d"), r.Score, cfg.Best[r.BestID])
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
	a.backdrop(c)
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
		{T("ปุ่มผู้เล่น 1", "Player 1 keys"), row(0)},
		{T("ปุ่มผู้เล่น 2", "Player 2 keys"), row(1)},
		{T("คืนค่าปุ่มเดิม", "Reset keys"), ""},
		{T("กลับ", "Back"), ""},
	}
	for i, r := range rows {
		y := 38 + float64(i)*21
		fill, edge := rgb(0x3b3350), rgb(0x5a4d80)
		if a.item == i {
			fill, edge = rgb(0x5b3a7d), cGold
		}
		c.Panel(60, y, 360, 19, fill, edge)
		c.Text(r[0], 72, y+13, 11, cWhite, alLeft)
		c.Text(r[1], 408, y+13, 10, pal['c'], alRight)
		if i == seMusic || i == seSound {
			v := cfg.Music
			if i == seSound {
				v = cfg.Sound
			}
			for k := 0; k < 10; k++ {
				col := rgb(0x241d38)
				if k < v {
					col = cGold
				}
				c.Rect(308+float64(k)*10, y+5, 8, 9, col)
			}
		}
	}
	if a.binding {
		a.dim(c, 0.8)
		names := [kCount]string{T("ขึ้น", "Up"), T("ลง", "Down"), T("ซ้าย", "Left"), T("ขวา", "Right"), T("ปุ่ม A", "Button A"), T("ปุ่ม B", "Button B")}
		c.Hero(a.bindP, 240, 90, HeroPose{})
		c.Text(fmt.Sprintf(T("ผู้เล่น %d กดปุ่มที่จะใช้เป็น", "Player %d, press the key for"), a.bindP+1), 240, 116, 13, cWhite, alCenter)
		c.Text(names[a.bindK], 240, 146, 24, cGold, alCenter)
		c.Text(T("Esc = หยุดตั้งปุ่ม", "Esc = stop"), 240, 172, 10, pal['l'], alCenter)
		return
	}
	pads := fmt.Sprintf(T("เจอจอย %d ตัว   จอยใช้ปุ่มล่างเป็น A ปุ่มขวาเป็น B และ Start เพื่อพัก", "%d gamepad(s) found. Bottom button is A, right button is B, Start pauses"), len(a.in.pads))
	c.Text(pads, 240, 256, 9, cWhite, alCenter)
}

// hudHero ช่องสถานะผู้เล่นมุมจอ ใช้ร่วมกันหลายเกม
func hudHero(c *Canvas, p int, txt string) {
	x := 14 + float64(p)*452
	cx, cy := c.CX, c.CY
	c.Cam(0, 0)
	c.Hero(p, x, 18, HeroPose{})
	c.CX, c.CY = cx, cy
	if p == 1 {
		c.Text(txt, x-12, 15, 10, cP[p], alRight)
		return
	}
	c.Text(txt, x+12, 15, 10, cP[p], alLeft)
}

// banner ข้อความใหญ่กลางจอพร้อมแถบมืด
func banner(c *Canvas, big, small string) {
	if c.quiet {
		return
	}
	c.Flush()
	c.Cam(0, 0)
	c.Rect(0, 106, W, 58, alpha(rgb(0x0e0b16), 0.72))
	c.Text(big, 240, 138, 24, cGold, alCenter)
	if small != "" {
		c.Text(small, 240, 155, 11, cWhite, alCenter)
	}
}
