package tui

import (
 "context"
 "encoding/json"
 "fmt"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "time"

 tea "github.com/charmbracelet/bubbletea"
 "github.com/LordDeveloper/echoguard/internal/config"
 "github.com/LordDeveloper/echoguard/internal/engine"
)

// All noninteractive operations execute without releasing the terminal.
func backgroundCommand(args []string, input string, kind string)tea.Cmd{
 return func()tea.Msg{
  timeout:=2*time.Minute;if len(args)>0&&args[0]=="__update"{timeout=30*time.Minute}
  ctx,cancel:=context.WithTimeout(context.Background(),timeout);defer cancel()
  cmd:=exec.CommandContext(ctx,os.Args[0],args...)
  cmd.Stdin=strings.NewReader(input)
  cmd.Env=append(os.Environ(),"TERM=dumb","NO_COLOR=1")
  b,e:=cmd.CombinedOutput()
  result:=returned{err:e,kind:kind,output:string(b),update:len(args)>0&&args[0]=="__update"}
  if len(args)==4&&args[0]=="tunnel"&&args[1]=="delete"&&args[3]=="--yes"{result.deleted=args[2]}
  return result
 }
}
func (m Model) launch(args []string,input,kind string)(Model,tea.Cmd){
 m.Busy=true;m.Err=""
 return m,backgroundCommand(args,input,kind)
}
func (m Model) openForm(kind string,w wizard)(Model,tea.Cmd){
 w.width,w.height=m.Width,m.Height
 w.values=make([]string,len(w.fields));w.enterStep()
 m.Form=&w;m.FormKind=kind;m.Err=""
 return m,nil
}
func hintIP(remote,iface string)string{
 b,e:=(engine.Exec{}).Run("ip","-j","-4","route","get",remote);if e!=nil{return ""}
 var rs []struct{Dev string `json:"dev"`;Src string `json:"prefsrc"`}
 if json.Unmarshal([]byte(b),&rs)==nil&&len(rs)>0&&rs[0].Dev==iface{return rs[0].Src};return ""
}
func (m Model) activate(args []string)(Model,tea.Cmd){
 if len(args)==0{return m,nil}
 switch args[0]{
 case "__create":return m.launch([]string{"__defaults"},"","defaults")
 case "join":
  return m.openForm("join",newJoinWizard())
 case "__setup-link":return m.launch([]string{"tunnel","join-link",args[1]},"","link")
 case "doctor":return m.launch(args,"","output")
 case "port":
  if len(args)==2&&args[1]=="menu"{
   var tunnels []choice
   for _,s:=range m.States{if _,e:=os.Stat(filepath.Join(m.Dir,s.Name+".yaml"));e==nil{tunnels=append(tunnels,choice{s.Name,s.Name})}}
   if len(tunnels)==0{m.Err="No tunnels configured";return m,nil}
   return m.openForm("port",wizard{title:"Port mapping",fields:[]field{{title:"Select tunnel",choices:tunnels},{title:"Select action",choices:[]choice{{"list","List mappings"},{"add","Add mapping"},{"edit","Edit mapping"},{"remove","Remove mapping"},{"clear","Clear mappings"}}}}})
  }
 case "service":
  if len(args)==2&&args[1]=="menu"{return m.openForm("service",wizard{title:"Service management",fields:[]field{{title:"Select action",choices:[]choice{{"status","Status"},{"start","Start"},{"stop","Stop"},{"restart","Restart"}}}}})}
 case "tunnel":
  if len(args)>=3{
   switch args[1]{
   case "edit":return m,runCommand(args) // external editor needs an actual terminal
   case "diagnose":return m.launch([]string{"__diagnose-json",args[2]},"","diagnostics")
   case "repair-interface":return m.launch(args,"","output")
   case "mss":
    if len(args)==4{return m.launch(args,"","output")}
    c,e:=config.Read(filepath.Join(m.Dir,args[2]+".yaml"));if e!=nil{m.Err=e.Error();return m,nil}
    return m.openForm("mss",newMSSWizard(c))
   case "endpoint":
    if len(args)==4{return m.launch(args,"","output")}
    c,e:=config.Read(filepath.Join(m.Dir,args[2]+".yaml"));if e!=nil{m.Err=e.Error();return m,nil}
    f:=field{title:"Server B public IPv4 (must match both peers)",hint:c.Network.RemoteIP,validate:validIP}
    if c.Role=="server"{f.hint=c.Network.LocalIP;for _,dev:=range interfaceChoices(){for _,ip:=range ipChoices(dev.value){f.choices=append(f.choices,choice{ip.value,ip.value+"  ("+dev.value+")"})}};if len(f.choices)==0{m.Err="No active local IPv4 addresses";return m,nil}}
    return m.openForm("endpoint",wizard{title:"Change B endpoint — "+args[2],fields:[]field{f}})
   case "exit":
    c,e:=config.Read(filepath.Join(m.Dir,args[2]+".yaml"));if e!=nil{m.Err=e.Error();return m,nil}
    hint:="no";if c.Exit{hint="yes"}
    return m.openForm("exit",wizard{title:"Internet Exit / SNAT",fields:[]field{{title:"Enable Internet exit on "+args[2]+"?",hint:hint,choices:[]choice{{"no","Disabled"},{"yes","Enabled"}}}}})
   }
  }
 }
 return m.launch(args,"","")
}
func (m Model) finishForm(w wizard)(Model,tea.Cmd){
 kind:=m.FormKind;m.Form=nil;m.FormKind=""
 if w.cancelled||!w.done{return m,nil}
 v:=w.values
 switch kind{
 case "create":
  r,e:=resultFromWizard(v);if e!=nil{return m,nil};b,e:=json.Marshal(r);if e!=nil{m.Err=e.Error();return m,nil}
  return m.launch([]string{"__save-create"},string(b),"created")
 case "join":
  c,e:=config.DecodeJoin(v[0]);if e!=nil{m.Err=e.Error();return m,nil}
  m.SecretLink=v[0]
  if c.Exit{return m.openForm("join-exit",wizard{title:"Join tunnel",fields:[]field{{title:"Allow Internet exit (SNAT + IPv4 forwarding)?",hint:"yes",choices:[]choice{{"no","Disabled"},{"yes","Enabled"}}}}})}
  return m.sendJoin(false)
 case "join-exit":return m.sendJoin(v[0]=="yes")
 case "mss":
  value:=v[0];if value=="custom"{value=v[1]};m.ConfirmTitle="Change TCP MSS to "+value+"? The selected tunnel will be reapplied.";m.ConfirmArgs=[]string{"tunnel","mss",m.Name,value};m.ConfirmYes=false;return m,nil
 case "endpoint":
  m.ConfirmTitle="Change B endpoint to "+v[0]+"? Both peers must use this same B address; keys and subnet are preserved.";m.ConfirmArgs=[]string{"tunnel","endpoint",m.Name,v[0]};m.ConfirmYes=false;return m,nil
 case "exit":return m.launch([]string{"__set-exit",m.Name,v[0]},"","")
 case "service":
  if v[0]=="stop"||v[0]=="restart"{m.ConfirmTitle="Confirm service "+v[0]+"?";m.ConfirmArgs=[]string{"service",v[0]};m.ConfirmYes=false;return m,nil}
  return m.launch([]string{"service",v[0]},"","output")
 case "port":
  m.PortArgs=[]string{"port",v[1],v[0]}
  if v[1]=="list"{return m.launch(m.PortArgs,"","output")}
  if v[1]=="clear"{m.ConfirmTitle="Clear all mappings for "+v[0]+"?";m.ConfirmArgs=m.PortArgs;m.ConfirmYes=false;return m,nil}
  fields:=[]field{{title:"Mapping expression",validate:nonempty}}
  if v[1]=="edit"{fields=append(fields,field{title:"Replacement mapping",validate:nonempty})}
  return m.openForm("port-edit",wizard{title:"Port mapping — "+v[0],fields:fields})
 case "port-edit":return m.launch(append(m.PortArgs,v...),"","output")
 }
 return m,nil
}
func nonempty(s string)error{if strings.TrimSpace(s)==""{return fmt.Errorf("Value required")};return nil}
func (m Model) sendJoin(exit bool)(Model,tea.Cmd){
 b,e:=json.Marshal(struct{Link string;Exit bool}{m.SecretLink,exit});m.SecretLink=""
 if e!=nil{m.Err=e.Error();return m,nil}
 m.Busy=true;m.Err="";m.JoinStage=1;m.JoinStarted=time.Now();return m,joinCommand(string(b))
}
func (m Model) processReturned(v returned)(Model,tea.Cmd){
 m.Busy=false;m.Diagnostics=nil;m.JoinStage=0;m.JoinStarted=time.Time{}
 if v.err!=nil{
  msg:=strings.TrimSpace(v.output);if msg==""{msg=v.err.Error()}
  m.OutputTitle="Command failed";if v.kind=="join"{m.OutputTitle="Join failed"};m.Output="";m.Diagnostics=[]DiagnosticSection{{Title:"Error",Rows:[]DiagnosticRow{{Label:"Details",Value:msg,Color:"203"}}}};m.OutputOffset=0
  return m,nil
 }
 switch v.kind{
 case "defaults":
  var d config.Suggestions;if e:=json.Unmarshal([]byte(v.output),&d);e!=nil{m.Err="Unable to read wizard defaults";return m,nil}
  w,e:=newCreateWizard(d,hintIP);if e!=nil{m.Err=e.Error();return m,nil}
  return m.openForm("create",w)
 case "created":
  var x struct{Name,Link string};if e:=json.Unmarshal([]byte(v.output),&x);e!=nil{m.Err="Tunnel saved but invitation unavailable";return m,nil}
  m.Link=&linkView{name:x.Name,link:x.Link,width:m.Width,height:m.Height}
 case "link":
  link:=strings.SplitN(strings.TrimSpace(v.output),"\n",2)[0]
  if !strings.HasPrefix(link,"echoguard://"){m.Err="Setup link unavailable";return m,nil}
  m.Link=&linkView{name:m.Name,link:link,width:m.Width,height:m.Height}
 case "diagnostics":
  if e:=json.Unmarshal([]byte(v.output),&m.Diagnostics);e!=nil{m.OutputTitle="Diagnostics";m.Output="Could not decode diagnostics.";m.OutputOffset=0;return m,nil}
  m.OutputTitle="Diagnostics — "+m.Name;m.OutputOffset=0;m.Output=""
 case "join":
  m.OutputTitle="Join result";m.OutputOffset=0;m.Output=v.output
 case "output":
  m.OutputTitle="Result";m.Output=v.output;if strings.TrimSpace(m.Output)==""{m.Output="Operation completed."};m.OutputOffset=0
 }
 return m,nil
}
func (m Model) outputLines()[]string{
 w:=contentWidth(m.Width)
 if len(m.Diagnostics)>0{return DiagnosticLines(m.Diagnostics,w)}
 return wrapStatus(strings.Split(strings.TrimSpace(m.Output),"\n"),w)
}
func (m Model) outputView()string{
 var b strings.Builder;w:=contentWidth(m.Width);compactHeader(&b,w,m.OutputTitle)
 lines:=m.outputLines();limit:=m.statusLimit();start:=m.OutputOffset
 if max:=len(lines)-limit;start>max{start=max};if start<0{start=0};end:=start+limit;if end>len(lines){end=len(lines)}
 writeLines(&b,lines[start:end]);b.WriteString("\n"+keyHelp(w,keyHint{"↑/↓","Scroll"},keyHint{"Enter","Back"},keyHint{"Esc","Back"}));return b.String()
}
