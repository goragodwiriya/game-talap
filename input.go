package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// ปุ่มของผู้เล่นแต่ละคน
const (
	kUp = iota
	kDown
	kLeft
	kRight
	kA
	kB
	kCount
)

// Pad คือสถานะปุ่มหนึ่งเฟรม เกมรับแค่ [2]Pad
// ถ้าวันหลังจะเล่นผ่านเน็ต ก็ส่งแค่ข้อมูลชุดนี้ข้ามเครื่อง
type Pad struct {
	Held [kCount]bool
	Hit  [kCount]bool
}

func (p Pad) X() float64 {
	v := 0.0
	if p.Held[kLeft] {
		v--
	}
	if p.Held[kRight] {
		v++
	}
	return v
}
func (p Pad) Y() float64 {
	v := 0.0
	if p.Held[kUp] {
		v--
	}
	if p.Held[kDown] {
		v++
	}
	return v
}

// รหัสปุ่มอิงตำแหน่งบนแป้น สลับแป้นเป็นภาษาไทยก็ยังเล่นได้
var defaultKeys = [2][kCount]ebiten.Key{
	{ebiten.KeyW, ebiten.KeyS, ebiten.KeyA, ebiten.KeyD, ebiten.KeyF, ebiten.KeyG},
	{ebiten.KeyArrowUp, ebiten.KeyArrowDown, ebiten.KeyArrowLeft, ebiten.KeyArrowRight, ebiten.KeySlash, ebiten.KeyPeriod},
}

// ปุ่มสำรอง ใช้ได้เสมอถ้าไม่ได้ถูกตั้งให้ปุ่มอื่น
var altKeys = [2][2]ebiten.Key{
	{ebiten.KeySpace, ebiten.KeyQ},
	{ebiten.KeyNumpad1, ebiten.KeyNumpad2},
}

type Input struct {
	prev  [2][kCount]bool
	pads  []ebiten.GamepadID
	P     [2]Pad
	Start bool // Esc หรือ Start บนจอย
	idle  int
}

func keyUsed(k ebiten.Key) bool {
	for _, row := range cfg.Keys {
		for _, v := range row {
			if v == k {
				return true
			}
		}
	}
	return false
}

func (in *Input) Update() {
	in.pads = in.pads[:0]
	for _, id := range ebiten.AppendGamepadIDs(nil) {
		if ebiten.IsStandardGamepadLayoutAvailable(id) {
			in.pads = append(in.pads, id)
		}
	}
	in.Start = inpututil.IsKeyJustPressed(ebiten.KeyEscape)
	for _, id := range in.pads {
		if inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonCenterRight) {
			in.Start = true
		}
	}
	for p := 0; p < 2; p++ {
		var h [kCount]bool
		for i, k := range cfg.Keys[p] {
			h[i] = ebiten.IsKeyPressed(k)
		}
		for i, k := range altKeys[p] {
			if !keyUsed(k) && ebiten.IsKeyPressed(k) {
				h[kA+i] = true
			}
		}
		if id, ok := in.padFor(p); ok {
			readPad(id, &h)
		}
		for i := range h {
			in.P[p].Held[i] = h[i]
			in.P[p].Hit[i] = h[i] && !in.prev[p][i]
		}
		in.prev[p] = h
	}
}

// จอยตัวแรกเป็นของผู้เล่น 1 ตัวที่สองเป็นของผู้เล่น 2 สลับได้ในหน้าตั้งค่า
func (in *Input) padFor(p int) (ebiten.GamepadID, bool) {
	if cfg.SwapPads {
		p = 1 - p
	}
	if p < len(in.pads) {
		return in.pads[p], true
	}
	return 0, false
}

func readPad(id ebiten.GamepadID, h *[kCount]bool) {
	b := func(x ebiten.StandardGamepadButton) bool { return ebiten.IsStandardGamepadButtonPressed(id, x) }
	ax := ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickHorizontal)
	ay := ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickVertical)
	h[kUp] = h[kUp] || b(ebiten.StandardGamepadButtonLeftTop) || ay < -0.45
	h[kDown] = h[kDown] || b(ebiten.StandardGamepadButtonLeftBottom) || ay > 0.45
	h[kLeft] = h[kLeft] || b(ebiten.StandardGamepadButtonLeftLeft) || ax < -0.45
	h[kRight] = h[kRight] || b(ebiten.StandardGamepadButtonLeftRight) || ax > 0.45
	h[kA] = h[kA] || b(ebiten.StandardGamepadButtonRightBottom) || b(ebiten.StandardGamepadButtonRightTop)
	h[kB] = h[kB] || b(ebiten.StandardGamepadButtonRightRight) || b(ebiten.StandardGamepadButtonRightLeft)
}

func (in *Input) any(i int) bool { return in.P[0].Hit[i] || in.P[1].Hit[i] }

// Confirm / Back ใช้ในเมนู กดได้ทั้งสองคน
func (in *Input) Confirm() bool { return in.any(kA) || inpututil.IsKeyJustPressed(ebiten.KeyEnter) }
func (in *Input) Back() bool    { return in.any(kB) || in.Start }

func keyName(k ebiten.Key) string {
	switch k {
	case ebiten.KeyArrowUp:
		return "↑"
	case ebiten.KeyArrowDown:
		return "↓"
	case ebiten.KeyArrowLeft:
		return "←"
	case ebiten.KeyArrowRight:
		return "→"
	case ebiten.KeySlash:
		return "/"
	case ebiten.KeyPeriod:
		return "."
	case ebiten.KeyComma:
		return ","
	case ebiten.KeySemicolon:
		return ";"
	case ebiten.KeyQuote:
		return "'"
	case ebiten.KeyMinus:
		return "-"
	case ebiten.KeyEqual:
		return "="
	case ebiten.KeyBracketLeft:
		return "["
	case ebiten.KeyBracketRight:
		return "]"
	case ebiten.KeyBackslash:
		return "\\"
	case ebiten.KeySpace:
		return "Space"
	case ebiten.KeyControlRight:
		return "Ctrl R"
	case ebiten.KeyShiftRight:
		return "Shift R"
	case ebiten.KeyControlLeft:
		return "Ctrl L"
	case ebiten.KeyShiftLeft:
		return "Shift L"
	}
	s := k.String()
	if len(s) > 5 && s[:5] == "Digit" {
		return s[5:]
	}
	if len(s) > 6 && s[:6] == "Numpad" {
		return "Num " + s[6:]
	}
	return s
}
