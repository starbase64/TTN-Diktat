# Smoke-test the actual WebView and tray startup with no microphone or model download.
$ErrorActionPreference = 'Stop'
Expand-Archive engine.zip -DestinationPath smoke
$env:TTN_READY = Join-Path $PWD 'started.txt'
$env:HANDY_DISABLE_UPDATER = '1'
New-Item -ItemType Directory -Force smoke/Data | Out-Null
'{"settings":{"settings_schema_version":3,"app_language":"de","show_tray_icon":true,"start_hidden":true,"onboarding_completed":true,"keyboard_implementation":"none","update_checks_enabled":false}}' | Set-Content -Encoding ascii smoke/Data/settings_store.json
$p = Start-Process -FilePath "$PWD/smoke/TTN-Engine.exe" -ArgumentList '--start-hidden' -PassThru
try {
  for ($i=0; $i -lt 120; $i++) {
    if ($p.HasExited) {throw "Exited with code $($p.ExitCode)"}
    if (Test-Path $env:TTN_READY) {break}
    Start-Sleep -Milliseconds 500
  }
  if (!(Test-Path $env:TTN_READY)) {throw 'No startup signal'}
  Start-Sleep -Seconds 4
  if ($p.HasExited) {throw 'Engine stopped after startup'}
  Write-Host 'Engine and WebView created. Startup signal received.'
} finally {
  if (!$p.HasExited) {Stop-Process -Id $p.Id -Force}
}
