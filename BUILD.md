# TTN Diktat 1.3.3

## Version display for the next Windows release

Before releasing any version after 1.3.3, use a fresh TTN-Engine artifact built with the updated localize.py. Replace the archive reference and checksum in the release workflow and the hashes in package_windows.go and ui_test.go. The old 1.3.3 archive still displays 1.3.1.

The launcher passes the version constant from updates.go to the engine via TTN_APP_VERSION. About, the tray and What's New read that value. Keep winres/winres.json in sync and regenerate the resource object. Run the full Go tests before publishing. Verify all three displays by launching the installed application, including an offline launch.

## Build the launcher and installer

Use Go 1.27.5. Download [engine.zip](https://github.com/starbase64/TTN-Diktat/releases/download/v1.3.3/engine.zip) from this release into the repository root. This is the Windows engine built from Handy with the changes in localize.py. The engine is embedded by Go. End users only need TTN-Diktat-Setup.exe.

On Windows x64, run the following in PowerShell.

```powershell
if ((Get-FileHash .\engine.zip -Algorithm SHA256).Hash -ne '489e93c8e9246ace5cfeb8c0adabf5052a9df0d7d50b3e4f90c6fa18ec97e073') { throw 'Wrong engine archive' }
go test -buildvcs=false .
if ($LASTEXITCODE) { throw 'Tests failed' }
go build -buildvcs=false -trimpath -ldflags="-s -w -H=windowsgui" -o TTN-Diktat-Setup.exe .
```

For cross-compilation, run tests on the host first, then set GOOS=windows and GOARCH=amd64 for the build. Regenerate the resource object with go-winres v0.3.3 and `go-winres make --arch amd64` after changing the icons or Windows metadata.

## Build the engine from source

The [Windows workflow](.github/workflows/windows.yml) checks out [Handy v0.10.3](https://github.com/cjpais/Handy/tree/v0.10.3), runs localize.py in its root and builds the frontend and Rust runtime. Follow those steps on Windows or run the workflow manually on your fork. Use the complete TTN-Engine artifact ZIP. A new build will have a different hash. After reviewing the output, update the digest in package_windows.go and ui_test.go. The release workflow checks a specific archive and installer for v1.3.3 only.

See [the model catalog](updates/models.json) for the initial model hashes. The public updater targets starbase64/TTN-Diktat. Forks must configure their own update channel and distinguish their branding.

## Mac and command tests

Version 1.3.3 is a Windows-only patch. For the published Mac packages use the v1.3.0 tag.

Run `python3 tests/commands.py` with stable Rust and Cargo. It tests the command router with a temporary profile, including a simulated local model that attempts to paraphrase a dictation.

For macOS, use the manual workflow dispatch and the macOS matrix in [the desktop workflow](.github/workflows/windows.yml) for the application. Build the matching [local server](.github/workflows/llama.yml) for each architecture. Extract both artifacts into an empty input directory on that architecture, then run `bash mac-package.sh` from the repository root. The script applies ad hoc signatures, checks the application bundle and verifies the mounted image. It does not notarize the app. Each release needs fresh artifact IDs and SHA-256 digests. The release workflow refers to temporary GitHub artifacts, so rebuild those after expiry.

For the optional translation regression test, start llama-server with the pinned Qwen GGUF on the loopback interface and alias ttn. Set TTN_TEST_SERVER to the loopback HTTP URL with port, and TTN_TEST_KEY to the local server key. Run `python3 tests/commands.py`. This passes three German examples through the actual editing code, switches modes and checks all six translation levels. The test uses text inputs. Physical key presses and microphone capture require a Windows device.
