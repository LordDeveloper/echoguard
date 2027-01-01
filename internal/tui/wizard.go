package tui

import (
 "encoding/base64"
 "os"
 "errors"
 "fmt"
 "net"
 "net/netip"
 "strconv"
 "strings"

 tea "github.com/charmbracelet/bubbletea"
 "github.com/LordDeveloper/echoguard/internal/config"
)

type WizardResult struct {
 Name, Remote, Interface, Local, RemoteInterface, Subnet, Profile, MSS string
 UID, Port, MTU, Keepalive int
 Exit bool
}
type choice struct { value, label string }
type field struct { title, hint string; choices []choice; validate func(string) error; invitation bool }
type wizard struct {
 title string
 fields []field
 values []string
 step, cursor, width, height int
 input []rune
 pos int
 err string
 done, cancelled bool
 prepare func(*wizard)
 skip func(*wizard,int)bool
 dashboard *Dashboard
}
var ErrCancelled = errors.New("cancelled")
func (m wizard) Init() tea.Cmd { return nil }
func binaryChoice(f field)bool{
 if len(f.choices)!=2{return false}
 a,b:=f.choices[0].value,f.choices[1].value
 return (a=="yes"&&b=="no")||(a=="no"&&b=="yes")
}
func (m *wizard) enterStep() {
 if m.prepare != nil { m.prepare(m) }
 f := m.fields[m.step]
 m.input = []rune(m.values[m.step]); m.pos=len(m.input); m.cursor=0; m.err=""
 v:=m.values[m.step]; if v=="" {v=f.hint}
 for i,c:=range f.choices {if c.value==v {m.cursor=i;break}}
}
func (m wizard) skipStep(step int)bool{return m.skip!=nil&&m.skip(&m,step)}
func (m wizard) stepNumbers()(int,int){
 current,total:=0,0
 for n:=range m.fields{if !m.skipStep(n){total++;if n<=m.step{current++}}}
 return current,total
}
func (m wizard) Update(msg tea.Msg)(tea.Model,tea.Cmd){
 switch v:=msg.(type){
 case tea.WindowSizeMsg: m.width=v.Width;m.height=v.Height
 case tea.KeyMsg:
  f:=m.fields[m.step]
  if v.Paste&&len(f.choices)==0{paste:=string(v.Runes);if f.invitation&&strings.HasPrefix(config.NormalizeJoin(paste),"echoguard://"){m.input=nil;m.pos=0};m.insertText(paste);return m,nil}
  switch v.String(){
  case "ctrl+c":m.cancelled=true;return m,tea.Quit
  case "esc":
   if m.step==0 {m.cancelled=true;return m,tea.Quit}
   m.step--;for m.step>0&&m.skipStep(m.step){m.step--};m.enterStep()
  case "enter":
   val:=strings.TrimSpace(string(m.input));if f.invitation{val=config.NormalizeJoin(val)}
   if len(f.choices)>0 {val=f.choices[m.cursor].value} else if val=="" {val=f.hint}
   if f.validate!=nil {if e:=f.validate(val);e!=nil{m.err=e.Error();return m,nil}}
   old:=m.values[m.step];m.values[m.step]=val
   if old!=val && m.title=="Create tunnel" {
    if m.step==1||m.step==2 {m.values[3]=""}
    if m.step==8 {for n:=9;n<=11;n++{m.values[n]=""}}
    if m.step==9 {m.values[11]=""}
   }
   next:=m.step+1;for next<len(m.fields)&&m.skipStep(next){next++}
   if next>=len(m.fields){m.done=true;return m,tea.Quit}
   m.step=next;m.enterStep()
  default:
   if len(f.choices)>0 {
    if binaryChoice(f){
     switch v.String(){case "left":m.cursor=0;case "right":m.cursor=1;case "tab":m.cursor=1-m.cursor}
    }else{
     switch v.String(){case "up","k":m.cursor=(m.cursor+len(f.choices)-1)%len(f.choices);case "down","j":m.cursor=(m.cursor+1)%len(f.choices)}
    }
   } else {
    switch v.Type {
    case tea.KeyUp:if f.invitation{m.pos-=contentWidth(m.width)-4;if m.pos<0{m.pos=0}}
    case tea.KeyDown:if f.invitation{m.pos+=contentWidth(m.width)-4;if m.pos>len(m.input){m.pos=len(m.input)}}
    case tea.KeyLeft:if m.pos>0 {m.pos--}
    case tea.KeyRight:if m.pos<len(m.input){m.pos++}
    case tea.KeyHome,tea.KeyCtrlA:m.pos=0
    case tea.KeyEnd,tea.KeyCtrlE:m.pos=len(m.input)
    case tea.KeyBackspace:if m.pos>0{m.input=append(m.input[:m.pos-1],m.input[m.pos:]...);m.pos--;m.err=""}
    case tea.KeyDelete:if m.pos<len(m.input){m.input=append(m.input[:m.pos],m.input[m.pos+1:]...);m.err=""}
    case tea.KeyCtrlU:m.input=nil;m.pos=0;m.err=""
    case tea.KeyRunes,tea.KeySpace:
     r:=v.Runes;if v.Type==tea.KeySpace{r=[]rune{' '}}
     m.insertText(string(r))
    }
   }
  }
 }
 return m,nil
}
func (m wizard) View()string{
 if m.dashboard==nil{return m.bodyView()}
 header,h:=m.dashboard.layout(m.width,m.height);m.height=h;m.dashboard=nil
 if tooSmall(m.width,h){return header+resizeNotice(m.width)};return header+m.bodyView()
}
func (m wizard) bodyView()string{
 if m.fields[m.step].invitation{return m.invitationView()}
 var b strings.Builder;w:=contentWidth(m.width)
 current,total:=m.stepNumbers();compactHeader(&b,w,fmt.Sprintf("%s   %d/%d",m.title,current,total))
 f:=m.fields[m.step];b.WriteString(cyan.Render(clipCell(f.title,w))+"\n")
 var errLines []string;if m.err!=""{errLines=wrapStatus([]string{m.err},w);if len(errLines)>2{errLines=errLines[:2]};if m.height>0&&m.height<8&&len(errLines)>1{errLines=errLines[:1]}}
 if binaryChoice(f){b.WriteString(buttonPair(f.choices[0].label,f.choices[1].label,m.cursor,w)+"\n")}else if len(f.choices)>0{
  limit:=m.height-5-len(errLines);start,end:=window(len(f.choices),m.cursor,limit);if m.height==0{end=len(f.choices)}
  for i:=start;i<end;i++{menuLine(&b,f.choices[i].label,i==m.cursor,i,w)}
 }else{
  if f.hint!="" {b.WriteString(grey.Render(clipCell("Default: "+f.hint,w))+"\n")}
  if m.height==0||m.height>=10+len(errLines){inputBox(&b,m.input,m.pos,w,1,"Type value")}else{
   span:=w-3;if span<0{span=0};start:=m.pos-span;if start<0{start=0};end:=start+span;if end>len(m.input){end=len(m.input)};if end<m.pos{end=m.pos}
   b.WriteString(cyan.Render(clipCell("  "+string(m.input[start:m.pos]),w-1))+selected.Render(" ")+cyan.Render(clipCell(string(m.input[m.pos:end]),w-(m.pos-start)-3))+"\n")
  }
 }
 for _,line:=range errLines{b.WriteString(red.Render(line)+"\n")}
 help:="↑/↓ Select   Enter Continue   Esc Back";if len(f.choices)==0{help="Type value   Enter Continue   Esc Back"};if binaryChoice(f){help="←/→ Select   Enter Continue   Esc Back"};b.WriteString("\n"+grey.Render(clipCell(help,w)))
 return b.String()
}
func runWizard(m wizard,dashboard ...Dashboard)([]string,error){
 if len(dashboard)>0{m.dashboard=&dashboard[0]}
 m.values=make([]string,len(m.fields));m.enterStep()
 out,e:=tea.NewProgram(m,tea.WithAltScreen()).Run();if e!=nil{return nil,e}
 result:=out.(wizard);if !result.done||result.cancelled{return nil,ErrCancelled};return result.values,nil
}
func validIP(s string)error{if !config.IPv4(s){return errors.New("Enter a valid IPv4 address")};return nil}
func validName(s string)error{if !config.NameRE.MatchString(s)||s=="lo"||s=="config"{return errors.New("Use 1–15 letters, digits, underscores or hyphens; start with a letter")};return nil}
func number(min,max int)func(string)error{return func(s string)error{n,e:=strconv.Atoi(s);if e!=nil||n<min||n>max{return fmt.Errorf("Enter a number from %d to %d",min,max)};return nil}}
func ipChoices(iface string)[]choice{
 i,e:=net.InterfaceByName(iface);if e!=nil{return nil};as,e:=i.Addrs();if e!=nil{return nil};var out []choice
 for _,a:=range as {p,e:=netip.ParsePrefix(a.String());if e==nil&&config.IPv4(p.Addr().String()){s:=p.Addr().String();out=append(out,choice{s,s})}}
 return out
}
func interfaceChoices()[]choice{
 is,_:=net.Interfaces();var out []choice
 for _,i:=range is{if i.Flags&net.FlagLoopback!=0||i.Flags&net.FlagPointToPoint!=0||i.Flags&net.FlagUp==0||!config.NameRE.MatchString(i.Name){continue};ips:=ipChoices(i.Name);if len(ips)==0{continue};var a []string;for _,p:=range ips{a=append(a,p.value)};out=append(out,choice{i.Name,i.Name+"  ("+strings.Join(a,", ")+")"})}
 return out
}
func newCreateWizard(def config.Suggestions, hint func(string,string)string)(wizard,error){
 return createWizardWithDevices(def,hint,interfaceChoices())
}
func createWizardWithDevices(def config.Suggestions,hint func(string,string)string,devices []choice)(wizard,error){
 if len(devices)==0{return wizard{},errors.New("No active IPv4 interfaces found")}
 device:=devices[0].value;for _,i:=range devices{if i.value=="eth0"{device=i.value}}
 profiles:=[]choice{}
 for _,name:=range []string{"balanced","performance","low-resource","restricted","gaming","custom"}{p:=config.Profiles[name];label:=fmt.Sprintf("%-14s MTU %d · keepalive %ds · MSS auto",name,p.MTU,p.Keepalive);if name=="custom"{label="custom         Manual MTU, keepalive and MSS"};profiles=append(profiles,choice{name,label})}
 m:=wizard{title:"Create tunnel",fields:[]field{
  {title:"Tunnel name (also interface)",hint:def.Name,validate:validName},
  {title:"Server B public IPv4",validate:validIP},
  {title:"Server A physical interface",hint:device,choices:devices},
  {title:"Server A source IPv4",validate:validIP},
  {title:"Server B interface hint (auto-detected at join)",hint:"eth0",validate:validName},
  {title:"Tunnel subnet (IPv4 /30 or /31)",hint:netip.MustParsePrefix(def.LocalAddr).Masked().String(),validate:func(s string)error{_,_,e:=config.SubnetPair(s);return e}},
  {title:"ICMP UID",hint:strconv.Itoa(def.UID),validate:number(1,255)},
  {title:"WireGuard UDP port",hint:strconv.Itoa(def.Port),validate:number(1,65535)},
  {title:"Optimization profile",hint:"balanced",choices:profiles},
  {title:"Tunnel MTU",validate:number(128,1420)},
  {title:"Persistent keepalive (seconds)",validate:number(0,65535)},
  {title:"TCP MSS (auto, off, or bytes)",hint:"auto"},
  {title:"Internet exit on B (SNAT + IPv4 forwarding)",hint:"yes",choices:[]choice{{"yes","Enabled"},{"no","Disabled"}}},
  {title:"Apply configuration?",hint:"yes",choices:[]choice{{"yes","Create tunnel"},{"no","Cancel"}}},
 }}
 m.skip=func(w *wizard,n int)bool{if n<9||n>11{return false};return len(w.values)<=8||w.values[8]!="custom"}
 m.prepare=func(w *wizard){
  switch w.step{
  case 3:
   f:=&w.fields[3];f.choices=ipChoices(w.values[2]);f.hint=hint(w.values[1],w.values[2]);if len(f.choices)>0&&f.hint==""{f.hint=f.choices[0].value}
  case 9,10:
   p:=config.Profiles[w.values[8]];n:=p.MTU;if w.step==10{n=p.Keepalive};w.fields[w.step].hint=strconv.Itoa(n)
  case 11:
   mtu,_:=strconv.Atoi(w.values[9]);w.fields[11].validate=func(s string)error{_,e:=config.MSSLimit(mtu,s);return e}
  }
 }
 return m,nil
}
func CreateWizard(def config.Suggestions,hint func(string,string)string,dashboard ...Dashboard)(WizardResult,error){
 m,e:=newCreateWizard(def,hint);if e!=nil{return WizardResult{},e}
 if len(dashboard)>0{m.dashboard=&dashboard[0]};v,e:=runWizard(m);if e!=nil{return WizardResult{},e};return resultFromWizard(v)
}
func resultFromWizard(v []string)(WizardResult,error){
 var r WizardResult
 if len(v)!=14||v[13]!="yes"{return r,ErrCancelled}
 r.Name,r.Remote,r.Interface,r.Local,r.RemoteInterface,r.Subnet,r.Profile=v[0],v[1],v[2],v[3],v[4],v[5],v[8]
 r.UID,_=strconv.Atoi(v[6]);r.Port,_=strconv.Atoi(v[7]);r.Exit=v[12]=="yes"
 p,ok:=config.Profiles[r.Profile];if !ok{return r,fmt.Errorf("unknown profile")}
 r.MTU,r.Keepalive,r.MSS=p.MTU,p.Keepalive,"auto"
 if r.Profile=="custom"{
  var e error
  r.MTU,e=strconv.Atoi(v[9]);if e!=nil{return r,e}
  r.Keepalive,e=strconv.Atoi(v[10]);if e!=nil{return r,e}
  r.MSS=strings.ToLower(strings.TrimSpace(v[11]));if _,e=config.MSSLimit(r.MTU,r.MSS);e!=nil{return r,e}
 }
 return r,nil
}
func PromptLink(dashboard ...Dashboard)(string,error){
 v,e:=runWizard(newJoinWizard(),dashboard...);if e!=nil{return "",e};return v[0],nil
}
func ConfirmExit(dashboard ...Dashboard)(bool,error){
 v,e:=runWizard(wizard{title:"Join tunnel",fields:[]field{{title:"Allow Internet exit (SNAT + IPv4 forwarding)?",hint:"yes",choices:[]choice{{"yes","Enabled"},{"no","Disabled"}}}}},dashboard...);if e!=nil{return false,e};return v[0]=="yes",nil
}
type linkView struct{ name,link,notice string; width,height,offset int; printRequest bool; dashboard *Dashboard }
type clipboardResult struct{ err error }
func (m linkView) Init()tea.Cmd{return nil}
func (m linkView) span()int{w:=contentWidth(m.width);if w<1{w=1};return w}
func (m linkView) visibleRows()int{
 h:=m.height;if m.dashboard!=nil{_,h=m.dashboard.layout(m.width,m.height)}
 // Page heading (2), instructions (1), count (1), footer (1).
 if h==0{return (len(m.link)+m.span()-1)/m.span()+1}
 rows:=h-5;if rows<1{rows=1};return rows
}
func (m linkView) maxOffset()int{
 total:=(len(m.link)+m.span()-1)/m.span()
 remaining:=total-m.visibleRows();if remaining<0{remaining=0}
 return remaining*m.span()
}
func (m linkView) clampedOffset()int{
 start:=m.offset;if start<0{start=0}
 start=start/m.span()*m.span()
 if max:=m.maxOffset();start>max{start=max}
 return start
}
func (m linkView) Update(msg tea.Msg)(tea.Model,tea.Cmd){
 switch v:=msg.(type){
 case tea.WindowSizeMsg:m.width=v.Width;m.height=v.Height
 case clipboardResult:if v.err!=nil{m.notice="Clipboard request failed. Use P or select text manually."}else{m.notice="If clipboard is empty, use P to print the entire link."}
 case tea.KeyMsg:
  switch v.String(){
  case "esc","enter","q","ctrl+c":return m,tea.Quit
  case "p","P":m.printRequest=true;return m,tea.Quit
  case "right","down":m.offset+=m.span()
  case "left","up":m.offset-=m.span()
  case "pgdown":m.offset+=m.visibleRows()*m.span()
  case "pgup":m.offset-=m.visibleRows()*m.span()
  case "home":m.offset=0
  case "end":m.offset=m.maxOffset()
  case "c","C":
   link:=m.link;return m,func()tea.Msg{_,e:=fmt.Fprint(os.Stdout,"\x1b]52;c;"+base64.StdEncoding.EncodeToString([]byte(link))+"\x07");return clipboardResult{e}}
  }
 }
 m.offset=m.clampedOffset()
 return m,nil
}
func (m linkView) View()string{
 if m.dashboard==nil{return m.bodyView()}
 header,h:=m.dashboard.layout(m.width,m.height);m.height=h;m.dashboard=nil
 if tooSmall(m.width,h){return header+resizeNotice(m.width)+"\n"+grey.Render(clipCell("P Print full link",contentWidth(m.width)))};return header+m.bodyView()
}
func (m linkView) bodyView()string{
 var b strings.Builder;w:=contentWidth(m.width);compactHeader(&b,w,"SetUp Link — "+m.name)
 b.WriteString(yellow.Render(clipCell("Private (24h) · Select every link line and paste on B",w))+"\n")
 start:=m.clampedOffset();end:=start+m.visibleRows()*m.span();if end>len(m.link){end=len(m.link)}
 // Plain contiguous chunks: no prefixes, ellipses, or decoration inside
 // the invitation. The receiver normalizes the copied line breaks.
 for i:=start;i<end;i+=m.span(){j:=i+m.span();if j>end{j=end};b.WriteString(m.link[i:j]+"\n")}
 count:=fmt.Sprintf("Characters %d–%d / %d",start+1,end,len(m.link))
 if start==0&&end==len(m.link){count=fmt.Sprintf("Full link · %d characters",len(m.link))}
 b.WriteString(grey.Render(clipCell(count,w))+"\n")
 help:="P Print full line / exit   ↑/↓ Scroll   Esc Back"
 if m.notice!=""{help=m.notice+" | P Print"}
 b.WriteString(grey.Render(clipCell(help,w)));return b.String()
}
func ShowLink(name,link string,dashboard ...Dashboard)error{
 m:=linkView{name:name,link:link};if len(dashboard)>0{m.dashboard=&dashboard[0]}
 out,e:=tea.NewProgram(m,tea.WithAltScreen()).Run();if e!=nil{return e}
 if result,ok:=out.(linkView);ok&&result.printRequest{fmt.Println(result.link)}
 return nil
}
