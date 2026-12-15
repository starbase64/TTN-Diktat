package main

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

//go:embed engine.zip
var payload []byte

func installEngine() {
	dir := filepath.Dir(locate(join(root, "Programm"), "handy.exe"))
	archive := join(ud, "engine.zip")
	mkdir(ud)
	save(archive, payload)
	defer os.Remove(archive)
	check(verify(archive, "893508bedf8ff8ad9d5ec45b498ea29eb58587ddce351762fe603e4b6276160d"), tr("Beschädigtes Installationspaket.", "Damaged installation package."))
	unpack(archive, dir)
	check(exists(join(dir, "TTN-Engine.exe")), "TTN-Engine.exe missing")
	save(join(dir, "portable"), []byte("Handy Portable Mode"))
}
func showProgress() {
	if r, _, _ := kernel.NewProc("AllocConsole").Call(); r == 0 {
		return
	}
	kernel.NewProc("SetConsoleOutputCP").Call(65001)
	if out, e := os.OpenFile("CONOUT$", os.O_WRONLY, 0); e == nil {
		os.Stdout = out
	}
	fmt.Println("TTN Diktat", version)
}
func signalUpdates(file string, out chan<- string) {
	t := time.NewTicker(600 * time.Millisecond)
	defer t.Stop()
	for range t.C {
		b, e := os.ReadFile(file)
		if e != nil {
			continue
		}
		if os.Remove(file) != nil {
			continue
		}
		switch s := string(b); s {
		case "A", "U", "R":
			select {
			case out <- s:
			default:
			}
		}
	}
}
func detachConsole() {
	kernel.NewProc("FreeConsole").Call()
	user.NewProc("MessageBeep").Call(0x40)
}
