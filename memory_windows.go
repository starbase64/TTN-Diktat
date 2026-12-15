package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func probe(path string, args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, path, args...)
	c.Dir = filepath.Dir(path)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	b, e := c.Output()
	if e != nil {
		return ""
	}
	return string(b)
}

func detectPlan(exe string) gpuPlan {
	setting := profile(join(root, "gpu-profile.txt"))
	if setting == "cpu" {
		return gpuPlan{}
	}
	devices := probe(exe, "--list-devices")
	free := -1
	if strings.Contains(strings.ToLower(devices), "nvidia") {
		// A single NVIDIA adapter can be matched without guessing device order.
		out := strings.TrimSpace(probe(join(sys, "nvidia-smi.exe"), "--query-gpu=memory.free", "--format=csv,noheader,nounits"))
		if v, e := strconv.Atoi(out); e == nil && v >= 0 {
			free = v
		}
	}
	apps := strings.ToLower(probe(join(sys, "tasklist.exe"), "/FO", "CSV", "/NH"))
	busy := strings.Contains(apps, `"obs64.exe"`) || strings.Contains(apps, `"obs32.exe"`) || strings.Contains(apps, `"adobe premiere pro.exe"`)
	return chooseGPU(devices, setting, busy, free)
}

func startQwen(exe, port, server, key, seconds string, plan gpuPlan) (*exec.Cmd, chan error, error) {
	args := []string{"-m", join(root, "Qwen.gguf"), "--host", "127.0.0.1", "--port", port, "--api-key", key, "--alias", "ttn", "-c", "8192", "-np", "1", "--no-webui", "--sleep-idle-seconds", seconds}
	ai := hidden(exe, append(args, plan.args()...)...)
	if err := ai.Start(); err != nil {
		return nil, nil, err
	}
	done := make(chan error, 1)
	go func() { done <- ai.Wait() }()
	client := *local
	client.Timeout = 2 * time.Second
	deadline := time.Now().Add(90 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case err := <-done:
			return nil, nil, fmt.Errorf("Qwen (%v)", err)
		case <-time.After(500 * time.Millisecond):
		}
		req, _ := http.NewRequest("GET", server+"/v1/models", nil)
		req.Header.Set("Authorization", "Bearer "+key)
		r, e := client.Do(req)
		if e == nil {
			r.Body.Close()
			if r.StatusCode == 200 {
				return ai, done, nil
			}
		}
	}
	_ = ai.Process.Kill()
	<-done
	return nil, nil, fmt.Errorf("Qwen timeout")
}

func launchQwen(port, server, key, seconds string) (*exec.Cmd, chan error) {
	exe := join(root, "KI", "llama-server.exe")
	plan := detectPlan(exe)
	ai, done, err := startQwen(exe, port, server, key, seconds, plan)
	if err != nil && plan.Layers > 0 {
		// The failed server has exited and been reaped before we reuse its port.
		plan.Layers = 0
		ai, done, err = startQwen(exe, port, server, key, seconds, plan)
	}
	if err != nil {
		panic(fmt.Sprintf("%s (%v)", tr("Lokale KI konnte nicht starten.", "Local AI could not start."), err))
	}
	_ = os.WriteFile(join(root, "qwen-device.txt"), []byte(plan.status()), 0600)
	return ai, done
}
