package tui

import (
 "strings"
 "testing"

 tea "github.com/charmbracelet/bubbletea"
 "github.com/charmbracelet/lipgloss"
 "github.com/LordDeveloper/echoguard/internal/engine"
)

func TestDashboardSharedAcrossScreens(t *testing.T){
 base:=Model{Width:100,Height:45,Version:"v0.1.12",DaemonAvailable:true,Name:"blu",States:[]engine.State{{Name:"blu",Status:"running"}}}
 header,_:=base.dashboard().layout(base.Width,base.Height)
 for _,want:=range []string{"Version","v0.1.12","GitHub","LordDeveloper/echoguard","Daemon","Running","Active tunnels","1 / 1"}{if !strings.Contains(header,want){t.Fatalf("missing header field %q",want)}}
 for _,page:=range []int{0,1,2,3,4,5}{
  m:=base;m.Page=page
  if !strings.HasPrefix(m.View(),header){t.Fatalf("page %d has a different dashboard",page)}
 }
 variants:=[]Model{base,base,base,base,base}
 variants[0].Form=&wizard{title:"Create tunnel",fields:[]field{{title:"Profile",choices:[]choice{{"balanced","Balanced"},{"gaming","Gaming"}}}}}
 variants[1].Link=&linkView{name:"blu",link:"echoguard://example"}
 variants[2].ConfirmTitle="Delete tunnel?"
 variants[3].OutputTitle="Diagnostics";variants[3].Output="Result"
 variants[4].Busy=true
 for n,m:=range variants{if !strings.HasPrefix(m.View(),header){t.Fatalf("overlay %d has a different dashboard",n)}}
}
func TestDashboardResponsiveViewport(t *testing.T){
 for _,size:=range [][2]int{{100,45},{80,30},{80,24},{40,20},{80,14},{20,10}}{
  for _,page:=range []int{0,1,2,3,4,5}{
   m:=Model{Width:size[0],Height:size[1],Page:page,Version:"v0.1.12",Name:"blu",States:[]engine.State{{Name:"blu",Status:"running"}}}
   m.ActionCursor=len(actions)-1
   lines:=strings.Split(m.View(),"\n")
   if len(lines)>m.Height{t.Fatalf("%v page %d: %d lines",size,page,len(lines))}
   for _,line:=range lines{if lipgloss.Width(line)>m.Width{t.Fatalf("%v page %d: line overflow %q",size,page,line)}}
   if page==2&&size[0]>=40&&size[1]>=14&&!strings.Contains(m.View(),"Back"){t.Fatal("selected option must remain visible")}
  }
 }
}
func TestDashboardStatusScrollAccountsForHeader(t *testing.T){
 m:=Model{Width:80,Height:30,Page:3,Name:"blu",States:[]engine.State{{Name:"blu",Status:"running"}}}
 head,_:=m.dashboard().layout(m.Width,m.Height)
 if m.statusLimit()!=m.Height-strings.Count(head,"\n")-4{t.Fatal("incorrect status viewport")}
 out,_:=m.Update(tea.KeyMsg{Type:tea.KeyPgDown})
 next:=out.(Model);if next.StatusOffset!=m.statusLimit(){t.Fatal("Page Down scroll mismatch")}
 if !strings.HasPrefix(next.View(),head){t.Fatal("scroll moved fixed header")}
}
