package main

import (
	"bytes"
	"encoding/binary"
	"image/png"
	"os"
	"testing"
)

// สร้างไฟล์ไอคอนใหม่เมื่อกำหนด ICON_DIR (ใช้ตอนแก้รูปไอคอนเท่านั้น)
func TestWriteIcon(t *testing.T) {
	dir := os.Getenv("ICON_DIR")
	if dir == "" {
		t.Skip("ไม่ได้กำหนด ICON_DIR")
	}
	ims := appIcon()
	var blobs [][]byte
	for _, im := range ims {
		var b bytes.Buffer
		png.Encode(&b, im)
		blobs = append(blobs, b.Bytes())
	}
	os.WriteFile(dir+"/"+appSlug+".png", blobs[len(blobs)-1], 0o644)
	var o bytes.Buffer
	binary.Write(&o, binary.LittleEndian, []uint16{0, 1, uint16(len(blobs))})
	off := 6 + 16*len(blobs)
	for i, b := range blobs {
		s := ims[i].Bounds().Dx()
		o.Write([]byte{byte(s), byte(s), 0, 0})
		binary.Write(&o, binary.LittleEndian, []uint16{1, 32})
		binary.Write(&o, binary.LittleEndian, []uint32{uint32(len(b)), uint32(off)})
		off += len(b)
	}
	for _, b := range blobs {
		o.Write(b)
	}
	os.WriteFile(dir+"/"+appSlug+".ico", o.Bytes(), 0o644)
}
