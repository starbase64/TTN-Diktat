package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestReleases(t *testing.T) {
	for _, s := range []string{"1.0.0", "1.1.0", "v1.1.0", "v1.2.0-rc", "../1.2.0", "v1.10.0"} {
		var r release
		e := json.Unmarshal([]byte(fmt.Sprintf(`{"tag_name":"%s","assets":[{"name":"TTN-Diktat-Setup.exe","size":300,"digest":"sha256:%s"}]}`, s, qwenHash)), &r)
		if e != nil {
			t.Fatal(e)
		}
		if _, ok := r.candidate(); ok != (s == "v1.10.0") {
			t.Fatal(s)
		}
		r.Prerelease = true
		if _, ok := r.candidate(); ok {
			t.Fatal("prerelease")
		}
		r.Prerelease = false
		r.Assets[0].Digest = ""
		if _, ok := r.candidate(); ok {
			t.Fatal("missing hash")
		}
	}
}
func TestCatalog(t *testing.T) {
	var c catalog
	d := t.TempDir()
	if !readJSON("updates/models.json", &c) || len(c.Models) != 2 {
		t.Fatal("catalog")
	}
	for _, u := range c.Models {
		if !u.valid() || newer(d, u) {
			t.Fatal(u.ID)
		}
		u.Version = "1.0.1"
		if newer(d, u) {
			t.Fatal("same bytes")
		}
		u.SHA256 = strings.Repeat("a", 64)
		if !newer(d, u) {
			t.Fatal("new model")
		}
		u.URL = "https://invalid.example/file"
		if newer(d, u) {
			t.Fatal("origin")
		}
	}
}
func TestActivateRollback(t *testing.T) {
	var c catalog
	readJSON("updates/models.json", &c)
	for _, u := range c.Models {
		d := t.TempDir()
		path := join(d, "active")
		before := []byte("before")
		after := []byte("after")
		save(path, before)
		u.SHA256 = fmt.Sprintf("%x", sha256.Sum256(before))
		u.Bytes = int64(len(before))
		writeJSON(join(d, u.ID+".json"), u)
		u.Version = "2.0.0"
		u.SHA256 = fmt.Sprintf("%x", sha256.Sum256(after))
		u.Bytes = int64(len(after))
		writeJSON(join(d, u.ID+".pending"), u)
		save(join(d, u.ID+".new"), []byte("bogus"))
		func() {
			defer func() {
				if recover() == nil {
					t.Fatal("corrupt accepted")
				}
			}()
			activate(d, u.ID, path)
		}()
		if b, _ := os.ReadFile(path); string(b) != "before" {
			t.Fatal("overwritten")
		}
		save(join(d, u.ID+".new"), after)
		activate(d, u.ID, path)
		if !verify(path, u.SHA256) || newer(d, u) {
			t.Fatal("activation")
		}
		rollback(d, u.ID, path)
		if b, _ := os.ReadFile(path); string(b) != "before" || !newer(d, u) {
			t.Fatal("rollback")
		}
	}
}
func TestReleaseAPI(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/missing" {
			w.WriteHeader(404)
			return
		}
		fmt.Fprint(w, `{"tag_name":"v1.5.0"}`)
	}))
	defer srv.Close()
	var r release
	if metadata(srv.URL, &r) != nil || r.Tag != "v1.5.0" || metadata(srv.URL+"/missing", &r) == nil {
		t.Fatal("api")
	}
}
