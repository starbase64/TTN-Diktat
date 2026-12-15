"""Run the actual Rust command router against an isolated profile and fake UI."""
from pathlib import Path
import tempfile,subprocess
root=Path(__file__).resolve().parents[1]
src=(root/'assistant/assistant.rs').read_text()
def section(start,end):
 return src[src.index(start):src.index(end)]
with tempfile.TemporaryDirectory() as work:
 p=Path(work)
 (p/'Cargo.toml').write_text('''[package]
name="voice_tests"
version="0.1.0"
edition="2021"
[dependencies]
regex="1"
tokio={version="1",features=["rt","macros","time","net"]}
reqwest={version="0.12",default-features=false,features=["json"]}
serde={version="1",features=["derive"]}
serde_json="1"
''')
 (p/'src').mkdir()
 (p/'src/main.rs').write_text('''
use std::{fs,path::PathBuf,sync::Mutex};
use regex::Regex;
use std::{time::Duration,sync::OnceLock};
use serde_json::{json,Value};
static ENDPOINT:OnceLock<(String,String)>=OnceLock::new();
#[allow(dead_code)]
pub struct ProcessedTranscription{final_text:String,post_processed_text:Option<String>,post_process_prompt:Option<String>,post_process_failed:bool}
use serde::{Deserialize,Serialize};
#[derive(Clone)]
pub struct AppHandle;
fn dir(_: &AppHandle)->PathBuf{PathBuf::from(".")}
fn de(_: &AppHandle)->bool{true}
fn notify(_: &AppHandle,text:&str,kind:&str){println!("{kind} {text}");}
fn show_main_window(_: &AppHandle){panic!("unexpected settings")}
fn ttn_update(_:AppHandle,_:String)->Result<(),()>{panic!("unexpected update")}
mod shortcut{pub fn change_autostart_setting(_:super::AppHandle,_:bool){panic!("unexpected autostart")}}
impl AppHandle {fn emit(&self,_:&str,_:()){}}
'''+section('#[derive(Clone,Serialize','static SEQ')+section('fn read(','fn de(')+section('fn save(','fn speak(')+section('fn question(','fn notify(')+section('fn normalized(','#[tauri::command]')+'''
#[tokio::main(flavor="current_thread")]
async fn main(){
 let a=&AppHandle;
 if let Ok(url)=std::env::var("TTN_TEST_SERVER"){
 assert!(url.starts_with("http://127.0.0.1:"));
 ENDPOINT.set((url,std::env::var("TTN_TEST_KEY").unwrap())).unwrap();
 for sentence in ["Ich diktiere gerade eine Nachricht.","Guten Morgen, ich komme heute etwas später.","Kannst du mir morgen die Fotos schicken?"]{
 for alt in [true,false,true]{
 let result=edit(a,sentence,alt).await.unwrap().final_text;
 println!("{} | {} → {}",if alt{"AltGr"}else{"Ctrl"},sentence,result);
 if alt{assert_ne!(normalized(&result),normalized(sentence));}else{assert_eq!(normalized(&result),normalized(sentence));}
 }
 }
 let sample="Ich diktiere gerade eine Nachricht.";
 for n in 0..=5{
 let mut options=read(a);
 options.translation=n;
 save(a,&options).unwrap();
 let out=edit(a,sample,true).await.unwrap().final_text;
 println!("Translation level {n} → {out}");
 assert!(out.to_lowercase().contains("message"));
 }
 return;
 }
 let cmd=|s|process(a,s,false,false);
 assert!(!cmd("Ich diktiere einen Befehl."));
 assert!(!cmd("Befehlshaber"));
 assert!(cmd("Befehl, starte einen beliebigen Prozess"));
 assert_eq!(read(a).normal,2);
 assert!(cmd("BEFEHL: Korrektur Stufe fünf!"));
 assert_eq!(read(a).normal,5);
 assert!(cmd("Befehl, reduziere die Textkorrektur auf Stufe zwei."));
 assert_eq!(read(a).normal,2);
 assert!(cmd("Befehl, korrigiere meine Texte weniger."));
 assert_eq!(*QUESTION.lock().unwrap(),Some(false));
 assert!(cmd("Auf 1."));
 assert_eq!(read(a).normal,1);
 assert!(cmd("Befehl, rückgängig"));
 assert_eq!(read(a).normal,2);
 assert!(cmd("Befehl, Übersetzung Stufe null."));
 assert_eq!(read(a).translation,0);
 assert_eq!(read(a).normal,2);
 assert!(cmd("Befehl, Übersetzung auf Französisch."));
 assert_eq!(read(a).target,"French");
 assert!(cmd("Befehl, ersetze diktieren niemals durch einreden."));
 assert!(cmd("Befehl, wenn ich Marstek sage, dann schreibe das immer M A R S T E K."));
 let (text,terms)=vocabulary(&read(a),"Marstek diktieren");
 assert_eq!(text,"MARSTEK diktieren");
 assert_eq!(terms.len(),2);
 assert!(cmd("Befehl, Korrektur Stufe neun"));
 assert!(cmd("abbrechen"));
 assert!(!cmd("auf zwei"));
 assert!(cmd("Command, correction level four"));
 assert_eq!(read(a).normal,4);
 let mut o=read(a);o.word="Computer".into();save(a,&o).unwrap();
 assert!(cmd("Computer, Stufe drei"));
 assert_eq!(read(a).normal,3);
 assert!(!cmd("Befehl, Stufe zwei"));
 assert!(edit(a,"Computer, Stufe null",false).await.is_none());
 assert_eq!(edit(a,"Marstek sagt Hallo",false).await.unwrap().final_text,"Marstek sagt Hallo");
 assert!(edit(a,"Kein Server",true).await.is_none());
 let socket=std::net::TcpListener::bind("127.0.0.1:0").unwrap();
 ENDPOINT.set((format!("http://{}",socket.local_addr().unwrap()),"test".into())).unwrap();
 let mock=std::thread::spawn(move||{
 use std::io::{BufRead,Read,Write};
 for answer in ["Ich rede es ein.","Ich diktiere.","Bonjour.","I am dictating.","Ich diktiere.","I am dictating."]{
 let (mut stream,_)=socket.accept().unwrap();
 let mut reader=std::io::BufReader::new(&stream);
 let mut len=0;
 let mut auth=false;
 loop{
 let mut line=String::new();
 assert!(reader.read_line(&mut line).unwrap()>0);
 if line.trim().is_empty(){break}
 if line.to_ascii_lowercase().starts_with("authorization: bearer test"){auth=true}
 if let Some(n)=line.strip_prefix("content-length: "){len=n.trim().parse::<usize>().unwrap()}
 }
 assert!(auth);
 let mut buf=vec![0;len];reader.read_exact(&mut buf).unwrap();
 let input:Value=serde_json::from_slice(&buf).unwrap();
 let prompt=input["messages"][0]["content"].as_str().unwrap();
 if answer=="I am dictating."{
 assert!(prompt.contains("Output ONLY the English translation"));
 assert!(!prompt.contains("Keep original wording"));
 assert!(!prompt.contains("recognition errors only"));
 }else if answer!="Bonjour."{assert!(prompt.contains("Never translate"))}
 if answer=="Bonjour."{assert!(input["messages"][0]["content"].as_str().unwrap().contains("French"))}
 let data=json!({"choices":[{"finish_reason":"stop","message":{"content":answer}}]}).to_string();
 write!(stream,"HTTP/1.1 200 OK\\r\\nContent-Length: {}\\r\\nConnection: close\\r\\n\\r\\n{}",data.len(),data).unwrap();
 }
 });
 assert!(cmd("Computer, Stufe zwei"));
 assert_eq!(edit(a,"Ich diktiere",false).await.unwrap().final_text,"Ich diktiere");
 assert_eq!(edit(a,"ich diktiere",false).await.unwrap().final_text,"Ich diktiere.");
 assert_eq!(edit(a,"Hallo",true).await.unwrap().final_text,"Bonjour.");
 let mut settings=read(a);
 settings.target="English".into();
 settings.translation=2;
 settings.exact=true;
 save(a,&settings).unwrap();
 for (alt,result) in [(true,"I am dictating."),(false,"Ich diktiere."),(true,"I am dictating.")]{
 assert_eq!(edit(a,"Ich diktiere.",alt).await.unwrap().final_text,result);
 }
 mock.join().unwrap();
 println!("Command routing, raw mode, offline failure, wording guard and translation OK.");
}
''')
 subprocess.run(['cargo','run','--quiet'],cwd=p,check=True)
