from pathlib import Path
import json
def edit(path,old,new):
 p=Path(path)
 s=p.read_text(encoding='utf-8')
 assert old in s,old
 p.write_text(s.replace(old,new),encoding='utf-8')
models=json.loads(Path('src-tauri/src/catalog/catalog.json').read_text(encoding='utf-8'))['models']
asr=[x for x in models if x['role']=='asr']
original=sorted({x['description'] for x in asr if x['description']})
de="""Präzise in vielen Sprachen. Ohne Grafikkarte langsam.
Präzise und mit Übersetzungsfunktion. Am besten mit Apple Silicon oder einer Grafikkarte.
Präzise und mit Übersetzungsfunktion. Eine Grafikkarte wird empfohlen.
Höchste Genauigkeit für 25 europäische Sprachen.
Vielseitige Empfehlung für englische Diktate.
Besonders geeignet für Arabisch und für den Wechsel zwischen Arabisch und Englisch.
Für Chinesisch, Kantonesisch und weitere asiatische Sprachen im Wechsel mit Englisch.
Besonders gut für Japanisch, auch für Thai, Indonesisch und Malaiisch geeignet.
Für russische Diktate optimiert. Bei Englisch kann es zu Fehlern kommen.
Unterstützt besonders viele Sprachen, benötigt aber etwas mehr Zeit.
Zuverlässig in vielen Sprachen, besonders für Griechisch und Polnisch.
Sehr gute englische Spracherkennung auch auf schwächerer Hardware. Nur Englisch.
Extrem schnelle englische Spracherkennung, besonders mit Grafikkarte.
Schnelle und genaue Spracherkennung für viele europäische Sprachen.
Schnell und präzise. Gute Wahl für mehrsprachige Diktate.
Schnelle und genaue Diktate in 14 Sprachen, auch auf schwächerer Hardware.
Für medizinische Notizen optimiert. Für allgemeine Diktate weniger geeignet.
Für Besprechungen mit gleichzeitig sprechenden Personen. Für Einzeldiktate weniger geeignet.
Gut für Mandarin, Englisch und Japanisch.
Sehr schnelle Erkennung von Mandarin, Japanisch und Koreanisch. Schwächen bei Kantonesisch.
Besonders präzise in 14 Sprachen. Eine Grafikkarte wird empfohlen.
Besonders präzises kleines Modell für europäische Sprachen.
Viele Sprachen mit brauchbarer Genauigkeit. Am besten mit Apple Silicon oder einer Grafikkarte.
Mehrsprachig, besonders präzise bei Italienisch und Spanisch. Apple Silicon oder eine separate Grafikkarte empfohlen.
Nur Russisch.
Taiwanisches Mandarin mit englischen Einschüben. Traditionelle Schrift ohne Satzzeichen.
Sehr kleines englisches Modell. Auch mit dem Prozessor fast verzögerungsfrei.
Klein und schnell, auch auf schwächerer Hardware.
Sehr hohe Genauigkeit in mehreren Sprachen. Am besten mit Apple Silicon oder einer Grafikkarte.
Sehr genau bei Englisch. Ohne Grafikkarte langsam.
Kompaktes Modell mit breiter Sprachunterstützung.""".splitlines()
assert len(de)==len(original)==31 and original[0].startswith('Accurate in')
mapping=dict(zip(original,de))
descriptions={}
for m in asr:
 d=m['description']
 if d:desc=mapping[d]
 else:
  langs=set(m['languages'])
  base={'ru':'Russisch','en':'Englisch','zh':'Chinesisch','ar':'Arabisch','ko':'Koreanisch','ja':'Japanisch','uk':'Ukrainisch','vi':'Vietnamesisch'}.get(next(iter(langs)),'') if len(langs)==1 else str(len(langs))+' Sprachen'
  assert base
  caps=[label for k,label in [('translate','Übersetzung'),('languageDetection','automatische Spracherkennung'),('streaming','Live-Transkription'),('timestamps','Zeitmarken'),('diarize','Sprecherunterscheidung')] if m['capabilities'].get(k)]
  desc='Diktat für '+base+'.'+(' Unterstützt '+', '.join(caps)+'.' if caps else '')
 descriptions[m['repository']]=desc
assert len(descriptions)==len(asr)==78
Path('src/lib/utils/ttnModels.json').write_text(json.dumps(descriptions,ensure_ascii=False),encoding='utf-8')
edit('src/lib/utils/modelTranslation.ts','import type { TFunction }','import ttnModels from "./ttnModels.json";\nimport i18n from "@/i18n";\nimport type { TFunction }')
edit('src/lib/utils/modelTranslation.ts','  const translationKey = `onboarding.models.${model.id}.description`;', '''  if(i18n.language.startsWith("de")){
    const repo=model.id.split("/").slice(0,2).join("/");
    const text=(ttnModels as Record<string,string>)[repo];
    if(text) return text;
    if(model.description.startsWith("From Hugging Face cache")) return "Aus dem lokalen Hugging-Face-Speicher";
  }
  const translationKey = `onboarding.models.${model.id}.description`;''')
edit('src/components/onboarding/screens/Model.tsx','? row.model.description','? (entriesFor([row])[0]?.description ?? row.model.description)')
note="""## Dateien transkribieren

Öffne den Verlauf und wähle **Datei transkribieren**. Du kannst auch direkt eine Datei ins Fenster ziehen.

## Sprachen und Modellauswahl

Unter **Allgemein → Bevorzugte Sprachen** kannst du deine Sprachen festlegen. Die Modellauswahl bewertet die Genauigkeit für jede Sprache mit A bis F. Neben der Empfehlung findest du eine schnellere und eine genauere Alternative.

## Automatische Spracherkennung

Die Option **Automatisch** funktioniert mit allen Transkriptionsmodellen. Falls das gewählte Modell die Sprache nicht selbst erkennt, kannst du dafür ein kleines Zusatzmodell herunterladen. Eine experimentelle Einstellung begrenzt die Erkennung auf deine bevorzugten Sprachen.

## Umstieg von ONNX

ONNX-Modelle werden nicht mehr unterstützt. Die Modellauswahl hilft dir beim Wechsel. Bei Problemen erreichst du das ursprüngliche Handy-Projekt über [GitHub](https://github.com/cjpais/Handy/issues/new/choose) oder per [E-Mail](mailto:contact@handy.computer).

## Weitere Änderungen

- **Stabilität** – Die Transkription läuft in einem eigenen Prozess. Bei Problemen mit der Grafikkarte wird es erneut mit dem Prozessor versucht.
- **Fehlermeldungen** erscheinen direkt in der Einblendung und im Programm.
- **Sprachauswahl** über das Symbol im Infobereich.
- **Lange Aufnahmen** werden standardmäßig in Abschnitte aufgeteilt. Die Funktion lässt sich unter „Erweitert“ deaktivieren.
- **Einrichtung** mit vereinfachter Auswahl lokaler Modelle.
- **Eigene Begriffe** stehen jetzt auch Qwen3 ASR, Granite und weiteren Modellen zur Verfügung.
- **AirPods unter macOS** – Ein experimenteller Modus vermeidet stumme Aufnahmen bei gleichzeitiger Audiowiedergabe auf dem iPhone.
- Verbesserte Bedienung der Einstellungen mit Tastatur und Screenreader.
"""
edit('src/components/whats-new/WhatsNewModal.tsx','const { t } = useTranslation();','const { t, i18n } = useTranslation();')
edit('src/components/whats-new/WhatsNewModal.tsx','markdown={note.markdown}', 'markdown={i18n.language.startsWith("de") && note.version === "0.10.0" ? '+json.dumps(note,ensure_ascii=False)+' : note.markdown}')
edit('src-tauri/src/lib.rs','.title("Handy")','.title("TTN Diktat")')
about='src/components/settings/about/AboutSettings.tsx'
edit(about,'const { t } = useTranslation();','const { t, i18n } = useTranslation();\n  const de=i18n.language.startsWith("de");')
edit(about,'<SettingsGroup title={t("settings.about.title")}>','''<div className="p-4 rounded-lg border border-mid-gray/20">
        <h2 className="font-semibold">TTN Diktat</h2>
        <p className="text-sm">{de ? "Anpassung auf Basis von Handy. Spenden gehen an das ursprüngliche Handy-Projekt." : "Adaptation based on Handy. Donations go to the original Handy project."}</p>
      </div>
      <SettingsGroup title={t("settings.about.title")}>''')
edit('src-tauri/src/lib.rs','#[cfg_attr(mobile, tauri::mobile_entry_point)]','''#[tauri::command]
#[specta::specta]
fn ttn_update(app: tauri::AppHandle, action: String) -> Result<(), String> {
    if !matches!(action.as_str(), "U" | "A" | "R") { return Err("Invalid option".into()); }
    let dir = crate::portable::app_data_dir(&app).map_err(|e| e.to_string())?;
    std::fs::write(dir.join("ttn-update.cmd.txt"), action).map_err(|e| e.to_string())
}

#[cfg_attr(mobile, tauri::mobile_entry_point)]''')
edit('src-tauri/src/lib.rs','.commands(collect_commands![','.commands(collect_commands![\n            ttn_update,')
edit(about,'import React,','import { invoke } from "@tauri-apps/api/core";\nimport React,')
edit(about,'<h2 className="font-semibold">TTN Diktat</h2>','''<h2 className="font-semibold">TTN Diktat</h2>
        <div className="flex flex-wrap gap-2 my-3">
          {[[ "U", de?"Auf Updates prüfen":"Check for updates" ],["A", de?"Automatische Prüfung":"Automatic checks"],["R",de?"Modelle wiederherstellen":"Restore models"]].map(([action,label])=>
            <button type="button" className="rounded-lg border px-3 py-2 text-sm cursor-pointer" key={action} onClick={()=>void invoke("ttn_update",{action})}>{label}</button>)}
        </div>''')
edit('src-tauri/Cargo.toml','crate-type = ["staticlib", "cdylib", "rlib"]','crate-type = ["rlib"]')
# Keep the upstream version for compatibility checks only.
import re,struct,zlib
p=Path("src-tauri/tauri.conf.json")
j=json.loads(p.read_text(encoding="utf-8"))
j['productName']='TTN Diktat'
j['identifier']='de.starbase64.ttndiktat'
del j['bundle']['windows']['signCommand']
p.write_text(json.dumps(j,indent=2),encoding='utf-8')
edit("index.html","<title>handy</title>","<title>TTN Diktat</title>")
edit("src-tauri/src/tray.rs",'format!("Handy v{}", env!("CARGO_PKG_VERSION"))','format!("TTN Diktat {}", crate::ttn_version())')
edit("src-tauri/src/tray.rs","Handy v{} (Dev)","TTN Diktat (Dev) {}")
edit("src/components/Sidebar.tsx",'import HandyHand from "./icons/HandyHand";','import { Mic as HandyHand } from "lucide-react";')
Path('src/components/icons/HandyTextLogo.tsx').write_text('''export default function TTNWordmark({width,height,className}:{width?:number;height?:number;className?:string}) {
 return <svg viewBox="0 0 152 46" width={width||152} height={height} className={className} aria-label="TTN Diktat">
 <rect x="1" y="5" width="36" height="36" rx="10" fill="#087E80"/>
 <path stroke="white" strokeWidth="3" strokeLinecap="round" d="M9 21v4m5-9v14m5-18v22m5-16v10m5-8v6"/>
 <text x="44" y="30" fill="currentColor" fontFamily="Segoe UI, sans-serif" fontSize="21" fontWeight="700">TTN Diktat</text>
 </svg>
}''',encoding='utf-8')
for loc in ('de','en'):
 p=Path('src/i18n/locales/'+loc+'/translation.json')
 content=p.read_text(encoding='utf-8')
 j=json.loads(re.sub(r'\bHandy\b','TTN Diktat',content))
 j['whatsNew']['title']='Neu in TTN Diktat {{version}}' if loc=='de' else 'New in TTN Diktat {{version}}'
 a=j['settings']['about']
 a['supportDevelopment']=json.loads(content)['settings']['about']['supportDevelopment']
 a['sourceCode']['title']='Handy-Quellcode' if loc=='de' else 'Handy source code'
 a['sourceCode']['description']='Originalprojekt von CJ Pais' if loc=='de' else 'Original project by CJ Pais'
 p.write_text(json.dumps(j,ensure_ascii=False,indent=2),encoding='utf-8')
edit('src/components/settings/AppLanguageSelector.tsx','SUPPORTED_LANGUAGES.map','SUPPORTED_LANGUAGES.filter(lang=>["de","en"].includes(lang.code)).map')
edit(about,'import { invoke }','import { WhatsNewModal } from "../../whats-new/WhatsNewModal";\nimport { findLatestReleaseNote } from "../../whats-new/releaseNotes";\nimport { invoke }')
edit(about,'const de=i18n.language.startsWith("de");','const de=i18n.language.startsWith("de");\n  const [news, setNews]=useState(false);\n  const latest=findLatestReleaseNote();')
edit(about,'<ShowWhatsNewOnUpdate', '''{latest && <><button type="button" className="text-sm cursor-pointer underline" onClick={()=>setNews(true)}>{de?"Was ist neu?":"What's new?"}</button><WhatsNewModal open={news} onDismiss={()=>setNews(false)} note={latest}/></>}
        <ShowWhatsNewOnUpdate''')
edit(about,'v{version}','{version || "—"}')
edit('src/components/whats-new/WhatsNewModal.tsx','? "## Dateien', '? "## TTN Diktat\\n\\nUnter **KI-Assistent** kannst du die Korrekturstufe für Diktat und Übersetzung getrennt einstellen. Sage zum Beispiel „Befehl, Korrektur Stufe zwei“. Windows nutzt rechte Strg und AltGr, der Mac ⌥ Leertaste und ⇧ ⌥ Leertaste. Auf dem Mac bitte Qwen im KI-Assistenten laden.\\n\\n## Dateien')
p=Path('src/content/release-notes/0.10.0.md')
p.write_text("""## TTN Diktat

Set dictation and translation levels separately in **AI assistant**. Try “Command, correction level two”. Hold right Ctrl or right Alt on Windows, ⌥ Space or ⇧ ⌥ Space on Mac. On Mac download Qwen in AI assistant.

"""+re.sub(r'!\[.*?\]\(.*?\)','',p.read_text(encoding='utf-8')).replace('Handy','TTN Diktat'),encoding='utf-8')
# Draw a separate status glyph at each native icon size.
def png(n,color):
 def chunk(tag,data):
  return struct.pack('>I',len(data))+tag+data+struct.pack('>I',zlib.crc32(tag+data)&0xffffffff)
 raw=bytearray()
 for y in range(n):
  raw.append(0)
  for x in range(n):
   u,v=abs((x+.5)/n-.5),abs((y+.5)/n-.5)
   inside=max(u-.25,0)**2+max(v-.25,0)**2<=.24**2
   line=any(abs(u-pos)<.047 and v<height for pos,height in [(0,.33),(.15,.23),(.3,.11)])
   raw.extend((255,255,255,255) if line else (*color,255) if inside else (0,0,0,0))
 return b'\x89PNG\r\n\x1a\n'+chunk(b'IHDR',struct.pack('>IIBBBBB',n,n,8,6,0,0,0))+chunk(b'IDAT',zlib.compress(raw))+chunk(b'IEND',b'')
idle=(8,126,128)
for p in Path("src-tauri/resources").glob("*.png"):
 color=(200,40,58) if 'recording' in p.name else (47,83,195) if 'transcribing' in p.name else (201,101,12) if 'warning' in p.name else idle
 p.write_bytes(png(64,color))
for f,n in [('icon',256),('32x32',32),('128x128',128),('128x128@2x',256)]:Path('src-tauri/icons/'+f+'.png').write_bytes(png(n,idle))
sizes=[16,24,32,48,64,128,256]
entries=b'';data=b''
for n in sizes:
 b=png(n,idle)
 entries+=struct.pack('<BBBBHHII',n%256,n%256,0,0,1,32,len(b),6+16*len(sizes)+len(data))
 data+=b
Path('src-tauri/icons/icon.ico').write_bytes(struct.pack('<HHH',0,1,len(sizes))+entries+data)

import shutil
base=Path(__file__).resolve().parent
src=base/'assistant'
rs=Path('src-tauri/src')
(rs/'assistant').mkdir(exist_ok=True)
for path in ('assistant.rs','mac.rs'):
 shutil.copyfile(src/path,rs/('assistant.rs' if path=='assistant.rs' else 'assistant/mac.rs'))
shutil.copyfile(base/'updates/models.json',rs/'assistant/models.json')
Path('src/assistant').mkdir(exist_ok=True)
for path in ('index.html','Assistant.tsx'):
 shutil.copyfile(src/path,Path('src/assistant')/path)
edit('vite.config.ts','overlay: resolve(__dirname, "src/overlay/index.html"),','''assistant: resolve(__dirname, "src/assistant/index.html"),
        overlay: resolve(__dirname, "src/overlay/index.html"),''')
Path('src-tauri/capabilities/feedback.json').write_text(json.dumps(dict(identifier='ttn-feedback',windows=['ttn_feedback'],permissions=['core:default'])))
lib=rs/'lib.rs'
edit(lib,'mod actions;','mod actions;\nmod assistant;')
edit(lib,'            ttn_update,','            ttn_update,\n            assistant::ttn_control,')
edit(lib,'            Ok(())\n        })\n        .on_window_event','            assistant::init(&app_handle)?;\n            Ok(())\n        })\n        .on_window_event')
edit(lib,'app.run(|app, event| match &event {','app.run(|app, event| match &event {\n        tauri::RunEvent::Exit => assistant::stop(),')
edit(lib,'    if !matches!(action.as_str(), "U"', '''    #[cfg(target_os="macos")]
    if action=="U" {
        return std::process::Command::new("/usr/bin/open").arg("https://github.com/starbase64/TTN-Diktat/releases/latest").spawn().map(|_|()).map_err(|e|e.to_string());
    }
    if !matches!(action.as_str(), "U"''')
edit(rs/'actions.rs','process_transcription_output(&ah, &transcription, post_process),','crate::assistant::edit(&ah, &transcription, post_process),')
edit(rs/'actions.rs','let Some(processed) = complete_unless_cancelled(\n                                crate::assistant::edit','let Some(Some(processed)) = complete_unless_cancelled(\n                                crate::assistant::edit')
edit(rs/'actions.rs','debug!("Transcription operation cancelled during output handling");','let _ = std::fs::remove_file(&wav_path_for_verify);')
for old,new in [
 ('shortcut_activation: ShortcutActivation::default(),','shortcut_activation: ShortcutActivation::PushToTalk,'),
 ('selected_language: "auto".to_string(),','selected_language: "de".to_string(),'),
 ('history_limit: default_history_limit(),','history_limit: 0,'),
 ('post_process_enabled: default_post_process_enabled(),','post_process_enabled: true,'),
 ('app_language: default_app_language(),','app_language: (if default_app_language().starts_with("de") {"de"} else {"en"}).to_string(),'),
 ('update_checks_enabled: default_update_checks_enabled(),','update_checks_enabled: false,')]:
 edit(rs/'settings.rs',old,new)
edit(rs/'autostart.rs','    let manager = app.autolaunch();','''    #[cfg(windows)]
    if let Some(exe)=std::env::var_os("TTN_LAUNCHER") {
        use std::os::windows::process::CommandExt;
        let mut cmd=std::process::Command::new("reg.exe");
        cmd.creation_flags(0x08000000).args([if enabled{"add"}else{"delete"},r"HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\Run","/v","TTN Diktat","/f"]);
        if enabled{cmd.arg("/d").arg(format!(r#""{}""#,std::path::PathBuf::from(exe).display()));}
        let _=cmd.output();
        return;
    }
    let manager = app.autolaunch();''')
edit('src/components/Sidebar.tsx','import React','import Assistant from "../assistant/Assistant";\nimport React')
edit('src/components/Sidebar.tsx','  history: {','''  assistant: {
    labelKey:"sidebar.assistant",icon:Sparkles,component:Assistant,enabled:()=>true,
  },
  history: {''')
for loc in ('de','en'):
 p=Path('src/i18n/locales/'+loc+'/translation.json')
 j=json.loads(p.read_text(encoding='utf-8'))
 j['sidebar']['assistant']='KI-Assistent' if loc=='de' else 'AI assistant'
 p.write_text(json.dumps(j,ensure_ascii=False,indent=2),encoding='utf-8')
edit(about,'import { invoke }','import { type as osType } from "@tauri-apps/plugin-os";\nimport { invoke }')
edit(about,']].map(([action,label])',']].filter(([a])=>a==="U" || osType()!=="macos").map(([action,label])')
Path('src-tauri/icons/ttn.png').write_bytes(png(1024,idle))

# TTN on Windows owns both hotkeys. AltGr may also generate a Ctrl press.
# Do not let a generic Ctrl shortcut begin a second, plain recording.
edit(rs/'settings.rs','    if ensure_post_process_defaults(&mut settings) {\n        store.set("settings", serde_json::to_value(&settings).unwrap());\n    }\n\n    settings\n}', '''    #[cfg(windows)]
    {
        settings.translate_to_english = false;
        settings.keyboard_implementation = KeyboardImplementation::None;
    }
    if ensure_post_process_defaults(&mut settings) {
        store.set("settings", serde_json::to_value(&settings).unwrap());
    }

    settings
}''')
general='src/components/settings/general/GeneralSettings.tsx'
edit(general,'const { t } = useTranslation();','const { t, i18n } = useTranslation();\n  const de = i18n.language.startsWith("de");')
edit(general,'        <ShortcutInput shortcutId="transcribe" grouped={true} />','''        {type()==="windows" ? <div className="p-4 space-y-3 text-sm">
          <div className="flex justify-between"><span>{de?"Diktat in der gesprochenen Sprache":"Dictate in the spoken language"}</span><b>{de?"Rechte Strg-Taste halten":"Hold right Ctrl"}</b></div>
          <div className="flex justify-between"><span>{de?"Übersetzen":"Translate"}</span><b>{de?"AltGr halten":"Hold right Alt"}</b></div>
          <div className="flex justify-between"><span>{de?"Abbrechen":"Cancel"}</span><b>Esc</b></div>
          <p className="opacity-80">{de?"Wähle unten die gesprochene Sprache. Die Zielsprache für AltGr stellst du unter KI-Assistent ein.":"Choose the spoken language below. Set the target for right Alt in AI assistant."}</p>
        </div> : <>
        <ShortcutInput shortcutId="transcribe" grouped={true} />''')
edit(general,'{!isLinux && <ShortcutInput shortcutId="cancel" grouped={true} />}','{!isLinux && <ShortcutInput shortcutId="cancel" grouped={true} />}</>}')
for sub,first,last in [
 ('general/ModelSettingsCard.tsx','{supportsTranslation && (','        <TranslateToEnglish'),
 ('advanced/AdvancedSettings.tsx','<KeyboardImplementationSelector','          <AccelerationSelector'),
 ('post-processing/PostProcessingSettings.tsx','<SettingsGroup title={t("settings.postProcessing.hotkey.title")}>','      <SettingsGroup title={t("settings.postProcessing.api.title")}>')]:
 path=Path('src/components/settings')/sub
 code=path.read_text(encoding="utf-8")
 i=code.index(first)
 j=code.index(last,i)
 if sub.startswith('general'):
  code=code.replace('const supportsTranslation = currentModelInfo?.supports_translation ?? false;', 'const supportsTranslation = windowsPlatform() !== "windows" && !!currentModelInfo?.supports_translation;')
 else:
  code=code[:i]+'{windowsPlatform() !== "windows" && ('+code[i:j].strip()+')}\n'+code[j:]
 path.write_text('import {type as windowsPlatform} from "@tauri-apps/plugin-os";\n'+code,encoding='utf-8')

# The Windows launcher and the embedded engine have independent release cycles.
# Only use the installed launcher's version, never a network or Handy version.
mac_version=re.search(r"CFBundleShortVersionString='(\d+\.\d+\.\d+)'",(base/'mac-package.sh').read_text(encoding="utf-8")).group(1)
edit(lib,'fn ttn_update(app:', '''fn ttn_version() -> String {
    #[cfg(target_os = "macos")]
    { return "@MAC_VERSION@".to_string(); }
    #[cfg(not(target_os = "macos"))]
    {
        let v = std::env::var("TTN_APP_VERSION").unwrap_or_default();
        if v.split('.').count() == 3 && v.split('.').all(|part| !part.is_empty() && part.bytes().all(|b| b.is_ascii_digit())) {
            v
        } else {
            String::new()
        }
    }
}

#[tauri::command]
#[specta::specta]
fn ttn_update(app:'''.replace('@MAC_VERSION@',mac_version))
edit(lib,'            ttn_update,','            ttn_version,\n            ttn_update,')
edit(about,'import { getVersion } from "@tauri-apps/api/app";','')
edit(about,'await getVersion()', 'await invoke<string>("ttn_version")')
edit(about,'setVersion("0.1.2")','setVersion("")')
modal='src/components/whats-new/WhatsNewModal.tsx'
edit(modal,'import React from "react";','import React from "react";\nimport { invoke } from "@tauri-apps/api/core";')
edit(modal,'const { t, i18n } = useTranslation();','''const { t, i18n } = useTranslation();
  const [ttnVersion, setTtnVersion] = React.useState("");
  React.useEffect(() => {
    if (open) void invoke<string>("ttn_version").then(setTtnVersion).catch(() => setTtnVersion(""));
  }, [open]);''')
edit(modal,'{ version: note.version }','{ version: ttnVersion }')
