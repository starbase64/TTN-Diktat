# TTN Diktat

**Deutsch sprechen, auf Deutsch oder Englisch schreiben.** TTN Diktat fügt den Text unter Windows direkt in das aktive Textfeld ein. Spracherkennung und Textbearbeitung laufen lokal.

[Windows-Installer herunterladen](https://github.com/starbase64/TTN-Diktat/releases/latest/download/TTN-Diktat-Setup.exe) · [Alle Versionen und Prüfsummen](https://github.com/starbase64/TTN-Diktat/releases) · [English guide](README.en.md)

## Erste Schritte

1. Verwende Windows 10 oder 11 auf einem x64-PC mit Mikrofon, WebView2 und aktuellem Vulkan-Grafiktreiber. Empfohlen wird eine leistungsfähige Grafikkarte. Für die Ersteinrichtung brauchst du Internet und mindestens 8 GB freien Speicher.
2. Beende eine laufende TTN-Version. Starte **TTN-Diktat-Setup.exe** und bestätige die Installation. Das Setup ist nicht digital signiert. Der Erstdownload umfasst rund 5,8 GB. Eine vollständige Vorinstallation behält ihre Modelle.
3. Klicke zum Testen in den Windows-Editor. Halte die gewünschte Taste allein gedrückt und warte auf die Aufnahmeanzeige.
4. Sprich Deutsch, lasse die Taste los und bleibe im Textfeld, bis der Text erscheint.

| Taste | Ergebnis |
| --- | --- |
| Rechte Strg-Taste | Korrigierter deutscher Text |
| Rechte Alt-Taste (AltGr) | Englische Übersetzung |
| Esc während des Haltens | Aufnahme abbrechen |

Die Tasten reagieren nach etwa einer Drittelsekunde. Langes Halten kann unbeabsichtigt eine Aufnahme auslösen. Prüfe vor dem Absenden besonders Zahlen, Namen und Verneinungen. Bei einem Fehler in der Nachbearbeitung kann der deutsche Rohtext erscheinen. Geschützte Felder und als Administrator gestartete Programme können das Einfügen blockieren.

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
