package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestIdleChoice(t *testing.T) {
	f := filepath.Join(t.TempDir(), "minutes")
	if idleSeconds(f) != "300" {
		t.Fatal("default")
	}
	for k, v := range map[string]string{"0": "-1", "1": "60", "5": "300", "10": "600", "15": "900", "30": "1800", "-1": "300", "invalid": "300"} {
		save(f, []byte(k))
		if idleSeconds(f) != v {
			t.Fatal(k)
		}
	}
}
func TestModelStatus(t *testing.T) {
	for body, want := range map[string]string{`{"is_sleeping":true}`: "sleep", `{"is_sleeping":false}`: "loaded", "{}": "unknown", "bad": "unknown"} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "GET" || r.URL.Path != "/props" || r.Header.Get("Authorization") != "Bearer test" {
				t.Error("wrong request")
			}
			fmt.Fprint(w, body)
		}))
		got := modelState(srv.URL, "test")
		srv.Close()
		if got != want {
			t.Fatal(got)
		}
	}
}
