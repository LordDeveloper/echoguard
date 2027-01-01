package tui

import (
 "strings"
 "testing"
 tea "github.com/charmbracelet/bubbletea"
)
func TestChoiceCannotBeTyped(t *testing.T){
 m:=wizard{title:"test",fields:[]field{{title:"Profile",hint:"balanced",choices:[]choice{{"balanced","Balanced"},{"gaming","Gaming"}}}},values:make([]string,1)}
 m.enterStep()
 out,_:=m.Update(tea.KeyMsg{Type:tea.KeyRunes,Runes:[]rune("gaming")})
 m=out.(wizard);if m.cursor!=0||len(m.input)!=0{t.Fatal("typing changed choice")}
 out,_=m.Update(tea.KeyMsg{Type:tea.KeyDown});m=out.(wizard)
 out,_=m.Update(tea.KeyMsg{Type:tea.KeyEnter});m=out.(wizard)
 if !m.done||m.values[0]!="gaming"{t.Fatal("selection not saved")}
}
func TestMenuAndLogo(t *testing.T){
 var b strings.Builder;menuLine(&b,"Create tunnel",true,0,60)
 if !strings.Contains(b.String(),"● Create tunnel"){t.Fatal("missing selected marker")}
 if len(strings.Split(logo(80),"\n"))!=5{t.Fatal("missing full banner")}
 if !strings.Contains(logo(20),"ECHOGUARD"){t.Fatal("missing narrow banner")}
}
