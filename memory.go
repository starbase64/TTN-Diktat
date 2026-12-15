package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// llama.cpp b13304 --list-devices. Only pass validated backend IDs to the
// server. Use one device so layer splitting cannot consume a second GPU.
var gpuLine = regexp.MustCompile(`(?m)^\s*(Vulkan[0-9]+): (.+) \(([0-9]{1,7}) MiB, ([0-9]{1,7}) MiB free\)\s*$`)
var sharedGPU = regexp.MustCompile(`(?i)(Intel.*(UHD|Iris|HD Graphics)|Radeon\(TM\) Graphics|Radeon (Graphics|[0-9]{3,4}M\b)|llvmpipe|Microsoft Basic|Software Adapter)`)

type gpuPlan struct {
	Device              string
	Total, Free, Layers int
}

func profile(path string) string {
	b, _ := os.ReadFile(path)
	switch strings.TrimSpace(string(b)) {
	case "eco":
		return "eco"
	case "cpu":
		return "cpu"
	default:
		return "auto"
	}
}

// Conservative estimates for Qwen2.5 7B Q4, 8192 tokens and one slot.
// Reserve space for the desktop, then budget overhead and individual layers.
// The driver may report a process budget rather than physical free memory.
func allocation(total, free int, eco bool) int {
	if total < 4096 || free <= 0 || free > total {
		return 0
	}
	reserve, capLayers := 2048, 6
	switch {
	case total >= 15360:
		reserve, capLayers = 4096, 99
	case total >= 11264:
		reserve, capLayers = 3072, 22
	case total >= 7680:
		reserve, capLayers = 2560, 16
	case total >= 5632:
		capLayers = 10
	}
	if eco {
		capLayers = min(capLayers, 6)
		reserve = max(reserve, 2560)
	}
	if capLayers == 99 && free >= reserve+6144 {
		return 99
	}
	n := min(capLayers, 24, (free-reserve-640)/192)
	if n < 3 {
		return 0
	}
	return n
}
func chooseGPU(devices, setting string, busy bool, nvidiaFree int) gpuPlan {
	var best gpuPlan
	if setting == "cpu" {
		return best
	}
	for _, m := range gpuLine.FindAllStringSubmatch(devices, -1) {
		if sharedGPU.MatchString(m[2]) {
			continue
		}
		total, _ := strconv.Atoi(m[3])
		free, _ := strconv.Atoi(m[4])
		if free > total {
			continue
		}
		if nvidiaFree >= 0 && strings.Contains(strings.ToLower(m[2]), "nvidia") {
			free = min(free, nvidiaFree)
		}
		layers := allocation(total, free, setting == "eco" || busy)
		if layers > best.Layers || layers == best.Layers && free > best.Free {
			best = gpuPlan{m[1], total, free, layers}
		}
	}
	return best
}
func (g gpuPlan) args() []string {
	if g.Layers == 0 {
		return []string{"--device", "none", "-ngl", "0", "--no-kv-offload", "--no-op-offload", "--fit", "off"}
	}
	args := []string{"--device", g.Device, "-ngl", strconv.Itoa(g.Layers), "--fit", "off"}
	if g.Layers < 99 {
		args = append(args, "--no-op-offload")
	}
	return args
}
func (g gpuPlan) status() string {
	mode := "CPU"
	if g.Layers == 99 {
		mode = "GPU"
	} else if g.Layers > 0 {
		mode = "CPU + GPU · " + strconv.Itoa(g.Layers) + " " + tr("GPU-Schichten", "GPU layers")
	}
	if g.Total > 0 {
		mode += fmt.Sprintf("\n%s · %d / %d MiB %s", g.Device, g.Free, g.Total, tr("frei beim Start", "free at launch"))
	}
	return mode
}
