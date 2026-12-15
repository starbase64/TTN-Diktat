package main

import (
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

func idleSeconds(path string) string {
	data, _ := os.ReadFile(path)
	switch v := strings.TrimSpace(string(data)); v {
	case "0":
		return "-1"
	case "1", "5", "10", "15", "30":
		m, _ := strconv.Atoi(v)
		return strconv.Itoa(m * 60)
	}
	return "300"
}

// /props is exempt from the server's idle timer. Never persist its full
// response or the credential passed to the inference backend.
func modelState(server, key string) string {
	req, err := http.NewRequest("GET", server+"/props", nil)
	if err != nil {
		return "unknown"
	}
	req.Header.Set("Authorization", "Bearer "+key)
	c := *local
	c.Timeout = 3 * time.Second
	res, err := c.Do(req)
	if err != nil {
		return "unknown"
	}
	defer res.Body.Close()
	var p struct {
		Sleeping *bool `json:"is_sleeping"`
	}
	if res.StatusCode != 200 || json.NewDecoder(res.Body).Decode(&p) != nil || p.Sleeping == nil {
		return "unknown"
	}
	if *p.Sleeping {
		return "sleep"
	}
	return "loaded"
}
func watchModel(server, key, path, seconds string) {
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	previous := ""
	for {
		state := modelState(server, key)
		if state != previous {
			data := []byte(strconv.Itoa(os.Getpid()) + " " + state + " " + seconds)
			if os.WriteFile(path+".tmp", data, 0600) == nil && os.Rename(path+".tmp", path) == nil {
				previous = state
			}
		}
		<-tick.C
	}
}
