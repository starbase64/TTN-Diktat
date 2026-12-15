package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var kernel = syscall.NewLazyDLL("kernel32.dll")
var user = syscall.NewLazyDLL("user32.dll")
var keyState = user.NewProc("GetAsyncKeyState")
var root = join(os.Getenv("LOCALAPPDATA"), "TTN-Diktat")
var sys = join(os.Getenv("SystemRoot"), "System32")

func ptr(s string) *uint16 { p, e := syscall.UTF16PtrFromString(s); must(e); return p }
func msg(s string, flags uintptr) uintptr {
	r, _, _ := user.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(ptr(localized(s)))), uintptr(unsafe.Pointer(ptr("TTN Diktat "+version))), flags|0x10000)
	return r
}
func hidden(path string, args ...string) *exec.Cmd {
	c := exec.Command(path, args...)
	c.Dir = filepath.Dir(path)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	return c
}
func copyFile(a, b string) { buf, e := os.ReadFile(a); must(e); save(b, buf) }
func setup(self string) {
	dst := join(root, "TTN-Diktat.exe")
	if exists(dst) && exists(join(root, "entpackt.ok")) && exists(join(root, "Qwen.gguf")) && exists(join(root, "KI", "llama-server.exe")) {
		if msg(tr("TTN Diktat auf "+version+" aktualisieren? Die vorhandenen Modelle bleiben erhalten.", "Update TTN Diktat to "+version+"? Your installed models will be kept."), 0x24) != 6 {
			return
		}
		lockServer()
		cleanupLegacy()
		mkdir(ud)
		copyFile(dst, join(ud, "TTN-Vorversion.exe"))
		installEngine()
		copyFile(self, dst)
		shortcut()
		if !startup() {
			run("update")
		}
		return
	}
	if msg(tr("TTN Diktat für Windows x64 installieren?\n\nLädt Laufzeitdateien, Whisper Large v3 und Qwen2.5 7B herunter (ca. 5,8 GB). Bitte 8 GB frei halten.\n\nZiel: ", "Install TTN Diktat for Windows x64?\n\nDownloads the runtime, Whisper Large v3 and Qwen2.5 7B (about 5.8 GB). Allow 8 GB free space.\n\nDestination: ")+root, 0x24) != 6 {
		return
	}
	showProgress()
	mkdir(root)
	lockServer()
	cleanupLegacy()
	msi := join(root, "Handy.msi")
	zip := join(root, "llama.zip")
	fetch("https://github.com/cjpais/Handy/releases/download/v0.10.3/Handy_0.10.3_x64_en-US.msi", msi, "a030286c3dada543efcb8f311f13bdf55e97b8768576e9b83dab878dd6778310")
	app := join(root, "Programm")
	if !exists(join(root, "entpackt.ok")) {
		mkdir(app)
		fmt.Println(tr("Entpacke Laufzeitdateien ...", "Extracting runtime files ..."))
		cmd := hidden(join(sys, "msiexec.exe"), "/a", msi, "/qn", "TARGETDIR="+app, "/L*v", join(root, "MSI.log"))
		if e := cmd.Run(); e != nil {
			panic("Handy konnte nicht entpackt werden. Siehe MSI.log in " + root + " (" + e.Error() + ")")
		}
		locate(app, "handy.exe")
		save(join(root, "entpackt.ok"), []byte("1"))
	}
	hd := filepath.Dir(locate(app, "handy.exe"))
	save(join(hd, "portable"), []byte("Handy Portable Mode"))
	fetch("https://github.com/ggml-org/llama.cpp/releases/download/b13304/llama-b13304-bin-win-vulkan-x64.zip", zip, "d1921e88a33f0d43b6a81cfd2703cecb46fa418c3a126834a6bcf7314f21f1ef")
	ai := join(root, "KI")
	unpack(zip, ai)
	for _, lib := range []string{"msvcp140.dll", "msvcp140_1.dll", "msvcp140_2.dll", "vcruntime140.dll", "vcruntime140_1.dll", "vcruntime140_threads.dll"} {
		if exists(join(hd, lib)) {
			copyFile(join(hd, lib), join(ai, lib))
		}
	}
	fetch("https://blob.handy.computer/ggml-large-v3-q5_0.bin", join(hd, "Data", "models", "ggml-large-v3-q5_0.bin"), "d75795ecff3f83b5faa89d1900604ad8c780abd5739fae406de19f23ecd98ad1")
	fetch("https://huggingface.co/bartowski/Qwen2.5-7B-Instruct-GGUF/resolve/8911e8a47f92bac19d6f5c64a2e2095bd2f7d031/Qwen2.5-7B-Instruct-Q4_K_M.gguf", join(root, "Qwen.gguf"), "65b8fcd92af6b4fefa935c625d1ac27ea29dcb6ee14589c55a8f115ceaaa1423")

	installEngine()
	copyFile(self, dst)
	shortcut()
	fmt.Println(tr("Installation fertig.", "Installation complete."))
	mkdir(ud)
	run("install")
}
func powerShortcut() {
	ps := hidden(join(sys, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", `$ErrorActionPreference='Stop'; $s=New-Object -ComObject WScript.Shell; $d=[Environment]::GetFolderPath('Programs'); $name=if($env:TTN_MENU_LANG -eq 'de'){'TTN Diktat - KI-Speicher.lnk'}else{'TTN Diktat - AI memory.lnk'}; $l=$s.CreateShortcut((Join-Path $d $name)); $l.TargetPath=Join-Path $env:LOCALAPPDATA 'TTN-Diktat\TTN-Diktat.exe'; $l.Arguments='--power'; $l.WorkingDirectory=Split-Path $l.TargetPath; $l.Save()`)
	ps.Env = append(os.Environ(), "TTN_MENU_LANG="+language)
	if ps.Run() != nil {
		msg(tr("KI-Speicher über TTN-Diktat.exe --power öffnen.", "Open AI memory via TTN-Diktat.exe --power."), 48)
	}
}
func shortcut() {
	powerShortcut()
	dst := join(root, "TTN-Diktat.exe")
	ps := hidden(join(sys, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", `$ErrorActionPreference='Stop'; $s=New-Object -ComObject WScript.Shell; $d=$s.SpecialFolders.Item('Desktop'); $l=$s.CreateShortcut((Join-Path $d 'TTN Diktat.lnk')); $l.TargetPath=Join-Path $env:LOCALAPPDATA 'TTN-Diktat\TTN-Diktat.exe'; $l.WorkingDirectory=Split-Path $l.TargetPath; $l.IconLocation=$l.TargetPath+',0'; $l.Description='TTN Diktat'; $l.Save()`)
	if ps.Run() != nil {
		msg("Bitte künftig direkt starten über "+dst, 48)
	}

}
func down(k uintptr) bool { v, _, _ := keyState.Call(k); return v&32768 != 0 }
func run(reason string) {
	defer func() {
		if err := recover(); err != nil {
			if reason != "" {
				panic(completion(reason, false) + "\n\n" + fmt.Sprint(err))
			}
			panic(err)
		}
	}()

	hd := locate(join(root, "Programm"), "TTN-Engine.exe")
	list, e := hidden(join(sys, "tasklist.exe"), "/FI", "IMAGENAME eq TTN-Engine.exe", "/NH").Output()
	must(e)
	check(!bytes.Contains(bytes.ToLower(list), []byte("ttn-engine.exe")), "TTN Diktat läuft bereits.")
	job()
	listener, e := net.Listen("tcp4", "127.0.0.1:0")
	must(e)
	defer listener.Close()
	base := "http://" + listener.Addr().String() + "/v1"
	cfg := join(filepath.Dir(hd), "Data", "settings_store.json")
	configure(cfg, base)
	firstNotes(cfg)
	os.Setenv("HANDY_DISABLE_UPDATER", "1")
	os.Remove(join(filepath.Dir(cfg), "ttn-update.cmd.txt"))
	free, e := net.Listen("tcp4", "127.0.0.1:0")
	must(e)
	port := fmt.Sprint(free.Addr().(*net.TCPAddr).Port)
	free.Close()
	server := "http://127.0.0.1:" + port
	secret := make([]byte, 24)
	_, e = rand.Read(secret)
	must(e)
	key := hex.EncodeToString(secret)
	fmt.Println(tr("Lade lokale KI. Bitte warten ...", "Loading local AI. Please wait ..."))
	seconds := idleSeconds(join(root, "idle-minutes.txt"))
	ai := hidden(join(root, "KI", "llama-server.exe"), "-m", join(root, "Qwen.gguf"), "--host", "127.0.0.1", "--port", port, "--api-key", key, "--alias", "ttn", "-ngl", "99", "-c", "8192", "-np", "1", "--no-webui", "--sleep-idle-seconds", seconds)
	must(ai.Start())
	defer ai.Process.Kill()
	done := make(chan error, 1)
	go func() { done <- ai.Wait() }()
	ready := false
	for i := 0; i < 180; i++ {
		time.Sleep(500 * time.Millisecond)
		select {
		case err := <-done:
			panic(fmt.Sprintf("KI-Start fehlgeschlagen (%v). Vulkan-Grafiktreiber prüfen.", err))
		default:
		}
		req, _ := http.NewRequest("GET", server+"/v1/models", nil)
		req.Header.Set("Authorization", "Bearer "+key)
		r, e := local.Do(req)
		if e == nil {
			r.Body.Close()
			if r.StatusCode == 200 {
				ready = true
				break
			}
		}
	}
	check(ready, "Lokales Sprachmodell ist nicht bereit.")
	go watchModel(server, key, join(root, "qwen-state.txt"), seconds)
	go http.Serve(listener, handler(server, key))
	fmt.Println(tr("Starte TTN Diktat ...", "Starting TTN Diktat ..."))
	handy := hidden(hd, "--start-hidden")
	marker := join(filepath.Dir(cfg), "ttn-started-"+key[:12])
	defer os.Remove(marker)
	handy.Env = append(os.Environ(), "TTN_LAUNCHER="+join(root, "TTN-Diktat.exe"), "TTN_URL="+server, "TTN_KEY="+key, "TTN_READY="+marker)
	must(handy.Start())
	defer handy.Process.Kill()
	stopped := make(chan error, 1)
	go func() { stopped <- handy.Wait() }()
	must(waitStarted(marker, stopped, done, 60*time.Second))
	os.Remove(marker)
	detachConsole()
	if note := completion(reason, true); note != "" {
		msg(note, 64)
	}
	reason = ""
	go monitor(join(filepath.Dir(cfg), "ttn-update.cmd.txt"))
	toggle := func(flag string) { must(hidden(hd, flag).Run()) }
	esc := false
	for {
		time.Sleep(20 * time.Millisecond)
		select {
		case <-done:
			panic("Lokale KI wurde beendet.")
		case <-stopped:
			return
		default:
		}
		if pressed := down(27); pressed != esc {
			esc = pressed
			if esc && exists(join(filepath.Dir(cfg), "ttn-question")) {
				_ = os.WriteFile(join(filepath.Dir(cfg), "ttn-cancel"), nil, 0600)
			}
		}
		k, _ := dictationKey(down(rightCtrl), down(rightAlt))
		if k == 0 {
			continue
		}
		time.Sleep(320 * time.Millisecond)
		// Resolve again after the modifier sequence has settled. On international
		// keyboards AltGr may be accompanied by a Ctrl event.
		k, flag := dictationKey(down(rightCtrl), down(rightAlt))
		if k == 0 {
			continue
		}
		// Ignore ordinary shortcuts already held with Ctrl or AltGr. No text is captured.
		combo := false
		for v := uintptr(0x30); v <= 0x5a; v++ {
			if down(v) {
				combo = true
				break
			}
		}
		if combo {
			for down(k) {
				time.Sleep(20 * time.Millisecond)
			}
			continue
		}
		if k == rightCtrl {
			mode.Store(1)
			fmt.Println("Deutsch")
		} else {
			mode.Store(2)
			fmt.Println("English")
		}
		toggle(flag)
		cancel := false
		for down(k) {
			if down(27) {
				cancel = true
				break
			}
			time.Sleep(20 * time.Millisecond)
		}
		if cancel {
			hidden(hd, "--cancel").Run()
			for down(k) {
				time.Sleep(30 * time.Millisecond)
			}
		} else {
			time.Sleep(140 * time.Millisecond)
			toggle(flag)
		}
		time.Sleep(350 * time.Millisecond)
	}
}
func main() {
	id, _, _ := kernel.NewProc("GetUserDefaultUILanguage").Call()
	language = languageOf(id)
	kernel.NewProc("SetConsoleOutputCP").Call(65001)
	defer func() {
		if e := recover(); e != nil {
			msg(fmt.Sprint(e), 16)
			os.Exit(1)
		}
	}()
	if len(os.Args) == 2 && os.Args[1] == "--power" {
		powerDialog()
		return
	}
	applying := len(os.Args) == 2 && os.Args[1] == "--apply"
	if applying {
		time.Sleep(1500 * time.Millisecond)
	}
	h, _, e := kernel.NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(ptr("Local\\TTN-Diktat-1"))))
	self, err := os.Executable()
	must(err)
	if e == syscall.ERROR_ALREADY_EXISTS && strings.EqualFold(self, join(root, "TTN-Diktat.exe")) {
		running, err := hidden(join(sys, "tasklist.exe"), "/FI", "IMAGENAME eq TTN-Engine.exe", "/NH").Output()
		if err == nil && bytes.Contains(bytes.ToLower(running), []byte("ttn-engine.exe")) {
			must(hidden(locate(join(root, "Programm"), "TTN-Engine.exe")).Run())
			return
		}
		msg(tr("TTN Diktat wird noch geladen.", "TTN Diktat is still loading."), 64)
		return
	}
	check(h != 0 && e != syscall.ERROR_ALREADY_EXISTS, tr("TTN Diktat läuft bereits. Bitte vor der Installation über das Symbol neben der Uhr beenden.", "TTN Diktat is running. Please quit it from the notification area before installing."))
	if applying {
		lockServer()
		cleanupLegacy()
		apply(self)
		return
	}
	if strings.EqualFold(self, join(root, "TTN-Diktat.exe")) {
		lockServer()
		cleanupLegacy()
		if startup() {
			return
		}
		run("")
	} else {
		setup(self)
	}
}
