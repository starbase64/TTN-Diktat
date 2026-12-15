package main

import (
	"os"
	"syscall"
	"unsafe"
)

// Win64 JOBOBJECT_EXTENDED_LIMIT_INFORMATION. Use the actual DWORD at
// offset 16 instead of writing into PerProcessUserTimeLimit.
type extendedLimits struct {
	ProcessTime, JobTime int64
	LimitFlags           uint32
	_                    [124]byte
}

func job() {
	h, _, e := kernel.NewProc("CreateJobObjectW").Call(0, 0)
	if h == 0 {
		panic(e)
	}
	info := extendedLimits{LimitFlags: 0x2000} // JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	ok, _, e := kernel.NewProc("SetInformationJobObject").Call(h, 9, uintptr(unsafe.Pointer(&info)), unsafe.Sizeof(info))
	if ok == 0 {
		panic(e)
	}
	ok, _, e = kernel.NewProc("AssignProcessToJobObject").Call(h, ^uintptr(0))
	if ok == 0 {
		panic(e)
	}
	// Only this launcher owns the non-inheritable handle. Windows closes it
	// on exit, including a forced termination. Do not close it while running.
}

// Also serialize launchers in different desktop sessions sharing the install.
func lockServer() {
	_, err := syscall.CreateFile(ptr(join(root, "server.lock")), syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	check(err == nil, tr("KI-Start gesperrt. Bitte TTN Diktat in anderen Sitzungen schließen.", "AI startup locked. Quit TTN Diktat in other sessions."))
}

const cleanLegacy = `
$ErrorActionPreference='Stop'
$root=Join-Path $env:LOCALAPPDATA 'TTN-Diktat'
$exe=Join-Path $root 'KI\llama-server.exe'
$model=Join-Path $root 'Qwen.gguf'
foreach($w in Get-CimInstance Win32_Process -Filter "Name='llama-server.exe'"){
 if($w.ExecutablePath -ne $exe){continue}
 $p=Get-Process -Id $w.ProcessId -ErrorAction SilentlyContinue
 if(!$p){continue}
 # Keep a process handle to prevent PID reuse during verification.
 $null=$p.Handle
 if($p.Path -ne $exe -or [math]::Abs(($p.StartTime-$w.CreationDate).TotalMilliseconds) -gt 10){throw 'identity'}
 $parent=Get-Process -Id $w.ParentProcessId -ErrorAction SilentlyContinue
 if($parent -and (!$parent.StartTime -or $parent.StartTime -le $p.StartTime)){throw 'parent'}
 $line=$w.CommandLine
 if(!$line -or $line -notmatch (' -m "?'+[regex]::Escape($model)+'"? --host 127\.0\.0\.1 --port [0-9]+ --api-key [a-f0-9]{48} --alias ttn ')){throw 'ownership'}
 if(!$p.HasExited){$p.Kill();if(!$p.WaitForExit(5000)){throw 'timeout'}}
}
`

func cleanupLegacy() {
	cmd := hidden(join(sys, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", cleanLegacy)
	check(cmd.Run() == nil, tr("KI-Prozess nicht eindeutig zuordenbar oder Windows-Prozessprüfung fehlgeschlagen. Kein weiterer KI-Server gestartet. Bitte TTN Diktat schließen und Windows neu starten, falls nötig.", "Could not verify the existing AI process or Windows process check failed. No additional server started. Quit TTN Diktat and restart Windows if necessary."))
}

func powerDialog() {
	cmd := hidden(join(sys, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-STA", "-Command", powerForm)
	cmd.Env = append(os.Environ(), "TTN_MENU_LANG="+language, "TTN_MENU_VERSION="+version)
	must(cmd.Run())
}

const powerForm = `
$ErrorActionPreference='Stop'
Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing
[Windows.Forms.Application]::EnableVisualStyles()
$de=$env:TTN_MENU_LANG -eq 'de'
$dir=Join-Path $env:LOCALAPPDATA 'TTN-Diktat'
$file=Join-Path $dir 'idle-minutes.txt'
$form=New-Object Windows.Forms.Form
$form.Text='TTN Diktat '+$env:TTN_MENU_VERSION+' | Qwen'
$form.StartPosition='CenterScreen'
$form.FormBorderStyle='FixedDialog'
$form.MaximizeBox=$false
$form.MinimizeBox=$false
$form.Font=New-Object Drawing.Font('Segoe UI',10)
$form.ClientSize=New-Object Drawing.Size(450,255)
function AddField($type,$x,$y,$w,$h,$text){
 $ctrl=New-Object ("Windows.Forms."+$type)
 $ctrl.SetBounds($x,$y,$w,$h)
 $ctrl.Text=$text
 $form.Controls.Add($ctrl)
 return $ctrl
}
$status=AddField Label 20 17 410 42 ''
$label=AddField Label 20 62 410 24 $(if($de){'Qwen bei Inaktivität entladen nach'}else{'Unload Qwen when idle for'})
$box=AddField ComboBox 20 89 410 30 ''
$box.DropDownStyle='DropDownList'
$values=@('1','5','10','15','30','0')
foreach($v in $values){
 $caption=if($v -ne '0'){$v+' min'}elseif($de){'Dauerhaft geladen'}else{'Always loaded'}
 $null=$box.Items.Add($caption)
}
$saved=Get-Content $file -ErrorAction SilentlyContinue
$box.SelectedIndex=if($values -contains $saved){[array]::IndexOf($values,$saved)}else{1}
$hint=AddField Label 20 132 410 64 $(if($de){'Änderungen gelten ab dem nächsten Start. Nach einer Pause kann die erste KI-Anfrage etwas länger dauern.'}else{'Changes apply after restarting TTN Diktat. The first AI request after a pause may take longer.'})
$ok=AddField Button 315 205 115 34 $(if($de){'Speichern'}else{'Save'})
$ok.Add_Click({
 try{[IO.File]::WriteAllText($file,$values[$box.SelectedIndex]);$form.Close()}
 catch{[Windows.Forms.MessageBox]::Show($_.Exception.Message)}
})
$form.AcceptButton=$ok
$timer=New-Object Windows.Forms.Timer
$timer.Interval=2000
$refresh={
 $state='off'
 $r=Get-Content (Join-Path $dir 'qwen-state.txt') -ErrorAction SilentlyContinue
 if($r -match '^([0-9]+) (sleep|loaded|unknown) (-?[0-9]+)$'){
  $s=$Matches[2]
  $parent=Get-Process -Id ([int]$Matches[1]) -ErrorAction SilentlyContinue
  if($parent){$state=$s}
 }
 $status.Text='Qwen · '+$(switch($state){
  'sleep' {if($de){'Entladen'}else{'Unloaded'}}
  'loaded' {if($de){'Geladen'}else{'Loaded'}}
  'unknown' {if($de){'Status wird geprüft'}else{'Checking status'}}
  default {if($de){'Kein aktiver Status'}else{'No active status'}}
 })
}
$timer.Add_Tick($refresh)
& $refresh
$timer.Start()
$null=$form.ShowDialog()
$timer.Dispose()
$form.Dispose()
`
