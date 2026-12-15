package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDisplayLanguage(t *testing.T) {
	defer func() { language = "en" }()
	for id, expected := range map[uintptr]string{0x407: "de", 0x807: "de", 0xc07: "de", 0x409: "en", 0x40c: "en", 0: "en"} {
		language = languageOf(id)
		path := filepath.Join(t.TempDir(), "settings_store.json")
		configure(path, "http://127.0.0.1:2000/v1")
		firstNotes(path)
		var j M
		if !readJSON(path, &j) {
			t.Fatal(id)
		}
		s := j["settings"].(map[string]any)
		if s["app_language"] != expected || s["selected_language"] != "de" || s["show_tray_icon"] != true || s["start_hidden"] != true || s["whats_new_last_seen_version"] != "" {
			t.Fatal(id, s)
		}
		s["whats_new_last_seen_version"] = "0.10.0"
		writeJSON(path, j)
		configure(path, "local")
		firstNotes(path)
		readJSON(path, &j)
		if j["settings"].(map[string]any)["whats_new_last_seen_version"] != "0.10.0" {
			t.Fatal("already shown")
		}
		if (localized("Automatisch nach Updates für TTN Diktat, Whisper und Qwen suchen?")[0] == 'A') != (expected == "de") {
			t.Fatal("prompt")
		}
	}
}
func TestEngineArchive(t *testing.T) {
	if !verify("engine.zip", "5791644820bb2a1b6a790ffd4a18687bf3624c57a29cb7a74bf63dfc192c40ce") {
		t.Fatal("engine checksum")
	}
	dir := t.TempDir()
	mkdir(join(dir, "Data"))
	save(join(dir, "Data", "kept"), []byte("profile"))
	unpack("engine.zip", dir)
	for _, p := range []string{"TTN-Engine.exe", "Handy-LICENSE.txt", "ggml-vulkan.dll", "transcribe.dll", "portable", "resources/tray_idle.png", "resources/models/silero-vad-v6.2-F32.gguf", "Data/kept"} {
		if !exists(filepath.Join(dir, p)) {
			t.Fatal(p)
		}
	}
}

func TestCompletion(t *testing.T) {
	defer func() { language = "en" }()
	for _, lang := range []string{"en", "de"} {
		language = lang
		if completion("", true) != "" || completion("", false) != "" {
			t.Fatal("ordinary launch")
		}
		for _, reason := range []string{"install", "update"} {
			ok, failed := completion(reason, true), completion(reason, false)
			if !strings.Contains(ok, tr("und gestartet", "and started")) || !strings.Contains(ok, tr("Uhr", "notification area")) || strings.Contains(failed, tr("und gestartet", "and started")) || !strings.Contains(failed, tr("fehlgeschlagen", "failed")) || strings.Contains(ok, version) != (reason == "update") {
				t.Fatal(ok, failed)
			}
		}
	}
}

func TestWaitStarted(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "ready")
	stopped, done := make(chan error, 1), make(chan error, 1)
	if waitStarted(marker, stopped, done, time.Millisecond) == nil {
		t.Fatal("missing signal")
	}
	save(marker, []byte("1"))
	if err := waitStarted(marker, stopped, done, time.Second); err != nil {
		t.Fatal(err)
	}
	stopped <- nil
	if waitStarted(marker, stopped, done, time.Second) == nil {
		t.Fatal("early exit")
	}
	done <- nil
	if waitStarted(marker, stopped, done, time.Second) == nil {
		t.Fatal("AI exited")
	}
}
