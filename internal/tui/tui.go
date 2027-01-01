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
 {"Live statistics",nil},
 {"Diagnostics",[]string{"doctor"}},
 {"Configuration / service",[]string{"service","menu"}},
 {"Update EchoGuard",[]string{"__update"}},
 {"Exit",nil},
}
var actions=[]item{
 {"Status",nil},
 {"SetUp Link",[]string{"__setup-link"}},
 {"Port mapping",[]string{"port-menu"}},
 {"Edit configuration",[]string{"tunnel","edit"}},
 {"Change B endpoint",[]string{"tunnel","endpoint"}},
 {"TCP MSS",[]string{"tunnel","mss"}},
 {"Repair B interface",[]string{"tunnel","repair-interface"}},
 {"Start",[]string{"tunnel","start"}},
 {"Stop",[]string{"tunnel","stop"}},
 {"Restart",[]string{"tunnel","restart"}},
 {"Internet Exit / SNAT",[]string{"tunnel","exit"}},
 {"Diagnose",[]string{"tunnel","diagnose"}},
 {"Delete",[]string{"tunnel","delete"}},
 {"Back",nil},
}
type tick time.Time
type returned struct{err error; update bool; deleted,kind,output string}
type Model struct{Cursor,Page,TunnelCursor,ActionCursor,PortCursor,PortOffset,Width,Height,StatusOffset,StatusBack,ConfirmOffset int;Dir,Runtime,Version,Name string;States []engine.State;Err string; ConfirmTitle string; ConfirmArgs []string; ConfirmYes,Updated,DaemonAvailable bool; PendingDeletes map[string]bool; Form *wizard; FormKind string; Link *linkView; Busy bool; OutputTitle,Output,SecretLink,PrintLink string; OutputOffset int; Diagnostics []DiagnosticSection; PortEditor PortEditor; JoinStage int; JoinStarted time.Time}
func refresh()tea.Cmd{return tea.Tick(time.Second,func(t time.Time)tea.Msg{return tick(t)})}
func (m Model) Init()tea.Cmd{return refresh()}
func (m *Model) reload(){
 previous:="";if m.TunnelCursor<len(m.States){previous=m.States[m.TunnelCursor].Name}
 var statusErr error
 m.States,statusErr=engine.ReadStatus(m.Runtime);m.DaemonAvailable=statusErr==nil
 // The daemon reconciles asynchronously. Hide a successfully removed config
 // while its old runtime snapshot is being retired, but retain cleanup errors.
 if len(m.PendingDeletes)>0{
  for name:=range m.PendingDeletes{if _,e:=os.Stat(filepath.Join(m.Dir,name+".yaml"));!os.IsNotExist(e){delete(m.PendingDeletes,name)}}
  filtered:=m.States[:0];pending:=map[string]bool{}
  for _,s:=range m.States{if m.PendingDeletes[s.Name]&&!s.CleanupFailed{pending[s.Name]=true;continue};filtered=append(filtered,s)}
  m.States=filtered;m.PendingDeletes=pending
 }
 seen:=map[string]bool{};for _,s:=range m.States{seen[s.Name]=true}
 entries,_:=os.ReadDir(m.Dir)
 for _,ent:=range entries{
  if ent.IsDir()||!strings.HasSuffix(ent.Name(),".yaml"){continue}
  name:=strings.TrimSuffix(ent.Name(),".yaml");if name=="config"||!config.NameRE.MatchString(name)||seen[name]{continue}
  s:=engine.State{Name:name,Status:"not applied"}
  if c,e:=config.Read(filepath.Join(m.Dir,ent.Name()));e==nil{s.Role=c.Role;s.Local=c.Tunnel.LocalAddr;s.Remote=c.Tunnel.RemoteAddr;s.Outer=c.Network.RemoteIP;s.LocalPublic=c.Network.LocalIP;s.PhysicalInterface=c.Network.Interface;s.UID=c.Tunnel.UID;s.Port=c.Tunnel.Port;s.MTU=c.Tunnel.MTU;s.MSS=c.MSS;s.Mappings=len(c.Ports);if !c.Enabled{s.Status="stopped"}else{s.Error="Configuration saved, but no runtime status is available yet."}}else{s.Status="invalid";s.Error=e.Error()}
  if b,e:=os.ReadFile(filepath.Join(m.Dir,"state",name+".error.json"));e==nil{var h struct{Message string `json:"message"`;At int64 `json:"at"`};if json.Unmarshal(b,&h)==nil{s.LastError=h.Message;s.LastErrorAt=h.At}}
  m.States=append(m.States,s)
 }
 sort.Slice(m.States,func(i,j int)bool{return m.States[i].Name<m.States[j].Name})
 if m.TunnelCursor>=len(m.States){m.TunnelCursor=0}
 if previous!=""{for n,s:=range m.States{if s.Name==previous{m.TunnelCursor=n;break}}}
}
func runCommand(args []string)tea.Cmd{
 return tea.ExecProcess(exec.Command(os.Args[0],args...),func(e error)tea.Msg{
  result:=returned{err:e,update:len(args)>0&&args[0]=="__update"}
  if len(args)==4&&args[0]=="tunnel"&&args[1]=="delete"&&args[3]=="--yes"{result.deleted=args[2]}
  return result
 })
}
func (m Model) Update(msg tea.Msg)(tea.Model,tea.Cmd){
 switch v:=msg.(type){
 case tea.WindowSizeMsg:m.Width=v.Width;m.Height=v.Height;if m.Form!=nil{m.Form.width=v.Width;m.Form.height=v.Height};if m.Link!=nil{m.Link.width=v.Width;m.Link.height=v.Height};return m,nil
 case clipboardResult:if m.Link!=nil{next,cmd:=m.Link.Update(v);link:=next.(linkView);m.Link=&link;return m,cmd};return m,nil
 case tick:m.reload();return m,refresh()
 case joinEvent:
  if v.result!=nil{return m.Update(*v.result)};m.JoinStage=v.stage;return m,nextJoinEvent(v.events)
 case returned:
  if v.update&&v.err==nil{m.Busy=false;m.Updated=true;return m,tea.Quit}
  if v.err!=nil{m.Err=v.err.Error()}else{
   m.Err=""
   if v.deleted!=""{
    if m.PendingDeletes==nil{m.PendingDeletes=map[string]bool{}}
    m.PendingDeletes[v.deleted]=true
    m.Page=1;m.Name="";m.ActionCursor=0;m.StatusOffset=0
   }
  }
  m.reload();return m.processReturned(v)
 case tea.KeyMsg:
  key:=v.String()
  if key=="ctrl+c"&&m.Form==nil{if m.Busy{return m,nil};return m,tea.Quit}
  if m.Busy{return m,nil}
  if tooSmall(m.Width,m.bodyHeight())&&key!="esc"&&key!="ctrl+c"&&!(m.Link!=nil&&(key=="p"||key=="P")){return m,nil}
  if m.Form!=nil{
   next,_:=m.Form.Update(v);w:=next.(wizard)
   if w.cancelled||w.done{if w.cancelled{m.SecretLink=""};return m.finishForm(w)}
   m.Form=&w;return m,nil
  }
  if m.Link!=nil{
   if key=="esc"||key=="enter"||key=="q"{m.Link=nil;return m,nil}
   link:=*m.Link;link.height=m.bodyHeight();next,cmd:=link.Update(v);updated:=next.(linkView);m.Link=&updated;if updated.printRequest{m.PrintLink=updated.link;return m,tea.Quit};return m,cmd
  }
  if m.OutputTitle!=""{
   switch key{case "esc","enter","q","0":m.OutputTitle="";m.Output="";m.Diagnostics=nil;m.OutputOffset=0;m.Err="";case "up","k":m.OutputOffset--;case "down","j":m.OutputOffset++;case "pgup":m.OutputOffset-=m.statusLimit();case "pgdown":m.OutputOffset+=m.statusLimit();case "home":m.OutputOffset=0;case "end":m.OutputOffset=len(m.outputLines())}
   max:=len(m.outputLines())-m.statusLimit();if m.OutputOffset>max{m.OutputOffset=max};if m.OutputOffset<0{m.OutputOffset=0};return m,nil
  }
  if m.ConfirmTitle!=""{
   switch key{
   case "up","k":if m.ConfirmOffset>0{m.ConfirmOffset--}
   case "down","j":if m.ConfirmOffset<len(wrapStatus([]string{m.ConfirmTitle},contentWidth(m.Width)))-m.confirmLimit(){m.ConfirmOffset++}
   case "esc":m.ConfirmTitle="";m.ConfirmArgs=nil;m.ConfirmYes=false;m.ConfirmOffset=0
   case "left":m.ConfirmYes=false
   case "right":m.ConfirmYes=true
   case "tab":m.ConfirmYes=!m.ConfirmYes
   case "enter":args:=m.ConfirmArgs;yes:=m.ConfirmYes;m.ConfirmTitle="";m.ConfirmArgs=nil;m.ConfirmYes=false;m.ConfirmOffset=0;if yes{return m.activate(args)}
   };return m,nil
  }
  if m.Page==3{
   switch key{case "esc","q","0":m.Page=m.StatusBack;if m.Page==0{m.Page=2};case "up","k":m.StatusOffset--;case "down","j":m.StatusOffset++;case "pgup":m.StatusOffset-=m.statusLimit();case "pgdown":m.StatusOffset+=m.statusLimit()}
   max:=len(m.statusLines(contentWidth(m.Width)))-m.statusLimit();if m.StatusOffset>max{m.StatusOffset=max};if m.StatusOffset<0{m.StatusOffset=0};return m,nil
  }
  if key=="esc"||key=="q"||key=="0"{if m.Page==0{return m,tea.Quit};if m.Page==4{m.Page=0}else if m.Page==5{m.Page=2}else{m.Page--};m.Err="";return m,nil}
  if m.Page==5&&(key=="pgup"||key=="pgdown"||key=="left"||key=="right"){
   delta:=m.portPageSize(m.bodyHeight());if key=="pgup"||key=="left"{delta=-delta};m.scrollPorts(delta);return m,nil
  }
  var pos *int;var n int
  switch m.Page{case 0:pos=&m.Cursor;n=len(items);case 1,4:pos=&m.TunnelCursor;n=len(m.States);case 2:pos=&m.ActionCursor;n=len(actions);case 5:pos=&m.PortCursor;n=len(portActions)}
  if n>0{
   switch key{
   case "up","k":*pos=(*pos+n-1)%n
   case "down","j":*pos=(*pos+1)%n
   case "enter":
    m.Err=""
    switch m.Page{
    case 0:
     if items[m.Cursor].label=="Tunnel management"{m.Page=1;m.reload();return m,nil};if items[m.Cursor].label=="Live statistics"{m.Page=4;m.reload();return m,nil}
     i:=items[m.Cursor];if i.args==nil{return m,tea.Quit};if i.args[0]=="__update"{m.ConfirmTitle="Update EchoGuard? The service will restart if a newer release is installed.";m.ConfirmArgs=i.args;m.ConfirmYes=false;return m,nil};return m.activate(i.args)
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
     case "Repair B interface":m.ConfirmTitle="Detect the interface on B and reapply "+m.Name+" if it needs correction?"
     }
     if m.ConfirmTitle!=""{m.ConfirmArgs=args;m.ConfirmYes=false;return m,nil}
     return m.activate(args)
    case 5:return m.portAction(portActions[m.PortCursor].action)
    }
   default:
    if len(key)==1&&key[0]>='1'&&int(key[0]-'1')<n{*pos=int(key[0]-'1')}
   }
  }
 }
 return m,nil
}
func(m Model)View()string{
 header,h:=m.dashboard().layout(m.Width,m.Height)
 if tooSmall(m.Width,h){notice:=resizeNotice(m.Width);if m.Link!=nil{notice+="\n"+keyHelp(contentWidth(m.Width),keyHint{"P","Print full link"})};return header+notice};return header+m.bodyView(h)
}
func(m Model)bodyView(h int)string{
 if m.Busy&&m.JoinStage>0{return m.joinView()}
 if m.Busy{var b strings.Builder;w:=contentWidth(m.Width);compactHeader(&b,w,"Working");b.WriteString(yellow.Render("Please wait…"));return b.String()}
 if m.Form!=nil{form:=*m.Form;form.width=m.Width;form.height=h;return form.bodyView()}
 if m.Link!=nil{link:=*m.Link;link.width=m.Width;link.height=h;return link.bodyView()}
 if m.OutputTitle!=""{return m.outputView()}
 if m.Page==3{return m.statusView()}
 if m.ConfirmTitle!=""{return m.confirmView()}
 if m.Page==5{return m.portView(h)}
 var b strings.Builder;w:=contentWidth(m.Width)
 var count,cursor int
 switch m.Page{
 case 0:
  compactHeader(&b,w,"Main menu");count,cursor=len(items),m.Cursor
 case 1,4:
  title:="Tunnel management";if m.Page==4{title="Live statistics"}
  compactHeader(&b,w,title)
  if len(m.States)==0{b.WriteString(grey.Render("No tunnels configured")+"\n")}else{tunnelListHeader(&b,w,m.Page==4)}
  count,cursor=len(m.States),m.TunnelCursor
 case 2:
  compactHeader(&b,w,"Manage tunnel — "+m.Name)
  for _,s:=range m.States{if s.Name==m.Name{if h==0||h>=14{writeLines(&b,infoTable([]tableRow{{"Interface",s.Name,"117"},{"Status",statusLabel(s.Status),statusColor(s.Status)}},w));b.WriteByte('\n')}else{b.WriteString(colored(clipCell("Status: "+statusLabel(s.Status),w),statusColor(s.Status))+"\n")};break}}
  count,cursor=len(actions),m.ActionCursor
 }
 // Keep menu entries on consecutive rows; reserve whitespace for sections.
 footer:=2;var errLines []string
 if m.Err!=""{errLines=wrapStatus([]string{m.Err},w);if len(errLines)>2{errLines=errLines[:2]};if h>0&&h-strings.Count(b.String(),"\n")<7{errLines=errLines[:1]};if h>0&&h-strings.Count(b.String(),"\n")<5{errLines=nil};if len(errLines)>0{footer+=len(errLines)+1}}
 limit:=h-strings.Count(b.String(),"\n")-footer
 if h==0{limit=count}
 start,end:=window(count,cursor,limit)
 for n:=start;n<end;n++{
  switch m.Page{
  case 0:
   num:=fmt.Sprint(n+1);if n==len(items)-1{num="0"};menuLine(&b,num+") "+items[n].label,n==cursor,n,w)
  case 1,4:tunnelLine(&b,m.States[n],n==cursor,w,m.Page==4)
  case 2:menuLine(&b,fmt.Sprintf("%d) %s",n+1,actions[n].label),n==cursor,n,w)
  }
 }
 if len(errLines)>0{b.WriteByte('\n');for _,line:=range errLines{b.WriteString(red.Render(line)+"\n")}}
 b.WriteString("\n"+keyHelp(w,keyHint{"↑/↓","Move"},keyHint{"Enter","Select"},keyHint{"Esc","Back / Exit"})+"\n")
 return strings.TrimRight(b.String(),"\n")
}
func(m Model)confirmView()string{
 var b strings.Builder;w:=contentWidth(m.Width);compactHeader(&b,w,"Confirm action")
 lines:=wrapStatus([]string{m.ConfirmTitle},w);limit:=m.confirmLimit()
 start:=m.ConfirmOffset;if max:=len(lines)-limit;start>max{start=max};if start<0{start=0};end:=start+limit;if end>len(lines){end=len(lines)}
 for _,line:=range lines[start:end]{b.WriteString(line+"\n")}
 b.WriteByte('\n');index:=0;if m.ConfirmYes{index=1};b.WriteString(buttonPair("Cancel","Confirm",index,w)+"\n")
 hints:=[]keyHint{{"←/→","Select"},{"Enter","Apply"},{"Esc","Cancel"}};if len(lines)>limit{hints=append(hints,keyHint{"↑/↓","Scroll"})};b.WriteString("\n"+keyHelp(w,hints...));return b.String()
}
func (m Model) confirmLimit()int{if m.Height==0{return 100};n:=m.bodyHeight()-6;if n<1{n=1};return n}
var ErrUpdated=errors.New("update completed; reopen menu")
func Run(dir,runtime,version string,editPorts PortEditor)error{m:=Model{Dir:dir,Runtime:runtime,Version:version,PortEditor:editPorts};m.reload();out,e:=tea.NewProgram(m,tea.WithAltScreen()).Run();if e!=nil{return e};if result,ok:=out.(Model);ok{if result.Updated{return ErrUpdated};if result.PrintLink!=""{fmt.Println(result.PrintLink)}};return nil}
