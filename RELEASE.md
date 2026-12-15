## Windows · KI-Speicher und Prozessverwaltung

- Beim Beenden von TTN Diktat räumt Windows auch nach einem unerwarteten Abbruch die zugehörigen Unterprozesse auf.
- Beim Start werden zurückgebliebene TTN-KI-Server geprüft. Nur eindeutig zugeordnete Instanzen ohne aktiven Starter werden beendet. Eine zusätzliche Sperre verhindert parallele Starts derselben Installation.
- Nach fünf Minuten ohne KI-Anfrage entlädt der lokale Server Qwen. Beim nächsten Einsatz lädt er es selbst wieder. Dadurch kann das erste Diktat nach einer Pause etwas länger dauern. Ein laufender llama-server.exe im Ruhezustand ist normal.
- Unter **Start → TTN Diktat - KI-Speicher** siehst du den Modellstatus und wählst 1, 5, 10, 15, 30 Minuten oder „Dauerhaft geladen“. Nach dem Speichern TTN Diktat über das Infobereichssymbol beenden und neu starten.

Zum manuellen Update TTN Diktat über das Symbol neben der Uhr beenden und **TTN-Diktat-Setup.exe** ausführen. Die Modelle einer vollständigen Installation bleiben erhalten. Das Setup ist unsigniert. Die eingebettete Sprach-Engine ist unverändert und zeigt intern weiterhin 1.3.1 an. Die Versionsnummer des Starters steht im Fenster KI-Speicher.

## Windows · AI memory and process management

Windows now cleans up child processes when the launcher exits. Startup checks for abandoned TTN servers and prevents duplicate instances. Qwen unloads after five idle minutes and reloads on demand. The first request after a pause may take longer.

Open **Start → TTN Diktat - AI memory** to check model status and select 1, 5, 10, 15, 30 minutes or Always loaded. Restart TTN Diktat to apply. Quit from the tray before a manual upgrade. The unsigned installer retains existing models. The unchanged speech engine still displays 1.3.1 internally. The AI memory window shows the launcher version.

[macOS 1.3.0 · Apple Silicon & Intel](https://github.com/starbase64/TTN-Diktat/releases/tag/v1.3.0)
