package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

var ud = join(root, "Updates")

type prefs struct {
	Auto bool
	Last time.Time
}

func askAuto(p *prefs) {
	p.Auto = msg("Automatisch nach Updates für TTN Diktat, Whisper und Qwen suchen?\n\nBei laufendem Programm einmal täglich über GitHub. Es werden keine Diktate übertragen. Downloads und Installation nur nach Zustimmung.\n\nNein aktiviert den manuellen Modus.", 0x24) == 6
	writeJSON(join(ud, "prefs.json"), p)
}
func monitor(signal string) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println("Updateprüfung angehalten:", e)
		}
	}()
	var p prefs
	pref := join(ud, "prefs.json")
	if !readJSON(pref, &p) {
		askAuto(&p)
	}
	cmds := make(chan string, 1)
	go signalUpdates(signal, cmds)
	timer := time.NewTicker(time.Minute)
	defer timer.Stop()
	manual := false
	for {
		if manual || (p.Auto && time.Since(p.Last) >= 24*time.Hour) {
			p.Last = time.Now()
			writeJSON(pref, p)
			scan(manual)
			manual = false
		}
		select {
		case <-timer.C:
		case s := <-cmds:
			switch s {
			case "U":
				manual = true
			case "A":
				askAuto(&p)
			case "R":
				if !exists(join(ud, "Whisper.previous")) && !exists(join(ud, "Qwen.previous")) {
					msg("Keine Modellsicherung vorhanden.", 64)
				} else if msg("Beim nächsten Start alle verfügbaren Modellsicherungen wiederherstellen?", 0x124) == 6 {
					save(join(ud, "restore"), []byte("1"))
				}
			}
		}
	}
}
func scan(manual bool) {
	defer func() {
		if e := recover(); e != nil {
			msg(fmt.Sprint("Update abgebrochen. Die laufende Version bleibt aktiv.\n", e), 48)
		}
	}()
	var owner struct{ Owner struct{ ID int64 } }
	if err := metadata(api, &owner); err != nil || owner.Owner.ID != 8613747 {
		fmt.Println("GitHub-Updatequelle nicht verfügbar.", err)
		if manual {
			msg("Das öffentliche GitHub-Projekt ist noch nicht verfügbar oder konnte nicht geprüft werden. Der Offlinebetrieb bleibt möglich.", 48)
		}
		return
	}
	var r release
	var c catalog
	report := ""
	offers := []update{}
	if err := metadata(api+"/releases/latest", &r); err != nil {
		report += "Programm: kein Release abrufbar.\n"
	} else if u, ok := r.candidate(); ok {
		offers = append(offers, u)
	} else if number(r.Tag) < 0 || number(r.Tag) > number(version) {
		report += "Programm: kein passendes geprüftes Setup.\n"
	} else {
		report += "Programm: aktuell.\n"
	}
	if metadata(feed, &c) != nil || c.Schema != 1 {
		report += "Modellliste nicht verfügbar.\n"
	} else {
		for _, id := range []string{"Whisper", "Qwen"} {
			found := false
			for _, u := range c.Models {
				if u.ID == id && u.valid() {
					found = true
					if newer(ud, u) {
						offers = append(offers, u)
					} else {
						report += id + ": keine neue Freigabe.\n"
					}
					break
				}
			}
			if !found {
				report += id + ": Eintrag fehlt oder ungültig.\n"
			}
		}
	}
	for _, u := range offers {
		if exists(join(ud, u.ID+".pending")) {
			report += u.ID + ": Neustart ausstehend.\n"
			continue
		}
		old := version
		if u.ID != "App" {
			old = current(ud, u.ID).Version
		}
		if msg(fmt.Sprintf("%s aktualisieren?\n\n%s → %s  (%.1f MB)\n\nJetzt herunterladen und beim nächsten Start installieren? Bitte das Fenster bis zum Ende des Downloads offen lassen.", u.ID, old, u.Version, float64(u.Bytes)/1e6), 0x124) == 6 {
			stage(ud, u)
			msg(u.ID+" ist geprüft. Zur Installation TTN Diktat schließen und über den Desktop neu starten.", 64)
		}
	}
	if manual && report != "" {
		msg(report, 64)
	}
}
func startup() bool {
	mkdir(ud)
	pending := join(ud, "App.pending")
	var u update
	defer func() {
		if e := recover(); e != nil {
			os.Remove(pending)
			msg(fmt.Sprint("Programmwechsel abgebrochen. Bisherige Version bleibt aktiv. ", e), 48)
		}
	}()
	if readJSON(pending, &u) && u.ID == "App" && number(u.Version) > number(version) && digest.MatchString(u.SHA256) {
		src := join(ud, "App.new")
		dst := join(ud, "TTN-Update.exe")
		if exists(src) {
			checkFile(src, u)
			must(os.Rename(src, dst))
		}
		checkFile(dst, u)
		cmd := exec.Command(dst, "--apply")
		cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000}
		must(cmd.Start())
		return true
	}
	hd := filepath.Dir(locate(join(root, "Programm"), "handy.exe"))
	restore := join(ud, "restore")
	for id, path := range map[string]string{"Whisper": join(hd, "Data", "models", whisperName), "Qwen": join(root, "Qwen.gguf")} {
		func() {
			defer func() {
				if e := recover(); e != nil {
					os.Remove(join(ud, id+".pending"))
					msg(fmt.Sprint("Modellwechsel fehlgeschlagen: ", e), 48)
				}
			}()
			if exists(restore) {
				rollback(ud, id, path)
			} else {
				activate(ud, id, path)
			}
		}()
	}
	os.Remove(restore)
	return false
}
func apply(self string) {
	var u update
	p := join(ud, "App.pending")
	check(strings.EqualFold(self, join(ud, "TTN-Update.exe")) && readJSON(p, &u) && u.ID == "App" && number(u.Version) == number(version), "Updateauftrag ungültig")
	checkFile(self, u)
	target := join(root, "TTN-Diktat.exe")
	copyFile(target, join(ud, "TTN-Vorversion.exe"))
	installEngine()
	copyFile(self, target)
	powerShortcut()
	os.Remove(p)
	startup()
	fmt.Println("Aktualisiert auf", version)
	run("update")
}
