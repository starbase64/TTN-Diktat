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
        <p className="text-sm">{de ? "Private Anpassung auf Basis von Handy. Spenden gehen an das ursprüngliche Handy-Projekt." : "Private adaptation based on Handy. Donations go to the original Handy project."}</p>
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
