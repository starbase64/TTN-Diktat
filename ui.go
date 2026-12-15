package main

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"time"
)

var language = "en"

func languageOf(id uintptr) string {
	if id&0x3ff == 7 {
		return "de"
	}
	return "en"
}
func tr(de, en string) string {
	if language == "de" {
		return de
	}
	return en
}
func localized(s string) string {
	if language == "de" {
		return s
	}
	return strings.NewReplacer(
		"Automatisch nach Updates für TTN Diktat, Whisper und Qwen suchen?", "Check automatically for TTN Diktat, Whisper and Qwen updates?",
		"Bei laufendem Programm einmal täglich über GitHub. Es werden keine Diktate übertragen. Downloads und Installation nur nach Zustimmung.", "Check GitHub once a day while running. Dictations stay on this PC. Downloads and installation require your approval.",
		"Nein aktiviert den manuellen Modus.", "Choose No to check manually.",
		"Keine Modellsicherung vorhanden.", "No model backup available.",
		"Beim nächsten Start alle verfügbaren Modellsicherungen wiederherstellen?", "Restore all available model backups on the next launch?",
		"Update abgebrochen. Die laufende Version bleibt aktiv.", "Update cancelled. The current version remains active.",
		"Das öffentliche GitHub-Projekt ist noch nicht verfügbar oder konnte nicht geprüft werden. Der Offlinebetrieb bleibt möglich.", "The public GitHub repository is not available or could not be checked. You can continue offline.",
		"Programm: kein Release abrufbar.", "App: no release available.",
		"Programm: kein passendes geprüftes Setup.", "App: no compatible installer with a checksum.",
		"Programm: aktuell.", "App: up to date.",
		"Modellliste nicht verfügbar.", "Model list unavailable.",
		"keine neue Freigabe.", "no new release.",
		"Eintrag fehlt oder ungültig.", "missing or invalid entry.",
		"Neustart ausstehend.", "restart pending.",
		"Jetzt herunterladen und beim nächsten Start installieren? Bitte das Fenster bis zum Ende des Downloads offen lassen.", "Download now and install on next launch? Please keep TTN Diktat running until the download finishes.",
		" ist geprüft. Zur Installation TTN Diktat schließen und über den Desktop neu starten.", " verified. Quit TTN Diktat from the system tray and restart it from the desktop to install.",
		"Programmwechsel abgebrochen. Bisherige Version bleibt aktiv.", "Update cancelled. Keeping previous version.",
		"Modellwechsel fehlgeschlagen: ", "Model update failed: ",
		"TTN Diktat auf ", "Update TTN Diktat to ",
		" aktualisieren? Die vorhandenen Modelle bleiben erhalten.", "? Your installed models will be kept.",
		" aktualisieren?", " — update available",
		"Bitte künftig direkt starten über ", "Start the program from ",
		"Handy konnte nicht entpackt werden. Siehe MSI.log in ", "Failed to unpack runtime files. See MSI.log in ",
		"KI-Start fehlgeschlagen", "AI startup failed",
		"Vulkan-Grafiktreiber prüfen.", "Check the Vulkan graphics driver.",
		"Lokales Sprachmodell ist nicht bereit.", "Local language model is not ready.",
		"Lokale KI wurde beendet.", "Local AI stopped.",
		"TTN Diktat läuft bereits.", "TTN Diktat is already running.",
		"TTN Diktat konnte nicht starten. WebView2 prüfen und andere Instanzen beenden.", "TTN Diktat could not start. Check WebView2 and close any other running instances.",
		"Download nicht abgeschlossen. Setup erneut starten.", "Incomplete download. Restart setup.",
		"Prüfsumme falsch. Installation angehalten.", "Checksum mismatch. Installation stopped.",
		"Updateauftrag ungültig", "Invalid update request",
	).Replace(s)
}
func firstNotes(path string) {
	var d M
	b, e := os.ReadFile(path)
	must(e)
	must(json.Unmarshal(b, &d))
	s := d["settings"].(map[string]any)
	if d["ttn_edition"] != version {
		s["whats_new_last_seen_version"] = ""
		d["ttn_edition"] = version
		writeJSON(path, d)
	}
}

func completion(reason string, started bool) string {
	if reason == "" {
		return ""
	}
	done := tr("TTN Diktat wurde installiert", "TTN Diktat has been installed")
	if reason == "update" {
		done = tr("TTN Diktat wurde auf Version "+version+" aktualisiert", "TTN Diktat has been updated to version "+version)
	}
	if !started {
		return done + tr(". Der Start ist fehlgeschlagen.", ". Startup failed.")
	}
	return done + tr(" und gestartet.\n\nDu findest das Wellenform-Symbol neben der Uhr, eventuell unter dem kleinen Pfeil.\n\nRechte Strg-Taste halten zum Diktieren, AltGr zum Übersetzen. Mit OK läuft TTN Diktat im Hintergrund weiter.", " and started.\n\nLook for the waveform icon in the notification area. You may need to show hidden icons.\n\nHold right Ctrl to dictate or right Alt to translate. TTN Diktat keeps running after you click OK.")
}

// A running process alone is insufficient. The engine writes a per-launch
// marker after its tray, settings window and overlay have been initialized.
func waitStarted(marker string, stopped, done <-chan error, limit time.Duration) error {
	timeout := time.NewTimer(limit)
	defer timeout.Stop()
	poll := time.NewTicker(100 * time.Millisecond)
	defer poll.Stop()
	for {
		select {
		case <-stopped:
			return errors.New("TTN Diktat konnte nicht starten. WebView2 prüfen und andere Instanzen beenden.")
		case <-done:
			return errors.New("Lokale KI wurde beendet.")
		default:
		}
		if exists(marker) {
			return nil
		}
		select {
		case <-timeout.C:
			return errors.New(tr("Keine Startbestätigung erhalten.", "No startup confirmation received."))
		case <-poll.C:
		}
	}
}
