package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestSetup(t *testing.T) {
	dir := t.TempDir()
	p := join(dir, "settings_store.json")
	save(p, []byte(`{"settings":{"selected_microphone":"USB"}}`))
	configure(p, "http://127.0.0.1:1234/v1")
	b, _ := os.ReadFile(p)
	for _, target := range []string{"USB", "large", "ttn", "127.0.0.1:1234", "${output}"} {
		if !strings.Contains(string(b), target) {
			t.Fatal(target)
		}
	}
	payload := "abcdefgh"
	path := join(dir, "payload")
	save(path+".part", []byte("abc"))
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Range") != "bytes=3-" {
			t.Error("wrong range")
		}
		w.WriteHeader(206)
		fmt.Fprint(w, payload[3:])
	}))
	defer s.Close()
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(payload)))
	fetch(s.URL, path, hash)
	if !verify(path, hash) || verify(path, "bad") {
		t.Fatal("hash")
	}
	if exists("../llama.zip") {
		unpack("../llama.zip", dir)
		locate(dir, "llama-server.exe")
	}
}
func TestProxy(t *testing.T) {
	for _, i := range []int32{1, 2, 3} {
		mode.Store(i)
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer test" {
				t.Error("invalid token")
			}
			var x struct{ Messages []struct{ Content string } }
			json.NewDecoder(r.Body).Decode(&x)
			if !strings.Contains(x.Messages[0].Content, map[bool]string{true: "only English", false: "corrected German"}[i == 2]) || x.Messages[1].Content != "Grüße" {
				t.Error("prompt")
			}
			if i == 3 {
				w.WriteHeader(500)
				return
			}
			io.WriteString(w, `{"choices":[{"message":{"content":"OK"},"finish_reason":"stop"}]}`)
		}))
		defer s.Close()
		w := httptest.NewRecorder()
		handler(s.URL, "test")(w, httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(`{"messages":[{"role":"user","content":"Grüße"}]}`)))
		if i == 3 && w.Code != 502 || i != 3 && (w.Code != 200 || !strings.Contains(w.Body.String(), "OK")) {
			t.Fatal(w.Code)
		}
	}
}
func TestZip(t *testing.T) {
	dir := t.TempDir()
	p := join(dir, "input.zip")
	f, _ := os.Create(p)
	z := zip.NewWriter(f)
	z.Create("../outside")
	z.Close()
	f.Close()
	defer func() {
		if recover() == nil {
			t.Error("unsafe archive accepted")
		}
	}()
	unpack(p, dir)
}

func TestRightAltAndCtrl(t *testing.T) {
	for _, c := range []struct {
		ctrl, alt bool
		key       uintptr
		flag      string
	}{
		{false, false, 0, ""},
		{true, false, 0xa3, "--toggle-transcription"},
		{false, true, 0xa5, "--toggle-post-process"},
		{true, true, 0xa5, "--toggle-post-process"},
	} {
		key, flag := dictationKey(c.ctrl, c.alt)
		if key != c.key || flag != c.flag {
			t.Fatal(c, key, flag)
		}
	}
}

func TestMigrateGlobalTranslation(t *testing.T) {
	p := join(t.TempDir(), "settings_store.json")
	save(p, []byte(`{"settings":{"translate_to_english":true,"keyboard_implementation":"handy_keys","shortcut_activation":"push_to_talk","selected_microphone":"USB"}}`))
	configure(p, "local")
	var d M
	if !readJSON(p, &d) {
		t.Fatal("read")
	}
	s := d["settings"].(map[string]any)
	if s["translate_to_english"] != false || s["keyboard_implementation"] != "none" || s["selected_language"] != "de" || s["selected_microphone"] != "USB" {
		t.Fatal(s)
	}
}
