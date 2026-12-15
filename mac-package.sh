#!/bin/bash
# Run on a native runner with the matching engine and llama-server in input/.
set -euo pipefail
arch=$(uname -m)
app="image/TTN Diktat.app"
resources="$app/Contents/Resources"
bin="$app/Contents/MacOS"
mkdir -p "$resources" "$bin" TTN.iconset
cp -R input/resources licenses "$resources/"
cp LICENSE *LICENSE*txt LICENSE-LLVM-OpenMP THIRD_PARTY.md "$resources/"
for n in 16 32 128 256 512; do
  sips -z "$n" "$n" input/ttn.png --out "TTN.iconset/icon_${n}x${n}.png" >/dev/null
  sips -z "$((n*2))" "$((n*2))" input/ttn.png --out "TTN.iconset/icon_${n}x${n}@2x.png" >/dev/null
done
iconutil -c icns TTN.iconset -o "$resources/TTN.icns"
python3 - <<'PY'
import plistlib
with open('input/Info.plist','rb') as f: info=plistlib.load(f)
info.update(CFBundleName='TTN Diktat', CFBundleDisplayName='TTN Diktat', CFBundleExecutable='TTN Diktat',
 CFBundleIdentifier='de.starbase64.ttndiktat',CFBundleInfoDictionaryVersion='6.0',CFBundlePackageType='APPL',
 CFBundleVersion='1.3.0',CFBundleShortVersionString='1.3.0',CFBundleIconFile='TTN.icns',
 CFBundleDevelopmentRegion='en',CFBundleLocalizations=['de','en'],NSHighResolutionCapable=True,
 NSMicrophoneUsageDescription='TTN Diktat uses the microphone for local speech recognition.',
 LSMinimumSystemVersion='14.0')
with open('image/TTN Diktat.app/Contents/Info.plist','wb') as f:plistlib.dump(info,f)
PY
mkdir "$resources/de.lproj"
echo '"NSMicrophoneUsageDescription" = "TTN Diktat benötigt das Mikrofon zur lokalen Spracherkennung.";' > "$resources/de.lproj/InfoPlist.strings"
install -m 755 input/handy "$bin/TTN Diktat"
install -m 755 input/llama-server "$bin/llama-server"
for exe in "$bin/"*; do
  lipo "$exe" -verify_arch "$arch"
  otool -L "$exe"
  codesign --force --sign - "$exe"
done
codesign --force --sign - "$app"
codesign --verify --deep --strict --verbose=2 "$app"
test -s "$resources/resources/models/silero-vad-v6.2-F32.gguf"
"$bin/llama-server" --version
"$bin/TTN Diktat" --list-models --json > catalog.json
grep -q large catalog.json
ln -s /Applications image/Applications
name=TTN-Diktat-1.3.0-macOS-$arch.dmg
for attempt in 1 2 3; do
  if hdiutil create -ov -volname "TTN Diktat" -srcfolder image -format UDZO "$name"; then break; fi
  sleep 5
done
hdiutil verify "$name"
mkdir -p check
hdiutil attach -nobrowse -readonly -mountpoint "$PWD/check" "$name"
codesign --verify --deep --strict "check/TTN Diktat.app"
test -L check/Applications
hdiutil detach "$PWD/check"
shasum -a 256 "$name"
