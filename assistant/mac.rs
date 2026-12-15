use super::*;
use std::process::{Child,Command,Stdio};
use std::io::Read;
use sha2::{Sha256,Digest};
static SERVER:Mutex<Option<Child>>=Mutex::new(None);
static STATUS:Mutex<String>=Mutex::new(String::new());
pub fn status()->String{STATUS.lock().unwrap().clone()}
pub fn stop(){if let Some(mut c)=SERVER.lock().unwrap().take(){let _=c.kill();let _=c.wait();}}
fn state(s:&str){*STATUS.lock().unwrap()=s.into();}
fn launch(path:PathBuf,download:bool)->Option<()>{
 let spec:Value=serde_json::from_str(include_str!("models.json")).ok()?;
 let q=&spec["Models"][1];
 let file=path.join("Qwen.gguf");
 fs::create_dir_all(&path).ok()?;
 if !file.exists(){
 if !download{state("missing");return Some(())}
 let tmp=path.join("Qwen.part");
 state("download");
 if !Command::new("/usr/bin/curl").args(["--fail","--location","--proto","=https","--proto-redir","=https","--retry","2","--continue-at","-","--output"]).arg(&tmp).arg(q["URL"].as_str()?).status().ok()?.success(){return None}
 state("verify");
 let mut hash=Sha256::new();
 std::io::copy(&mut fs::File::open(&tmp).ok()?,&mut hash).ok()?;
 if format!("{:x}",hash.finalize())!=q["SHA256"].as_str()?{let _=fs::remove_file(tmp);return None}
 fs::rename(tmp,&file).ok()?;
 }
 state("loading");
 let server=std::env::current_exe().ok()?.with_file_name("llama-server");
 let mut bytes=[0u8;32];
 fs::File::open("/dev/urandom").ok()?.read_exact(&mut bytes).ok()?;
 let key=format!("{:x}",Sha256::digest(bytes));
 let port=std::net::TcpListener::bind("127.0.0.1:0").ok()?.local_addr().ok()?.port().to_string();
 let url=format!("http://127.0.0.1:{port}");
 let mut child=Command::new(server).arg("-m").arg(file).args(["--host","127.0.0.1","--port",&port,"--api-key",&key,"--alias","ttn","-ngl","99","-c","8192","-np","1","--no-webui"]).stdout(Stdio::null()).stderr(Stdio::null()).spawn().ok()?;
 for _ in 0..180 {
 if child.try_wait().ok()?.is_some(){return None}
 std::thread::sleep(Duration::from_millis(500));
 if Command::new("/usr/bin/curl").args(["--noproxy","*","-fs","--max-time","1","-H",&format!("Authorization: Bearer {key}"),&format!("{url}/v1/models")]).stdout(Stdio::null()).status().is_ok_and(|s|s.success()){
 *SERVER.lock().unwrap()=Some(child);
 let _=ENDPOINT.set((url,key));state("ready");return Some(())
 }
 }
 let _=child.kill();let _=child.wait();None
}
pub fn start(a:&AppHandle,download:bool){
 let mut s=STATUS.lock().unwrap();
 if !matches!(s.as_str(),""|"missing"|"error"){return}
 *s="loading".into();
 let p=dir(a);
 std::thread::spawn(move||{if launch(p,download).is_none(){state("error")}});
}
#[link(name="CoreGraphics",kind="framework")]
extern "C"{fn CGEventSourceKeyState(state:i32,key:u16)->bool;}
pub fn escape(a:AppHandle){
 std::thread::spawn(move||loop{
 std::thread::sleep(Duration::from_millis(80));
 let asked=QUESTION.lock().unwrap().is_some();
 if asked && unsafe{CGEventSourceKeyState(0,53)}{process(&a,"cancel",false,true);}
 });
}
