# TTN Diktat 1.2.0

## Build the launcher and installer

Use Go 1.27.5. Download [engine.zip](https://github.com/starbase64/TTN-Diktat/releases/download/v1.2.0/engine.zip) from this release into the repository root. This is the Windows engine built from Handy with the changes in localize.py. The engine is embedded by Go. End users only need TTN-Diktat-Setup.exe.

On Windows x64, run the following in PowerShell.

```powershell
if ((Get-FileHash .\engine.zip -Algorithm SHA256).Hash -ne '893508bedf8ff8ad9d5ec45b498ea29eb58587ddce351762fe603e4b6276160d') { throw 'Wrong engine archive' }
go test -buildvcs=false .
if ($LASTEXITCODE) { throw 'Tests failed' }
go build -buildvcs=false -trimpath -ldflags="-s -w -H=windowsgui" -o TTN-Diktat-Setup.exe .
```

For cross-compilation, run tests on the host first, then set GOOS=windows and GOARCH=amd64 for the build. Regenerate the resource object with go-winres v0.3.3 and `go-winres make --arch amd64` after changing the icons or Windows metadata.

## Build the engine from source

The [Windows workflow](.github/workflows/windows.yml) checks out [Handy v0.10.3](https://github.com/cjpais/Handy/tree/v0.10.3), runs localize.py in its root and builds the frontend and Rust runtime. Follow those steps on Windows or run the workflow manually on your fork. Use the complete TTN-Engine artifact ZIP. A new build will have a different hash. After reviewing the output, update the digest in package_windows.go and ui_test.go. The release workflow checks a specific archive and installer for v1.2.0 only.

See [the model catalog](updates/models.json) for the initial model hashes. The public updater targets starbase64/TTN-Diktat. Forks must configure their own update channel and distinguish their branding.
