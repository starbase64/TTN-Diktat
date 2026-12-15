import {useEffect,useState} from "react"
import {useTranslation} from "react-i18next"
import {invoke} from "@tauri-apps/api/core"
import {listen} from "@tauri-apps/api/event"

type Options={normal:number,translation:number,word:string,target:string,feedback:string,position:string,exact:boolean,fillers:boolean,slips:boolean,compare:boolean,rules:string,instructions:string}
type Info={options:Options,mac:boolean,status:string,last:[string,string]|null}
async function call(action:string,data=""):Promise<Info>{
 return JSON.parse(await invoke<string>("ttn_control",{action,data}))
}
export default function Assistant(){
 const de=useTranslation().i18n.language.startsWith("de")
 const t=(a:string,b:string)=>de?a:b
 const [state,set]=useState<Info>()
 const [draft,change]=useState<Options>()
 const [message,note]=useState("")
 useEffect(()=>{
 const refresh=()=>call("read").then(set).catch(e=>note(String(e)))
 void refresh()
 const stop=listen("ttn-changed",refresh)
 return ()=>{void stop.then(f=>f())}
 },[])
 useEffect(()=>{
 if(!state?.mac || !["download","verify","loading"].includes(state.status))return
 const id=setInterval(()=>void call("read").then(set),1500)
 return ()=>clearInterval(id)
 },[state?.status,state?.mac])
 const o=draft??state?.options
 if(!state||!o)return <p>{message||"…"}</p>
 function update(p:Partial<Options>){change({...o!,...p});note("")}
 const levels=de?["Original","Satzzeichen","Behutsam","Grammatik","Flüssig","Professionell"]:["Original","Punctuation","Light","Grammar","Fluent","Professional"]
 const field="border border-current/20 rounded-lg p-2 w-full bg-transparent"
 const action="rounded-lg px-4 py-2 cursor-pointer text-white bg-[#087e80]"
 const statuses:Record<string,string>={download:t("Download läuft…","Downloading…"),loading:t("KI startet…","Starting AI…"),verify:t("Prüfe Datei…","Verifying…"),error:t("Fehler beim Laden","Could not load"),missing:t("Noch nicht geladen","Not installed")}
 return <div className="space-y-5 text-sm pb-6">
 <h1 className="text-xl font-semibold">{t("KI-Assistent","AI assistant")}</h1>
 <p>{state.mac?t("⌥ Leertaste für Diktat · ⇧ ⌥ Leertaste für Übersetzung","⌥ Space for dictation · ⇧ ⌥ Space for translation"):t("Rechte Strg-Taste für Diktat · AltGr für Übersetzung","Right Ctrl for dictation · Right Alt for translation")}</p>
 {state.mac&&state.status!=="ready"&&<section className="space-y-2 border rounded-xl p-3"><strong>Qwen 2.5 7B · {statuses[state.status]}</strong>
 <p>{t("Für Korrektur und Übersetzung. Ohne Qwen bleibt das Original erhalten.","For editing and translation. Without Qwen, dictation keeps the original.")}</p>
 {["missing","error"].includes(state.status)&&<button className={action} onClick={()=>void call("download").then(set)}>{t("Lokale KI laden","Download local AI")} · 4.7 GB</button>}</section>}
 {(["normal","translation"] as const).map(k=><label key={k} className="block">
 <b>{k==="normal"?t("Diktat","Dictation"):t("Übersetzung","Translation")} · {o[k]} — {levels[o[k]]}</b>
 <input className="w-full accent-[#087e80]" type="range" min="0" max="5" value={o[k]} onChange={e=>update({[k]:Number(e.target.value)})}/>
 <span className="flex justify-between opacity-75"><span>0 · {k==="normal"?levels[0]:t("Wörtlich","Literal")}</span><span>5 · {levels[5]}</span></span></label>)}
 {(["exact","fillers","slips","compare"] as const).map((k,i)=><label className="block" key={k}><input type="checkbox" checked={o[k]} onChange={e=>update({[k]:e.target.checked})}/> {[
 t("Wortwahl bewahren (Stufen 1–2 ohne Wortwechsel im Diktat)","Preserve wording (no word changes on dictation levels 1–2)"),
 t("Füllwörter entfernen","Remove fillers"),t("Versprecher korrigieren","Correct slips"),
 t("Letztes Textpaar im Arbeitsspeicher anzeigen","Show last pair in memory")][i]}</label>)}
 {o.compare&&state.last&&<div className="border rounded-xl p-3 whitespace-pre-wrap break-words"><b>Original</b><p>{state.last[0]}</p><b>{t("Ergebnis","Result")}</b><p>{state.last[1]}</p></div>}
 <div className="grid grid-cols-2 gap-3">
 <label>{t("Codewort","Wake word")}<input className={field} value={o.word} onChange={e=>update({word:e.target.value})}/></label>
 {(["target","feedback","position"] as const).map((k,i)=><label key={k}>{[t("Zielsprache","Target language"),t("Rückmeldung","Feedback"),t("Position","Position")][i]}
 <select style={{colorScheme:"light dark"}} className={field} value={o[k]} onChange={e=>update({[k]:e.target.value})}>
 {Object.entries([{English:"Englisch",French:"Französisch",Spanish:"Spanisch",Italian:"Italienisch",German:"Deutsch",Dutch:"Niederländisch"},{visual:"Anzeige",audio:"Sprache",both:"Beides"},{bottom:"Unten",top:"Oben"}][i]).map(([v,label])=><option key={v} value={v}>{de?label:v}</option>)}</select></label>)}
 </div>
 <p>{o.word}, {t("reduziere die Textkorrektur auf Stufe zwei.","set correction to level two.")}<br/>{o.word}, {t("rückgängig.","undo.")}</p>
 <label className="block">{t("Geschützte Begriffe oder Schreibweisen, eine pro Zeile","Protected words or replacements, one per line")}<textarea rows={3} className={field} placeholder={"diktieren\nMarstek = MARSTEK"} value={o.rules} onChange={e=>update({rules:e.target.value})}/></label>
 <label className="block">{t("Eigene Hinweise für die KI","Custom editing instructions")}<textarea rows={2} className={field} value={o.instructions} onChange={e=>update({instructions:e.target.value})}/></label>
 <div className="sticky bottom-0 flex gap-3 items-center"><button className={action} onClick={()=>void call("save",JSON.stringify(o)).then(r=>{set(r);change(undefined);note(t("Gespeichert","Saved"))}).catch(e=>note(String(e)))}>{t("Speichern","Save")}</button><span role="status">{message}</span></div>
 </div>
}
