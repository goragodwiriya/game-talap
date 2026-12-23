package main

// ชื่อแอปอยู่ที่นี่ที่เดียว ถ้าจะเปลี่ยนให้แก้ตรงนี้กับ build.sh และ README
const (
	appTH   = "เกมส์ตลับ"
	appEN   = "Game Talap"
	appSlug = "game-talap" // ชื่อคำสั่งและโฟลเดอร์เก็บค่า

	version = "0.5.0"
)

// ชื่อโฟลเดอร์เก็บค่าของรุ่นก่อนๆ ถ้ายังไม่มีค่าใหม่จะอ่านจากที่นี่ คะแนนเดิมจึงไม่หาย
var oldSlugs = []string{"talapkhu"}
