#!/bin/bash
# สร้างไฟล์ทั้งสองระบบจากเครื่องเดียว ต้องมีแค่ Go 1.26 ขึ้นไป
set -e
cd "$(dirname "$0")"
mkdir -p dist
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o dist/game-talap .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H windowsgui" -o dist/GameTalap.exe .
ls -lh dist
