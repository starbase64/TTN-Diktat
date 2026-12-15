# TTN Diktat

**Speak German and write in German or English.** TTN Diktat inserts the result into the active Windows text field. Speech recognition, editing and translation run locally.

[Download for Windows x64](https://github.com/starbase64/TTN-Diktat/releases/latest/download/TTN-Diktat-Setup.exe) · [Releases and checksums](https://github.com/starbase64/TTN-Diktat/releases) · [Deutsche Anleitung](README.md)

## Getting started

1. Use Windows 10 or 11 x64 with a microphone, WebView2 and an up-to-date Vulkan graphics driver. A capable GPU is recommended. Allow at least 8 GB of free storage and an internet connection for setup.
2. Quit any running copy of TTN Diktat. Run **TTN-Diktat-Setup.exe** and confirm installation. The executable is unsigned. The first setup downloads about 5.8 GB. A complete existing installation keeps its models.
3. Open Notepad, click in the document and hold one of the keys below. Wait for the recording indicator, speak German, release the key and keep focus in the field until the text appears.

| Key | Result |
| --- | --- |
| Right Ctrl | Corrected German |
| Right Alt (AltGr) | English translation |
| Esc while holding | Cancel recording |

Holding a key for roughly a third of a second can start recording unintentionally. Check names, numbers and negations before sending. If processing fails, the original German transcript may be inserted. Protected fields and elevated apps can block pasting.

## Settings and updates

Open the waveform icon in the notification area, under the small arrow if hidden. German Windows display languages select German. Other locales select English. Under **About**, switch language for this session, read release notes, check for updates or restore available model backups.

Optional automatic checks contact GitHub once a day while the app runs. App and model updates are offered separately. After approval, the app downloads and verifies the update. Quit via the tray icon and restart to install. The [model list](updates/models.json) contains selected TTN package revisions. New model families require compatibility testing.

## Privacy and removal

Whisper Large v3 and Qwen2.5 7B run locally. Downloads and update checks use external servers. Update checks do not transmit dictations. History is configured for zero entries. Temporary files, clipboard contents and local logs can still contain data. Avoid dictating credentials.

To uninstall, quit from the tray, delete the desktop shortcut and remove `%LOCALAPPDATA%\TTN-Diktat`. This also deletes local models and preferences.

## Project

TTN Diktat is an independent adaptation of [Handy](https://github.com/cjpais/Handy) by CJ Pais. The donation button supports the original Handy project. TTN adds a bilingual interface, dictation controls, local processing, installation and updates.

[Build instructions](BUILD.md) · [Licenses and sources](THIRD_PARTY.md) · [Report an issue](https://github.com/starbase64/TTN-Diktat/issues)

Please remove personal data, transcripts and credentials before posting an issue.
