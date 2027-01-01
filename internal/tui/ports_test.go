package tui

import(
 "fmt"
 "reflect"
 "strings"
 "testing"

 tea "github.com/charmbracelet/bubbletea"
 "github.com/LordDeveloper/echoguard/internal/config"
 "github.com/charmbracelet/lipgloss"
)

func portTestModel(t *testing.T)Model{
 t.Helper()
 a,_,e:=config.Pair(config.Config{Name:"eg",Enabled:true,Network:config.Network{Interface:"eth0",LocalIP:"192.0.2.1",RemoteIP:"198.51.100.2"},Tunnel:config.Tunnel{LocalAddr:"172.24.2.1/30",RemoteAddr:"172.24.2.2/30",UID:123,Port:52997,MTU:1280,Keepalive:15},Profile:"balanced"})
 if e!=nil{t.Fatal(e)}
 a.Ports=[]string{"123=231","udp://5555"}
 dir:=t.TempDir();if e=config.Write(dir,a,true);e!=nil{t.Fatal(e)}
 return Model{Page:2,Name:"eg",Dir:dir,Runtime:t.TempDir(),Width:100,Height:45}
}
func TestPortMappingOnlyUnderSelectedTunnel(t *testing.T){
 m:=portTestModel(t);main:=m;main.Page=0
 if strings.Contains(main.View(),"Port mapping"){t.Fatal("port mapping still in main menu")}
 for i,a:=range actions{if a.label=="Port mapping"{m.ActionCursor=i;break}}
 if actions[m.ActionCursor].label!="Port mapping"{t.Fatal("missing port mapping action")}
 out,_:=m.Update(tea.KeyMsg{Type:tea.KeyEnter});m=out.(Model)
 if m.Page!=5||m.Name!="eg"||!strings.Contains(m.View(),"Port mapping — eg"){t.Fatal("not scoped to selected tunnel")}
 view:=m.View()
 for _,s:=range []string{"╭","╰","Protocol","Listen","Target","TCP","123","231","UDP","5555"}{if !strings.Contains(view,s){t.Fatalf("missing inline port table content %q",s)}}
 for _,a:=range portActions{if a.label!="Add"&&a.label!="Edit"&&a.label!="Remove"{t.Fatalf("unwanted port menu action: %s",a.label)}}
 if len(portActions)!=3||m.OutputTitle!=""{t.Fatal("ports must be shown directly, not in a separate list")}

 out,_=m.Update(tea.KeyMsg{Type:tea.KeyEsc});m=out.(Model)
 if m.Page!=2||m.Name!="eg"{t.Fatal("port menu must return to selected tunnel")}
}
func TestPortEditUsesInProcessCallbackForSelectedTunnel(t *testing.T){
 m:=portTestModel(t)
 calls:=0
 m.PortEditor=func(name,action string,values ...string)(string,error){
  calls++
  if name!="eg"||action!="edit"||!reflect.DeepEqual(values,[]string{"udp://5555","udp://6666"}){t.Fatalf("unexpected edit: %q %q %v",name,action,values)}
  return "Saved",nil
 }
 m,_=m.openPortMenu()
 m,_=m.portAction("edit")
 if m.Form==nil||len(m.Form.fields[0].choices)!=2{t.Fatal("must select existing mapping")}
 out,_:=m.Update(tea.KeyMsg{Type:tea.KeyDown});m=out.(Model)
 out,_=m.Update(tea.KeyMsg{Type:tea.KeyEnter});m=out.(Model)
 out,_=m.Update(tea.KeyMsg{Type:tea.KeyRunes,Runes:[]rune("udp://6666")});m=out.(Model)
 out,cmd:=m.Update(tea.KeyMsg{Type:tea.KeyEnter});m=out.(Model)
 if cmd==nil||!m.Busy{t.Fatal("edit not scheduled")}
 msg:=cmd()
 if calls!=1{t.Fatal("callback not invoked")}
 out,_=m.Update(msg);m=out.(Model)
 if m.Page!=5||!strings.Contains(m.View(),"Saved"){t.Fatal("edit result must stay in port menu")}
}
func TestPortRemoveRequiresConfirmation(t *testing.T){
 m:=portTestModel(t)
 m.PortEditor=func(name,action string,values ...string)(string,error){
  if name!="eg"||action!="remove"||!reflect.DeepEqual(values,[]string{"123=231"}){t.Fatalf("unexpected remove: %q %q %v",name,action,values)}
  return "Saved",nil
 }
 m,_=m.openPortMenu()
 m,_=m.portAction("remove")
 out,cmd:=m.Update(tea.KeyMsg{Type:tea.KeyEnter});m=out.(Model)
 if cmd!=nil||m.ConfirmTitle==""||m.ConfirmYes{t.Fatal("remove must require explicit confirmation")}
 out,cmd=m.Update(tea.KeyMsg{Type:tea.KeyEnter});m=out.(Model)
 if cmd!=nil||m.Busy||m.Page!=5||m.ConfirmTitle!=""{t.Fatal("default cancel must leave mapping unchanged")}
 m,_=m.portAction("remove")
 out,_=m.Update(tea.KeyMsg{Type:tea.KeyEnter});m=out.(Model)
 out,_=m.Update(tea.KeyMsg{Type:tea.KeyRight});m=out.(Model)
 out,cmd=m.Update(tea.KeyMsg{Type:tea.KeyEnter});m=out.(Model)
 if cmd==nil||!m.Busy{t.Fatal("confirmed removal must schedule callback")}
 cmd()
}
func TestMainMenuLiveStatisticsAfterPortMove(t *testing.T){
 m:=portTestModel(t);m.Page=0
 for i,a:=range items{if a.label=="Live statistics"{m.Cursor=i;break}}
 out,_:=m.Update(tea.KeyMsg{Type:tea.KeyEnter})
 if out.(Model).Page!=4{t.Fatal("live statistics navigation broken")}
}

func TestPortTableFormatsRuleTypes(t *testing.T){
 c:=config.Config{Network:config.Network{LocalIP:"192.0.2.1"},Ports:[]string{
  "123=231","8000-8100=9000","pp://1234=4321","pp1://444=8443",
  "udp://192.0.2.2:5000=6000","both://443","l2tp",
 }}
 rows:=portRows(c)
 if len(rows)!=len(c.Ports){t.Fatal("one row required per saved rule")}
 if rows[1].source!="8000-8100"||rows[1].target!="9000-9100"{t.Fatalf("unexpected range: %+v",rows[1])}
 if rows[2].proxy!="v2"||rows[3].proxy!="v1"{t.Fatal("incorrect PROXY protocol versions")}
 if rows[4].bind!="192.0.2.2"||rows[4].protocol!="UDP"{t.Fatal("incorrect explicit bind address")}
 if rows[5].protocol!="TCP+UDP"||rows[6].source!="500,4500,1701"{t.Fatal("incorrect combined/L2TP summary")}
 for _,w:=range []int{22,40,44,69,70,78,100}{
  for _,header:=range []bool{false,true}{
   for _,line:=range portTable(rows,w,header,"No ports"){if lipgloss.Width(line)!=w{t.Fatalf("table width %d: %q",w,line)}}
  }
 }
}
func TestPortTableResponsiveAndPaged(t *testing.T){
 m:=portTestModel(t)
 c,e:=m.portConfig();if e!=nil{t.Fatal(e)}
 c.Ports=nil;for n:=0;n<40;n++{c.Ports=append(c.Ports,fmt.Sprintf("udp://%d",20000+n))}
 if e=config.Write(m.Dir,c,false);e!=nil{t.Fatal(e)}
 m,_=m.openPortMenu()
 for _,size:=range [][2]int{{100,45},{80,30},{80,24},{40,20},{80,14},{24,14}}{
  m.Width,m.Height=size[0],size[1]
  view:=m.View();lines:=strings.Split(view,"\n")
  if len(lines)>m.Height{t.Fatalf("%v: port page has %d lines",size,len(lines))}
  for _,line:=range lines{if lipgloss.Width(line)>m.Width{t.Fatalf("%v: port page width overflow",size)}}
  if !tooSmall(m.Width,m.bodyHeight()){
   for _,action:=range []string{"Add","Remove","Edit"}{if !strings.Contains(view,action){t.Fatalf("%v: missing action %s",size,action)}}
  }
 }
 m.Width,m.Height=100,45
 out,_:=m.Update(tea.KeyMsg{Type:tea.KeyPgDown});m=out.(Model)
 if m.PortOffset==0||m.PortCursor!=0{t.Fatal("page scrolling must not change selected action")}
 out,_=m.Update(tea.KeyMsg{Type:tea.KeyPgUp});m=out.(Model)
 if m.PortOffset!=0{t.Fatal("page up must restore first page")}
 // External saves are visible without leaving port management.
 c.Ports=nil;if e=config.Write(m.Dir,c,false);e!=nil{t.Fatal(e)}
 if !strings.Contains(m.View(),"No ports configured"){t.Fatal("empty state missing")}
}
func TestPortRemoveAllRemainsConfirmed(t *testing.T){
 m:=portTestModel(t);m,_=m.openPortMenu();m,_=m.portAction("remove")
 if m.Form==nil||len(m.Form.fields[0].choices)!=3{t.Fatal("missing remove-all option")}
 out,_:=m.Update(tea.KeyMsg{Type:tea.KeyUp});m=out.(Model)
 out,cmd:=m.Update(tea.KeyMsg{Type:tea.KeyEnter});m=out.(Model)
 if cmd!=nil||m.ConfirmYes||!strings.Contains(m.ConfirmTitle,"Remove all ports")||!reflect.DeepEqual(m.ConfirmArgs,[]string{"port-operation","clear","eg"}){t.Fatal("remove all must require confirmation")}
}
