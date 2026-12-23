// ตลับคู่ (Talap Khu) รวมเกมสไตล์ตลับสำหรับเล่นสองคนบนเครื่องเดียว
package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

const version = "0.4.1"

const envMute = "TALAPKHU_MUTE"

func runMuted() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe)
	cmd.Env = append(os.Environ(), envMute+"=1")
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Println("talapkhu", version)
		return
	}
	loadConfig()
	if err := loadFont(); err != nil {
		fmt.Fprintln(os.Stderr, "โหลดฟอนต์ไม่ได้:", err)
		os.Exit(1)
	}
	ebiten.SetWindowTitle(T("ตลับคู่", "Talap Khu"))
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowSizeLimits(W, H, -1, -1)
	ebiten.SetWindowIcon(appIcon())
	prewarm()
	prewarm(bgNames(0)...)
	k := 2
	if mw, mh := ebiten.Monitor().Size(); mw >= W*3+100 && mh >= H*3+100 {
		k = 3
	}
	ebiten.SetWindowSize(W*k, H*k)
	ebiten.SetFullscreen(cfg.Full)
	ebiten.SetRunnableOnUnfocused(true)
	if os.Getenv(envMute) == "" {
		snd = NewSound()
	}
	if err := ebiten.RunGame(NewApp()); err != nil && err != ebiten.Termination {
		// เครื่องที่ไม่มีอุปกรณ์เสียงจะเปิดเกมไม่ได้ ให้เปิดใหม่แบบเงียบแทน
		if snd != nil && strings.Contains(err.Error(), "audio") && runMuted() == nil {
			return
		}
		fmt.Fprintln(os.Stderr, "เปิดเกมไม่ได้:", err)
		os.Exit(1)
	}
}
