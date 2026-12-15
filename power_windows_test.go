package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// Run a copy of the test binary as a dummy server. It never opens a port.
func init() {
	if os.Getenv("TTN_TEST_DUMMY") == "1" && strings.EqualFold(filepath.Base(os.Args[0]), "llama-server.exe") {
		time.Sleep(time.Minute)
		os.Exit(0)
	}
}
func TestLifecycleOwner(t *testing.T) {
	dir := os.Getenv("TTN_TEST_OWNER")
	if dir == "" {
		return
	}
	if os.Getenv("TTN_TEST_JOB") == "1" {
		job()
		lockServer()
	}
	cmd := exec.Command(join(dir, "KI", "llama-server.exe"), "-m", join(dir, "Qwen.gguf"), "--host", "127.0.0.1", "--port", "55555", "--api-key", strings.Repeat("a", 48), "--alias", "ttn", "-ngl", "99")
	cmd.Env = append(os.Environ(), "TTN_TEST_DUMMY=1")
	must(cmd.Start())
	save(join(dir, "pid"), []byte(strconv.Itoa(cmd.Process.Pid)))
	time.Sleep(time.Minute)
}
func TestWindowsLifecycle(t *testing.T) {
	for _, useJob := range []string{"1", "0"} {
		base := t.TempDir()
		t.Setenv("LOCALAPPDATA", base)
		dir := join(base, "TTN-Diktat")
		mkdir(join(dir, "KI"))
		exe, err := os.Executable()
		must(err)
		copyFile(exe, join(dir, "KI", "llama-server.exe"))
		owner := exec.Command(exe, "-test.run=^TestLifecycleOwner$")
		owner.Env = append(os.Environ(), "TTN_TEST_OWNER="+dir, "TTN_TEST_JOB="+useJob)
		owner.Stdout = os.Stdout
		owner.Stderr = os.Stderr
		must(owner.Start())
		defer owner.Process.Kill()
		for i := 0; i < 200 && !exists(join(dir, "pid")); i++ {
			time.Sleep(50 * time.Millisecond)
		}
		data, err := os.ReadFile(join(dir, "pid"))
		must(err)
		pid, err := strconv.Atoi(string(data))
		must(err)
		h, err := syscall.OpenProcess(syscall.SYNCHRONIZE|syscall.PROCESS_TERMINATE, false, uint32(pid))
		must(err)
		defer syscall.CloseHandle(h)
		defer syscall.TerminateProcess(h, 1)
		if useJob == "1" {
			lock, e := syscall.CreateFile(ptr(join(dir, "server.lock")), syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL, 0)
			if e == nil {
				syscall.CloseHandle(lock)
				t.Fatal("second server lock accepted")
			}
		} else {
			cmd := hidden(join(sys, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", cleanLegacy)
			if cmd.Run() == nil {
				t.Fatal("live parent not detected")
			}
			if status, _ := syscall.WaitForSingleObject(h, 0); status == 0 {
				t.Fatal("live server killed")
			}
		}
		must(owner.Process.Kill())
		owner.Wait()
		if useJob == "0" {
			cleanupLegacy()
		}
		if status, e := syscall.WaitForSingleObject(h, 5000); e != nil || status != 0 {
			t.Fatal("child still running", useJob, status, e)
		}
	}
}
func TestWindowsDialog(t *testing.T) {
	for _, lang := range []string{"de", "en"} {
		base := t.TempDir()
		t.Setenv("LOCALAPPDATA", base)
		dir := join(base, "TTN-Diktat")
		mkdir(dir)
		save(join(dir, "idle-minutes.txt"), []byte("10"))
		save(join(dir, "gpu-profile.txt"), []byte("eco"))
		script := strings.Replace(powerForm, "$null=$form.ShowDialog()", `
if($gpu.SelectedIndex -ne 1){throw "profile"}
$form.Add_Shown({$gpu.SelectedIndex=2;$ok.PerformClick()})
$null=$form.ShowDialog()`, 1)
		cmd := hidden(join(sys, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-STA", "-Command", script)
		cmd.Env = append(os.Environ(), "TTN_MENU_LANG="+lang)
		if out, e := cmd.CombinedOutput(); e != nil {
			t.Fatal(string(out), e)
		}
		if profile(join(dir, "gpu-profile.txt")) != "cpu" || idleSeconds(join(dir, "idle-minutes.txt")) != "600" {
			t.Fatal("settings changed")
		}
	}
}
