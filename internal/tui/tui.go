package tui

import(
 "fmt"
 "errors"
 "encoding/json"
 "os"
 "os/exec"
 "path/filepath"
 "sort"
 "strings"
 "time"

 tea "github.com/charmbracelet/bubbletea"
 "github.com/LordDeveloper/echoguard/internal/config"
 "github.com/LordDeveloper/echoguard/internal/engine"
)
type item struct{label string;args []string}
var items=[]item{
 {"Create tunnel",[]string{"__create"}},
 {"Join tunnel",[]string{"join"}},
 {"Tunnel management",nil},
 {"Port mapping",[]string{"port","menu"}},
 {"Live statistics",nil},
 {"Diagnostics",[]string{"doctor"}},
 {"Configuration / service",[]string{"service","menu"}},
 {"Update EchoGuard",[]string{"__update"}},
 {"Exit",nil},
}
var actions=[]item{
 {"Status",nil},
 {"SetUp Link",[]string{"__setup-link"}},
 {"Edit configuration",[]string{"tunnel","edit"}},
 {"Start",[]string{"tunnel","start"}},
 {"Stop",[]string{"tunnel","stop"}},
 {"Restart",[]string{"tunnel","restart"}},
 {"Internet Exit / SNAT",[]string{"tunnel","exit"}},
 {"Diagnose",[]string{"tunnel","diagnose"}},
 {"Delete",[]string{"tunnel","delete"}},
 {"Back",nil},
}
type tick time.Time
type returned struct{err error; update bool}
type Model struct{Cursor,Page,TunnelCursor,ActionCursor,Width,Height,StatusOffset,StatusBack int;Dir,Runtime,Version,Name string;States []engine.State;Err string; ConfirmTitle string; ConfirmArgs []string; ConfirmYes,Updated bool}
func refresh()tea.Cmd{return tea.Tick(time.Second,func(t time.Time)tea.Msg{return tick(t)})}
func (m Model) Init()tea.Cmd{return refresh()}
func (m *Model) reload(){
 previous:="";if m.TunnelCursor<len(m.States){previous=m.States[m.TunnelCursor].Name}
 m.States,_=engine.ReadStatus(m.Runtime)
 seen:=map[string]bool{};for _,s:=range m.States{seen[s.Name]=true}
 entries,_:=os.ReadDir(m.Dir)
 for _,ent:=range entries{
  if ent.IsDir()||!strings.HasSuffix(ent.Name(),".yaml"){continue}
  name:=strings.TrimSuffix(ent.Name(),".yaml");if name=="config"||!config.NameRE.MatchString(name)||seen[name]{continue}
  s:=engine.State{Name:name,Status:"not applied"}
  if c,e:=config.Read(filepath.Join(m.Dir,ent.Name()));e==nil{s.Role=c.Role;s.Local=c.Tunnel.LocalAddr;s.Remote=c.Tunnel.RemoteAddr;s.Outer=c.Network.RemoteIP;s.UID=c.Tunnel.UID;s.Port=c.Tunnel.Port;s.MTU=c.Tunnel.MTU;s.Mappings=len(c.Ports);if !c.Enabled{s.Status="stopped"}else{s.Error="Configuration saved, but no runtime status is available yet."}}else{s.Status="invalid";s.Error=e.Error()}
  if b,e:=os.ReadFile(filepath.Join(m.Dir,"state",name+".error.json"));e==nil{var h struct{Message string `json:"message"`;At int64 `json:"at"`};if json.Unmarshal(b,&h)==nil{s.LastError=h.Message;s.LastErrorAt=h.At}}
  m.States=append(m.States,s)
 }
 sort.Slice(m.States,func(i,j int)bool{return m.States[i].Name<m.States[j].Name})
 if m.TunnelCursor>=len(m.States){m.TunnelCursor=0}
 if previous!=""{for n,s:=range m.States{if s.Name==previous{m.TunnelCursor=n;break}}}
}
func runCommand(args []string)tea.Cmd{
 return tea.ExecProcess(exec.Command(os.Args[0],args...),func(e error)tea.Msg{return returned{err:e,update:len(args)>0&&args[0]=="__update"}})
}
func (m Model) Update(msg tea.Msg)(tea.Model,tea.Cmd){
 switch v:=msg.(type){
 case tea.WindowSizeMsg:m.Width=v.Width;m.Height=v.Height;return m,nil
 case tick:m.reload();return m,refresh()
 case returned:if v.update&&v.err==nil{m.Updated=true;return m,tea.Quit};if v.err!=nil{m.Err=v.err.Error()}else{m.Err=""};m.reload();return m,nil
 case tea.KeyMsg:
  key:=v.String()
  if key=="ctrl+c"{return m,tea.Quit}
  if m.ConfirmTitle!=""{
   switch key{
   case "esc","n","N":m.ConfirmTitle="";m.ConfirmArgs=nil;m.ConfirmYes=false
   case "left","right","up","down","tab":m.ConfirmYes=!m.ConfirmYes
   case "y","Y":args:=m.ConfirmArgs;m.ConfirmTitle="";m.ConfirmArgs=nil;m.ConfirmYes=false;return m,runCommand(args)
   case "enter":args:=m.ConfirmArgs;yes:=m.ConfirmYes;m.ConfirmTitle="";m.ConfirmArgs=nil;m.ConfirmYes=false;if yes{return m,runCommand(args)}
   };return m,nil
  }
  if m.Page==3{
   switch key{case "esc","q","0":m.Page=m.StatusBack;if m.Page==0{m.Page=2};case "up","k":m.StatusOffset--;case "down","j":m.StatusOffset++;case "pgup":m.StatusOffset-=m.statusLimit();case "pgdown":m.StatusOffset+=m.statusLimit()}
   max:=len(m.statusLines(contentWidth(m.Width)))-m.statusLimit();if m.StatusOffset>max{m.StatusOffset=max};if m.StatusOffset<0{m.StatusOffset=0};return m,nil
  }
  if key=="esc"||key=="q"||key=="0"{if m.Page==0{return m,tea.Quit};if m.Page==4{m.Page=0}else{m.Page--};m.Err="";return m,nil}
  var pos *int;var n int
  switch m.Page{case 0:pos=&m.Cursor;n=len(items);case 1,4:pos=&m.TunnelCursor;n=len(m.States);case 2:pos=&m.ActionCursor;n=len(actions)}
  if n>0{
   switch key{
   case "up","k":*pos=(*pos+n-1)%n
   case "down","j":*pos=(*pos+1)%n
   case "enter":
    m.Err=""
    switch m.Page{
    case 0:
     if m.Cursor==2{m.Page=1;m.reload();return m,nil};if m.Cursor==4{m.Page=4;m.reload();return m,nil}
     i:=items[m.Cursor];if i.args==nil{return m,tea.Quit};if i.args[0]=="__update"{m.ConfirmTitle="Update EchoGuard? The service will restart if a newer release is installed.";m.ConfirmArgs=i.args;m.ConfirmYes=false;return m,nil};return m,runCommand(i.args)
    case 1:
     m.Name=m.States[m.TunnelCursor].Name;m.Page=2;m.ActionCursor=0
    case 4:
     m.Name=m.States[m.TunnelCursor].Name;m.StatusBack=4;m.StatusOffset=0;m.Page=3
    case 2:
     i:=actions[m.ActionCursor];if i.label=="Status"{m.Page=3;m.StatusBack=2;m.StatusOffset=0;return m,nil};if i.args==nil{m.Page=1;return m,nil}
     args:=append(append([]string(nil),i.args...),m.Name)
     switch i.label{
     case "Delete":m.ConfirmTitle="Delete tunnel "+m.Name+" and its saved configuration?";args=append(args,"--yes")
     case "Stop":m.ConfirmTitle="Stop tunnel "+m.Name+"?"
     case "Restart":m.ConfirmTitle="Restart tunnel "+m.Name+"?"
     }
     if m.ConfirmTitle!=""{m.ConfirmArgs=args;m.ConfirmYes=false;return m,nil}
     return m,runCommand(args)
    }
   default:
    if len(key)==1&&key[0]>='1'&&int(key[0]-'1')<n{*pos=int(key[0]-'1')}
   }
  }
 }
 return m,nil
}
func(m Model)View()string{
 if m.Page==3{return m.statusView()}
 if m.ConfirmTitle!=""{return m.confirmView()}
 var b strings.Builder;w:=contentWidth(m.Width)
 var count,cursor int
 switch m.Page{
 case 0:
  if m.Height>0&&m.Height<20{compactHeader(&b,w,"Main menu")}else{top(&b,w);b.WriteByte('\n')}
  status:="Unavailable";statusColor:="203";if _,e:=engine.ReadStatus(m.Runtime);e==nil{status="Running";statusColor="42"}
  live:=0;for _,s:=range m.States{if s.Status=="running"{live++}}
  writeLines(&b,infoTable([]tableRow{{"Version",m.Version,"117"},{"GitHub","LordDeveloper/echoguard",""},{"Daemon",status,statusColor},{"Active tunnels",fmt.Sprintf("%d / %d",live,len(m.States)),"42"}},w))
  b.WriteString("\n"+heading("Main menu")+"\n\n");count,cursor=len(items),m.Cursor
 case 1,4:
  title:="Tunnel management";if m.Page==4{title="Live statistics"}
  compactHeader(&b,w,title)
  if len(m.States)==0{b.WriteString(grey.Render("No tunnels configured")+"\n")}else{tunnelListHeader(&b,w,m.Page==4)}
  count,cursor=len(m.States),m.TunnelCursor
 case 2:
  compactHeader(&b,w,"Manage tunnel — "+m.Name)
  for _,s:=range m.States{if s.Name==m.Name{writeLines(&b,infoTable([]tableRow{{"Interface",s.Name,"117"},{"Status",statusLabel(s.Status),statusColor(s.Status)}},w));b.WriteByte('\n');break}}
  count,cursor=len(actions),m.ActionCursor
 }
 // Budget rows based on the actual header/table height; use extra spacing
 // only when the terminal is tall enough to retain all menu entries.
 footer:=2;var errLines []string
 if m.Err!=""{errLines=wrapStatus([]string{m.Err},w);if len(errLines)>2{errLines=errLines[:2]};footer+=len(errLines)+1}
 limit:=m.Height-strings.Count(b.String(),"\n")-footer
 if m.Height==0{limit=count*2}
 spaced:=m.Page!=1&&m.Page!=4&&limit>=count*2-1
 if spaced{limit=(limit+1)/2}
 start,end:=window(count,cursor,limit)
 for n:=start;n<end;n++{
  switch m.Page{
  case 0:
   num:=fmt.Sprint(n+1);if n==len(items)-1{num="0"};menuLine(&b,num+") "+items[n].label,n==cursor,n,w)
  case 1,4:tunnelLine(&b,m.States[n],n==cursor,w,m.Page==4)
  case 2:menuLine(&b,fmt.Sprintf("%d) %s",n+1,actions[n].label),n==cursor,n,w)
  }
  if spaced&&n<end-1{b.WriteByte('\n')}
 }
 if len(errLines)>0{b.WriteByte('\n');for _,line:=range errLines{b.WriteString(red.Render(line)+"\n")}}
 b.WriteString("\n"+grey.Render(clipCell("↑/↓ Move   Enter Select   Esc Back/Exit",w))+"\n")
 return b.String()
}
func(m Model)confirmView()string{
 var b strings.Builder;w:=contentWidth(m.Width);compactHeader(&b,w,"Confirm action (y/N)")
 for _,line:=range wrapStatus([]string{m.ConfirmTitle},w){b.WriteString(line+"\n")}
 b.WriteByte('\n');menuLine(&b,"No / Cancel",!m.ConfirmYes,0,w);menuLine(&b,"Yes / Continue",m.ConfirmYes,1,w)
 b.WriteString("\n"+grey.Render("Y/N   ↑/↓ Select   Enter Confirm   Esc Cancel"));return b.String()
}
var ErrUpdated=errors.New("update completed; reopen menu")
func Run(dir,runtime,version string)error{m:=Model{Dir:dir,Runtime:runtime,Version:version};m.reload();out,e:=tea.NewProgram(m,tea.WithAltScreen()).Run();if e!=nil{return e};if result,ok:=out.(Model);ok&&result.Updated{return ErrUpdated};return nil}
