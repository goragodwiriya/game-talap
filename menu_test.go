package main

import (
	"os"
	"path/filepath"
	"testing"
)

// ทุกเกมต้องไปถึงได้ทั้งด้วยซ้ายขวาอย่างเดียวและขึ้นลงผสม ไม่ว่ามีกี่เกม
func TestGridMove(t *testing.T) {
	for n := 1; n <= 13; n++ {
		seen := map[int]bool{0: true}
		for i, k := 0, 0; k < n; k++ {
			i = menuMove(i, n, 1, 0)
			seen[i] = true
		}
		if len(seen) != n {
			t.Errorf("%d เกม กดขวาไปถึงแค่ %d", n, len(seen))
		}
		for i := 0; i < n; i++ {
			d := menuMove(i, n, 0, 1)
			if d != n && d/gridCols != i/gridCols+1 {
				t.Errorf("%d เกม กดลงจาก %d ไป %d", n, i, d)
			}
			if u := menuMove(i, n, 0, -1); u != n && u != i-gridCols {
				t.Errorf("%d เกม กดขึ้นจาก %d ไป %d", n, i, u)
			}
		}
	}
}

// เปลี่ยนชื่อแอปแล้ว ค่าและสถิติเดิมต้องยังอยู่
func TestOldSettings(t *testing.T) {
	d := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", d)
	t.Setenv("AppData", d)
	old := cfg
	defer func() { cfg = old }()
	os.MkdirAll(filepath.Join(d, "talapkhu"), 0o755)
	os.WriteFile(filepath.Join(d, "talapkhu", "settings.json"), []byte(`{"Lang":"en","Music":3,"Best":{"tank":1234}}`), 0o644)
	cfg = defaultConfig()
	loadConfig()
	if cfg.Lang != "en" || cfg.Music != 3 || cfg.Best["tank"] != 1234 {
		t.Fatalf("อ่านค่าเดิมไม่ได้ %+v", cfg)
	}
	record("tank", 2000)
	cfg = defaultConfig()
	loadConfig()
	if cfg.Best["tank"] != 2000 || cfg.Lang != "en" {
		t.Fatalf("ค่าใหม่ไม่ถูกใช้ %+v", cfg)
	}
}
