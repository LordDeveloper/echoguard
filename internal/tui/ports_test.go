package tui

import(
 "reflect"
 "strings"
 "testing"

 tea "github.com/charmbracelet/bubbletea"
 "github.com/LordDeveloper/echoguard/internal/config"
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
 m,_=m.portAction("list")
 if !strings.Contains(m.View(),"123=231")||!strings.Contains(m.View(),"udp://5555"){t.Fatal("missing saved mappings")}
 out,_=m.Update(tea.KeyMsg{Type:tea.KeyEsc});m=out.(Model)
 if m.Page!=5||m.OutputTitle!=""{t.Fatal("list must return to port menu")}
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
