# TTN Diktat

**Deutsch sprechen, auf Deutsch oder Englisch schreiben.** TTN Diktat fügt den Text unter Windows und macOS direkt in das aktive Textfeld ein. Spracherkennung und Textbearbeitung laufen lokal.

[Windows-Installer herunterladen](https://github.com/starbase64/TTN-Diktat/releases/latest/download/TTN-Diktat-Setup.exe) · [Alle Versionen und Prüfsummen](https://github.com/starbase64/TTN-Diktat/releases) · [English guide](README.en.md)

## Windows 1.3.3 · Grafikspeicher für Qwen

Bei jedem Start prüft TTN Diktat die von Vulkan gemeldete Speicherkapazität und die freie Reserve. Bei einer einzelnen NVIDIA-Karte fließt nach Möglichkeit zusätzlich der freie Speicher laut nvidia-smi ein. Kleine Karten übernehmen nur einen Teil des Modells. Reicht der Speicher nicht aus oder scheitert der GPU-Start, versucht die App den CPU-Betrieb.

Unter **Start → TTN Diktat - KI-Speicher** stehen drei Einstellungen zur Wahl.

- **Automatisch** ist voreingestellt. Sind OBS Studio oder Adobe Premiere Pro beim Start bereits geöffnet, greift das sparsame Profil.
- **Sparsam** beschränkt Qwen auf höchstens sechs GPU-Schichten. Das empfiehlt sich auch, wenn du OBS oder Premiere erst später öffnest.
- **Nur CPU** führt Qwen auf dem Prozessor aus. Die Spracherkennung hat eigene Einstellungen.

Nach dem Speichern die App im Infobereich beenden und über die Desktop-Verknüpfung neu starten. Die Auswahl gilt für diese Sitzung, auch nach einer Ruhepause. Das Fenster zeigt die gewählte Aufteilung und, sofern verfügbar, die Speichermessung beim Start. Die Reserve ist eine Schätzung. Je nach CPU kann die Textbearbeitung länger dauern. Die automatische Entladung nach Inaktivität bleibt aktiv, sofern du sie nicht deaktiviert hast.

Zum manuellen Update TTN Diktat über das Symbol neben der Uhr beenden und **TTN-Diktat-Setup.exe** ausführen. Die Modelle einer vollständigen Installation bleiben erhalten. Das Setup ist unsigniert. Die unveränderte Sprach-Engine zeigt intern weiterhin 1.3.1 an. Die Version des Starters steht im Fenster KI-Speicher.

## Windows · KI-Speicher und Prozessverwaltung

- Beim Beenden von TTN Diktat räumt Windows auch nach einem unerwarteten Abbruch die zugehörigen Unterprozesse auf.
- Beim Start werden zurückgebliebene TTN-KI-Server geprüft. Nur eindeutig zugeordnete Instanzen ohne aktiven Starter werden beendet. Eine zusätzliche Sperre verhindert parallele Starts derselben Installation.
- Nach fünf Minuten ohne KI-Anfrage entlädt der lokale Server Qwen. Beim nächsten Einsatz lädt er es selbst wieder. Dadurch kann das erste Diktat nach einer Pause etwas länger dauern. Ein laufender llama-server.exe im Ruhezustand ist normal.
- Unter **Start → TTN Diktat - KI-Speicher** siehst du den Modellstatus und wählst 1, 5, 10, 15, 30 Minuten oder „Dauerhaft geladen“. Nach dem Speichern TTN Diktat über das Infobereichssymbol beenden und neu starten.


## Diktat und Sprachbefehle

Öffne **KI-Assistent** und stelle die Stufen für Diktat und Übersetzung getrennt ein. Stufe 0 übernimmt das erkannte Diktat direkt und übersetzt im Übersetzungsmodus möglichst wörtlich. Stufe 1 korrigiert Großschreibung und Satzzeichen. Auf Stufe 2 mit **Wortwahl bewahren** verwirft die App Änderungen an den Wörtern des Diktats. So bleibt „Ich diktiere“ erhalten, wenn die lokale KI daraus „Ich rede es ein“ machen möchte. Stufen 3 bis 5 erlauben Grammatik, flüssigeren Stil und professionelle Formulierungen. Bei höheren Stufen sind die Stilvorgaben Hinweise an das Modell.

Halte die Diktiertaste wie gewohnt gedrückt und sprich einen Befehl pro Aufnahme. Als Codewort ist „Befehl“ voreingestellt. Unter **KI-Assistent** kannst du ein anderes Wort wählen. Die Auswertung nutzt feste Sprachmuster und läuft auch ohne Qwen.

| Gesprochener Text | Wirkung |
| --- | --- |
| Befehl, reduziere die Textkorrektur auf Stufe zwei | Ändert die Korrektur des Diktats |
| Befehl, korrigiere meine Texte weniger | Fragt nach der Stufe. Antworte etwa mit „auf eins“, klicke eine Zahl an oder drücke Esc |
| Befehl, Übersetzung auf Französisch | Ändert die Zielsprache für die Übersetzungstaste |
| Befehl, ersetze diktieren niemals durch einreden | Schützt den erkannten Begriff „diktieren“ |
| Befehl, wenn ich Marstek sage, dann schreibe das immer M A R S T E K | Speichert die Schreibweise MARSTEK |
| Befehl, rückgängig | Nimmt die letzte Änderung im KI-Assistenten zurück |
| Befehl, Einstellungen öffnen | Öffnet das Hauptfenster |
| Befehl, Updates prüfen | Fordert die Updateprüfung an oder öffnet auf dem Mac die Releases |
| Befehl, Autostart ein | Fordert den Start bei der Anmeldung an |

Beginnt eine Aufnahme mit dem erkannten Codewort, bleibt sie aus dem Textfeld heraus. Solange eine Frage offen ist, gilt die nächste Aufnahme als Antwort. Bei falsch erkanntem Codewort kann Text im Eingabefeld erscheinen. Prüfe ihn vor dem Senden. Für Rückmeldungen stehen Einblendung, lokale Sprachausgabe oder beides zur Auswahl. Die optionale Vergleichsansicht hält das letzte Textpaar im Arbeitsspeicher. Eigene Regeln und Einstellungen bleiben im lokalen Profil gespeichert.

## macOS ab Version 14 · Testversion

[Apple Silicon](https://github.com/starbase64/TTN-Diktat/releases/download/v1.3.0/TTN-Diktat-1.3.0-macOS-arm64.dmg) · [Intel](https://github.com/starbase64/TTN-Diktat/releases/download/v1.3.0/TTN-Diktat-1.3.0-macOS-x86_64.dmg)

Ziehe TTN Diktat in den Ordner Programme. Die Apps sind ad hoc signiert und nicht von Apple notarisiert. macOS kann den Start verhindern. Erlaube Mikrofon und Bedienungshilfen für Aufnahme und Einfügen. Wähle ein mehrsprachiges Modell wie Whisper Large v3 und Deutsch als Eingabesprache. Lade für Korrektur und Übersetzung unter **KI-Assistent** das lokale Qwen-Modell (rund 4,7 GB). Über das Wellenform-Symbol in der Menüleiste gelangst du zu den Einstellungen. Updates für den Mac erhältst du manuell über GitHub.

- **⌥ Leertaste** halten zum Diktieren.
- **⇧ ⌥ Leertaste** halten zum Übersetzen.

## Windows

**Ab Version 1.3.1** übernimmt TTN Diktat die Tastenbelegung. Stelle unter Allgemein die Sprache ein, die du sprichst. Unter KI-Assistent wählst du die Zielsprache für AltGr, standardmäßig Englisch. Die globale Whisper-Übersetzung ist deaktiviert. Verwende die Desktop-Verknüpfung TTN Diktat, damit der Tastendienst und das lokale Modell mitstarten.

1. Verwende Windows 10 oder 11 auf einem x64-PC mit Mikrofon, WebView2 und aktuellem Vulkan-Grafiktreiber. Empfohlen wird eine leistungsfähige Grafikkarte. Für die Ersteinrichtung brauchst du Internet und mindestens 8 GB freien Speicher.
2. Beende eine laufende TTN-Version. Starte **TTN-Diktat-Setup.exe** und bestätige die Installation. Das Setup ist nicht digital signiert. Der Erstdownload umfasst rund 5,8 GB. Eine vollständige Vorinstallation behält ihre Modelle. Nach der Installation oder Aktualisierung bestätigt ein Dialog den Start. Mit OK läuft die App weiter.
3. Klicke zum Testen in den Windows-Editor. Halte die gewünschte Taste allein gedrückt und warte auf die Aufnahmeanzeige.
4. Sprich Deutsch, lasse die Taste los und bleibe im Textfeld, bis der Text erscheint.

| Taste | Ergebnis |
| --- | --- |
| Rechte Strg-Taste | Korrigierter deutscher Text |
| Rechte Alt-Taste (AltGr) | Englische Übersetzung |
| Esc während des Haltens | Aufnahme abbrechen |

Die Tasten reagieren nach etwa einer Drittelsekunde. Langes Halten kann unbeabsichtigt eine Aufnahme auslösen. Prüfe vor dem Absenden besonders Zahlen, Namen und Verneinungen. Bei einem KI-Ausfall bleibt das Diktat im Original erhalten. Beim Übersetzen wird dann kein Text eingefügt. Geschützte Felder und als Administrator gestartete Programme können das Einfügen blockieren.

## Einstellungen und Updates

Das Wellenform-Symbol neben der Uhr öffnet die Einstellungen. Windows kann es unter dem kleinen Pfeil ausblenden. Bei deutscher Windows-Anzeigesprache startet die Oberfläche auf Deutsch, sonst auf Englisch. Unter **Info** kannst du die Sprache für die Sitzung wechseln, die Neuerungen lesen, Updates prüfen und vorhandene Modellsicherungen wiederherstellen.

Die freiwillige GitHub-Prüfung läuft bei aktivem Programm höchstens einmal täglich automatisch. Programm und Modelle werden getrennt angeboten. Ein bestätigtes Update wird heruntergeladen, geprüft und beim nächsten Start installiert. Beende TTN Diktat dazu über das Symbol neben der Uhr. Die [Modellliste](updates/models.json) enthält von TTN ausgewählte Pakete. Eine neue Modellgeneration erfordert eine Kompatibilitätsprüfung.

## Datenschutz und Entfernung

Die Audioverarbeitung erfolgt mit Whisper Large v3 und Qwen2.5 7B über lokale Prozesse auf deinem PC. Für Downloads und Updateprüfungen werden externe Server kontaktiert. Dabei werden keine Diktate für die Updateprüfung übertragen. Der Verlauf ist auf null Einträge eingestellt. Temporäre Dateien, Zwischenablage und lokale Protokolle können trotzdem Daten enthalten. Diktiere keine Zugangsdaten.

Zum Entfernen die App im Infobereich beenden. Lösche anschließend die Desktop-Verknüpfung und den Ordner `%LOCALAPPDATA%\TTN-Diktat`. Dadurch entfernst du auch die lokalen Modelle und Einstellungen.

## Projekt

TTN Diktat ist eine unabhängige Anpassung von [Handy](https://github.com/cjpais/Handy) von CJ Pais. Spenden über den Button unter Info gehen an das ursprüngliche Handy-Projekt. Die Änderungen umfassen die zweisprachige Oberfläche, die Diktiertasten, die lokale KI-Nachbearbeitung, die Installation und die Updateprüfung.

[Quellcode bauen](BUILD.md) · [Lizenzen und Quellen](THIRD_PARTY.md) · [Problem melden](https://github.com/starbase64/TTN-Diktat/issues)

Bitte entferne persönliche Daten, Diktate und Zugangsdaten aus öffentlichen Fehlerberichten.
