package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/text/language"
)

type Config struct {
	Lang     string
	Music    int // 0-10
	Sound    int
	Full     bool
	SwapPads bool
	Players  int // plDuo plSolo plCPU
	Skill    int // ความเก่งของเครื่อง 0-2
	Keys     [2][kCount]ebiten.Key
	Best     map[string]int
}

var cfg = defaultConfig()

func defaultConfig() Config {
	return Config{Lang: "th", Music: 6, Sound: 8, Skill: 1, Keys: defaultKeys, Best: map[string]int{}}
}

func cfgPath(slug string) string {
	d, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, slug, "settings.json")
}

func loadConfig() {
	b, err := os.ReadFile(cfgPath(appSlug))
	for _, s := range oldSlugs {
		if !os.IsNotExist(err) {
			break
		}
		b, err = os.ReadFile(cfgPath(s))
	}
	if err != nil {
		return
	}
	n := defaultConfig()
	if json.Unmarshal(b, &n) != nil {
		return // ไฟล์เสียก็ใช้ค่าเริ่มต้น
	}
	n.Music = int(clamp(float64(n.Music), 0, 10))
	n.Players = int(clamp(float64(n.Players), 0, 2))
	n.Skill = int(clamp(float64(n.Skill), 0, 2))
	n.Sound = int(clamp(float64(n.Sound), 0, 10))
	if n.Best == nil {
		n.Best = map[string]int{}
	}
	cfg = n
}

func saveConfig() {
	p := cfgPath(appSlug)
	if p == "" {
		return
	}
	b, _ := json.MarshalIndent(cfg, "", "  ")
	if os.MkdirAll(filepath.Dir(p), 0o755) == nil && os.WriteFile(p+".tmp", b, 0o644) == nil {
		os.Rename(p+".tmp", p)
	}
}

// T เลือกข้อความตามภาษาที่ตั้งไว้
func T(th, en string) string {
	if cfg.Lang == "en" {
		return en
	}
	return th
}

func langTag() language.Tag { return language.Thai }

// record เก็บสถิติสูงสุด คืน true ถ้าทำลายสถิติเดิม
func record(key string, v int) bool {
	if v > cfg.Best[key] {
		cfg.Best[key] = v
		saveConfig()
		return true
	}
	return false
}
