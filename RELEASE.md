## Windows 1.3.3 · Grafikspeicher für Qwen

Bei jedem Start prüft TTN Diktat die von Vulkan gemeldete Speicherkapazität und die freie Reserve. Bei einer einzelnen NVIDIA-Karte fließt nach Möglichkeit zusätzlich der freie Speicher laut nvidia-smi ein. Kleine Karten übernehmen nur einen Teil des Modells. Reicht der Speicher nicht aus oder scheitert der GPU-Start, versucht die App den CPU-Betrieb.

Unter **Start → TTN Diktat - KI-Speicher** stehen drei Einstellungen zur Wahl.

- **Automatisch** ist voreingestellt. Sind OBS Studio oder Adobe Premiere Pro beim Start bereits geöffnet, greift das sparsame Profil.
- **Sparsam** beschränkt Qwen auf höchstens sechs GPU-Schichten. Das empfiehlt sich auch, wenn du OBS oder Premiere erst später öffnest.
- **Nur CPU** führt Qwen auf dem Prozessor aus. Die Spracherkennung hat eigene Einstellungen.

Nach dem Speichern die App im Infobereich beenden und über die Desktop-Verknüpfung neu starten. Die Auswahl gilt für diese Sitzung, auch nach einer Ruhepause. Das Fenster zeigt die gewählte Aufteilung und, sofern verfügbar, die Speichermessung beim Start. Die Reserve ist eine Schätzung. Je nach CPU kann die Textbearbeitung länger dauern. Die automatische Entladung nach Inaktivität bleibt aktiv, sofern du sie nicht deaktiviert hast.

Zum manuellen Update TTN Diktat über das Symbol neben der Uhr beenden und **TTN-Diktat-Setup.exe** ausführen. Die Modelle einer vollständigen Installation bleiben erhalten. Das Setup ist unsigniert. Die unveränderte Sprach-Engine zeigt intern weiterhin 1.3.1 an. Die Version des Starters steht im Fenster KI-Speicher.

## Windows 1.3.3 · Qwen GPU memory

Open **Start → TTN Diktat - AI memory**. Automatic mode checks Vulkan memory at launch, using available NVIDIA memory as an additional limit where possible. If OBS Studio or Adobe Premiere Pro is already running, it chooses the low VRAM profile. Low VRAM caps offload at six layers even if you open other apps later. CPU only keeps Qwen on the CPU. Speech recognition has its own settings.

Restart TTN Diktat after saving. The allocation applies for the session, including wake from sleep. Free memory is a startup estimate, not a guaranteed reservation. CPU processing can take longer. If GPU startup fails the app retries on CPU. The existing idle timer is preserved.

Quit from the tray before a manual upgrade. The unsigned installer retains existing models. The unchanged speech engine still displays 1.3.1 internally. The AI memory window shows the launcher version.

[macOS 1.3.0 · Apple Silicon & Intel](https://github.com/starbase64/TTN-Diktat/releases/tag/v1.3.0)
