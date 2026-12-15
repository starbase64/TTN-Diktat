# TTN Diktat

**Speak German and write in German or English.** TTN Diktat inserts the result into the active Windows or macOS text field. Speech recognition, editing and translation run locally.

[Download for Windows x64](https://github.com/starbase64/TTN-Diktat/releases/latest/download/TTN-Diktat-Setup.exe) · [Releases and checksums](https://github.com/starbase64/TTN-Diktat/releases) · [Deutsche Anleitung](README.md)

## Windows 1.3.3 · Qwen GPU memory

Open **Start → TTN Diktat - AI memory**. Automatic mode checks Vulkan memory at launch, using available NVIDIA memory as an additional limit where possible. If OBS Studio or Adobe Premiere Pro is already running, it chooses the low VRAM profile. Low VRAM caps offload at six layers even if you open other apps later. CPU only keeps Qwen on the CPU. Speech recognition has its own settings.

Restart TTN Diktat after saving. The allocation applies for the session, including wake from sleep. Free memory is a startup estimate, not a guaranteed reservation. CPU processing can take longer. If GPU startup fails the app retries on CPU. The existing idle timer is preserved.

Quit from the tray before a manual upgrade. The unsigned installer retains existing models. The unchanged speech engine still displays 1.3.1 internally. The AI memory window shows the launcher version.

## Windows · AI memory and process management

Windows now cleans up child processes when the launcher exits. Startup checks for abandoned TTN servers and prevents duplicate instances. Qwen unloads after five idle minutes and reloads on demand. The first request after a pause may take longer.


## Dictation and voice commands

Open **AI assistant** to set separate levels for dictation and translation. Level 0 keeps raw dictation or requests literal translation. Level 1 allows punctuation and capitalization. With **Preserve wording** enabled, level 2 rejects changes to the words in a transcript. Levels 3 to 5 allow grammar fixes, smoother prose and professional rewriting. Style preferences guide the local model.

Hold the dictation key for one command at a time. The default wake word is “Befehl”, with “Command” as an alias. You can set your own word. These commands use local patterns and work without Qwen.

| Say | Effect |
| --- | --- |
| Command, correction level two | Set the dictation level |
| Command, less correction | Choose a level by voice or click, or press Esc to cancel |
| Command, translate to French | Set the translation language |
| Command, never replace dictate with speak | Protect a term in the transcript |
| Command, undo | Revert the last assistant change |
| Command, open settings | Open the main window |
| Command, check for updates | Request a check or open GitHub releases on Mac |
| Command, autostart on | Request launch at login |

Use an English-capable model and English input language for spoken English commands. The default input language is German. A recognized wake word prevents insertion. While a question is open, your next recording is treated as an answer. If speech recognition misses the wake word the command may appear as dictation. Check before sending. Feedback can be visual, spoken locally or both. The optional comparison keeps the last pair in memory. Settings and rules are stored in the local profile.

## macOS 14 and later · Test builds

[Apple Silicon](https://github.com/starbase64/TTN-Diktat/releases/download/v1.3.0/TTN-Diktat-1.3.0-macOS-arm64.dmg) · [Intel](https://github.com/starbase64/TTN-Diktat/releases/download/v1.3.0/TTN-Diktat-1.3.0-macOS-x86_64.dmg)

Drag TTN Diktat to Applications. Ad hoc signatures without Apple notarization may prevent launch. Grant microphone and accessibility permissions for recording and pasting. Select a multilingual speech model such as Whisper Large v3. Download Qwen (about 4.7 GB) in **AI assistant** for editing and translation. Use the waveform in the menu bar for settings. Mac updates are manual through GitHub.

- Hold **⌥ Space** for dictation.
- Hold **⇧ ⌥ Space** for translation.

## Windows

**Starting with 1.3.1**, TTN Diktat manages the Windows hotkeys. Select the language you speak in General. Set the right Alt target in AI assistant, English by default. Global Whisper translation is disabled. Start from the TTN Diktat desktop shortcut so that the keyboard handler and local model start together.

1. Use Windows 10 or 11 x64 with a microphone, WebView2 and an up-to-date Vulkan graphics driver. A capable GPU is recommended. Allow at least 8 GB of free storage and an internet connection for setup.
2. Quit any running copy of TTN Diktat. Run **TTN-Diktat-Setup.exe** and confirm installation. The executable is unsigned. The first setup downloads about 5.8 GB. A complete existing installation keeps its models. After setup or an upgrade, a dialog confirms startup. Click OK to keep running in the background.
3. Open Notepad, click in the document and hold one of the keys below. Wait for the recording indicator, speak German, release the key and keep focus in the field until the text appears.

| Key | Result |
| --- | --- |
| Right Ctrl | Corrected German |
| Right Alt (AltGr) | English translation |
| Esc while holding | Cancel recording |

Holding a key for roughly a third of a second can start recording unintentionally. Check names, numbers and negations before sending. If the local AI fails, dictation falls back to the original and translation inserts nothing. Protected fields and elevated apps can block pasting.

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
