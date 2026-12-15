package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestGPUPlan(t *testing.T) {
	small := "Available devices:\r\n  Vulkan0: NVIDIA GeForce RTX 2060 (6144 MiB, 4984 MiB free)\r\n"
	large := "  Vulkan1: NVIDIA GeForce RTX 4090 (24564 MiB, 14687 MiB free)\n"
	igpu := "  Vulkan0: AMD Radeon(TM) Graphics (48000 MiB, 39000 MiB free)\n"
	for _, tc := range []struct {
		name, devices, setting string
		busy                   bool
		free, want             int
	}{
		{"Streaming PC", small, "auto", false, 4984, 10},
		{"Gaming PC", igpu + large, "auto", false, 14687, 99},
		{"OBS running", small, "auto", true, 4902, 6},
		{"Premiere running", large, "auto", true, 14687, 6},
		{"VRAM almost full", small, "auto", false, 195, 0},
		{"VRAM busy", small, "auto", false, 3500, 4},
		{"Vulkan only", small, "auto", false, -1, 10},
		{"integrated only", igpu, "auto", false, -1, 0},
		{"eco", large, "eco", false, -1, 6},
		{"forced CPU", large, "cpu", false, -1, 0},
		{"no GPU", "Available devices:\n  (none)", "auto", false, -1, 0},
		{"invalid VRAM", "Vulkan0: bad (4096 MiB, 9999 MiB free)", "auto", false, -1, 0},
		{"4GB", "Vulkan0: AMD Radeon RX 6400 (4096 MiB, 3360 MiB free)", "auto", false, -1, 3},
		{"8GB", "Vulkan0: NVIDIA GeForce (8192 MiB, 7850 MiB free)", "auto", false, -1, 16},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := chooseGPU(tc.devices, tc.setting, tc.busy, tc.free)
			if g.Layers != tc.want {
				t.Fatal(g)
			}
			args := strings.Join(g.args(), " ")
			if tc.want == 0 && !strings.Contains(args, "--device none -ngl 0") {
				t.Fatal(args)
			}
			if tc.want == 99 && !strings.Contains(args, "--device Vulkan1 -ngl 99") {
				t.Fatal(args)
			}
		})
	}
}
func TestProfile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profile")
	if profile(path) != "auto" {
		t.Fatal("default")
	}
	for value, want := range map[string]string{"eco": "eco", "cpu": "cpu", "auto": "auto", "garbage": "auto"} {
		save(path, []byte(value))
		if profile(path) != want {
			t.Fatal(value)
		}
	}
}
