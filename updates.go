package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const version = "1.3.1"
const repo = "starbase64/TTN-Diktat"
const api = "https://api.github.com/repos/" + repo
const feed = "https://raw.githubusercontent.com/" + repo + "/main/updates/models.json"
const whisperName = "ggml-large-v3-q5_0.bin"
const whisperHash = "d75795ecff3f83b5faa89d1900604ad8c780abd5739fae406de19f23ecd98ad1"
const qwenHash = "65b8fcd92af6b4fefa935c625d1ac27ea29dcb6ee14589c55a8f115ceaaa1423"
const qwenFile = "Qwen2.5-7B-Instruct-Q4_K_M.gguf"
const qwenBase = "https://huggingface.co/bartowski/Qwen2.5-7B-Instruct-GGUF/resolve/"

var digest = regexp.MustCompile("^[0-9a-f]{64}$")
var tag = regexp.MustCompile("^v?(0|[1-9][0-9]{0,5})[.](0|[1-9][0-9]{0,5})[.](0|[1-9][0-9]{0,5})$")

func number(s string) int64 {
	x := tag.FindStringSubmatch(s)
	if x == nil {
		return -1
	}
	var n int64
	for _, p := range x[1:] {
		i, _ := strconv.ParseInt(p, 10, 64)
		n = n*1000000 + i
	}
	return n
}

type update struct {
	ID, Version, URL, SHA256 string
	Bytes                    int64
}
type catalog struct {
	Schema int
	Models []update
}
type release struct {
	Tag               string `json:"tag_name"`
	Draft, Prerelease bool
	Assets            []struct {
		Name, Digest string
		Size         int64
	}
}

func (r release) candidate() (update, bool) {
	if r.Draft || r.Prerelease || number(r.Tag) <= number(version) {
		return update{}, false
	}
	for _, a := range r.Assets {
		h, ok := strings.CutPrefix(a.Digest, "sha256:")
		if ok && digest.MatchString(h) && a.Name == "TTN-Diktat-Setup.exe" && a.Size > 0 && a.Size < 250000000 {
			return update{"App", r.Tag, "https://github.com/" + repo + "/releases/download/" + r.Tag + "/" + a.Name, h, a.Size}, true
		}
	}
	return update{}, false
}
func (u update) valid() bool {
	if !digest.MatchString(u.SHA256) || number(u.Version) < 0 || u.Bytes < 1 || u.Bytes > 8000000000 {
		return false
	}
	switch u.ID {
	case "Whisper":
		return regexp.MustCompile(`^https://blob\.handy\.computer/ggml-large-v3-q5_0([.-][a-zA-Z0-9_-]+)?\.bin$`).MatchString(u.URL)
	case "Qwen":
		return regexp.MustCompile("^" + regexp.QuoteMeta(qwenBase) + "[a-f0-9]{40}/" + regexp.QuoteMeta(qwenFile) + "$").MatchString(u.URL)
	}
	return false
}
func metadata(url string, out any) error {
	c := http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	r, e := c.Get(url)
	if e != nil {
		return e
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return fmt.Errorf("HTTP %d", r.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(out)
}
func readJSON(p string, out any) bool {
	b, e := os.ReadFile(p)
	return e == nil && json.Unmarshal(b, out) == nil
}
func writeJSON(p string, v any) { b, e := json.MarshalIndent(v, "", "  "); must(e); save(p, b) }
func baseline(id string) update {
	h := qwenHash
	if id == "Whisper" {
		h = whisperHash
	}
	return update{ID: id, Version: "1.0.0", SHA256: h}
}
func current(dir, id string) update {
	var u update
	if readJSON(join(dir, id+".json"), &u) && u.ID == id && u.valid() {
		return u
	}
	return baseline(id)
}
func newer(dir string, u update) bool {
	if !u.valid() {
		return false
	}
	old := current(dir, u.ID)
	return number(u.Version) > number(old.Version) && old.SHA256 != u.SHA256
}
func stage(dir string, u update) {
	dst := join(dir, u.ID+".new")
	fetch(u.URL, dst, u.SHA256)
	checkFile(dst, u)
	writeJSON(join(dir, u.ID+".pending"), u)
}
func checkFile(path string, u update) {
	st, e := os.Stat(path)
	must(e)
	check(st.Size() == u.Bytes && verify(path, u.SHA256), "Update ist beschädigt: "+u.ID)
}
func activate(dir, id, path string) {
	p := join(dir, id+".pending")
	var u update
	if !readJSON(p, &u) || u.ID != id || !newer(dir, u) {
		return
	}
	src := join(dir, id+".new")
	if !exists(src) && verify(path, u.SHA256) {
		writeJSON(join(dir, id+".json"), u)
		os.Remove(p)
		return
	}
	checkFile(src, u)
	old := current(dir, id)
	check(verify(path, old.SHA256), "Abweichende lokale Datei: "+id)
	backup := join(dir, id+".previous")
	if exists(backup) {
		must(os.Remove(backup))
	}
	must(os.Link(path, backup))
	writeJSON(backup+".json", old)
	must(os.Rename(src, path))
	writeJSON(join(dir, id+".json"), u)
	os.Remove(p)
}
func rollback(dir, id, path string) {
	backup := join(dir, id+".previous")
	var old update
	if !exists(backup) {
		return
	}
	check(readJSON(backup+".json", &old) && old.ID == id && verify(backup, old.SHA256), "Sicherung ungültig")
	must(os.Rename(backup, path))
	writeJSON(join(dir, id+".json"), old)
	os.Remove(join(dir, id+".pending"))
}
