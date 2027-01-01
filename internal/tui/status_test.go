package tui

import (
 "strings"
 "testing"

 tea "github.com/charmbracelet/bubbletea"
 "github.com/LordDeveloper/echoguard/internal/engine"
)
func TestTunnelColors(t *testing.T){
 for status,want:=range map[string]string{"running":"42","stopped":"208","disabled":"208","waiting":"203","stale":"203","error":"203","invalid":"203","not applied":"203"}{
  if got:=statusColor(status);got!=want{t.Errorf("%s: %s != %s",status,got,want)}
 }
}
func TestStatusErrorVisible(t *testing.T){
 m:=Model{Name:"blu",Page:3,Width:100,Height:46,States:[]engine.State{{Name:"blu",Status:"error",Error:"public address is not assigned to eth0",LastError:"route collision"}}}
 v:=m.View()
 for _,s:=range []string{"Tunnel status","Status","error","Overview","Diagnostics","public address is not assigned to eth0","route collision"}{if !strings.Contains(v,s){t.Fatalf("missing %q: %s",s,v)}}
 m.Width=5;_ = m.View()
}
func TestConfirmationDefaultNo(t *testing.T){
 m:=Model{Page:2,Name:"blu",ConfirmTitle:"Delete?",ConfirmArgs:[]string{"tunnel","delete","blu","--yes"}}
 out,cmd:=m.Update(tea.KeyMsg{Type:tea.KeyEnter})
 if cmd!=nil||out.(Model).ConfirmTitle!=""{t.Fatal("default confirmation must cancel")}
 out,cmd=m.Update(tea.KeyMsg{Type:tea.KeyRight})
 if cmd!=nil||!out.(Model).ConfirmYes{t.Fatal("right should select Confirm without executing")}
 out,cmd=out.(Model).Update(tea.KeyMsg{Type:tea.KeyEnter})
 if cmd==nil||out.(Model).ConfirmTitle!=""{t.Fatal("Enter must confirm the selected option")}
}
