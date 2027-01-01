package tui

import(
 "strings"
 "testing"
 tea "github.com/charmbracelet/bubbletea"
)
func TestInternalActionsKeepTerminal(t *testing.T){
 m:=Model{Page:2,Name:"blu",Width:80,Height:30}
 next,cmd:=m.activate([]string{"tunnel","start","blu"})
 if !next.Busy||cmd==nil{t.Fatal("start must run as an in-screen task")}
 next,cmd=next.processReturned(returned{})
 if next.Busy||cmd!=nil||next.Page!=2{t.Fatal("start must return to the same menu")}
 next,cmd=m.activate([]string{"join"})
 if next.Form==nil||cmd!=nil{t.Fatal("join must use an embedded wizard")}
 out,cmd:=next.Update(tea.KeyMsg{Type:tea.KeyEsc})
 if out.(Model).Form!=nil||cmd!=nil{t.Fatal("Esc should close only the form")}
}
func TestSetupLinkUsesEmbeddedView(t *testing.T){
 m:=Model{Name:"blu",Width:80,Height:30}
 next,_:=m.processReturned(returned{kind:"link",output:"echoguard://example\nPrivate invitation"})
 if next.Link==nil||!strings.Contains(next.View(),"echoguard://example"){t.Fatal("link must be displayed inside TUI")}
 out,cmd:=next.Update(tea.KeyMsg{Type:tea.KeyEnter})
 if out.(Model).Link!=nil||cmd!=nil{t.Fatal("Enter should close link screen")}
}
func TestColoredDiagnosticText(t *testing.T){
 if got:=cleanText("\x1b[1m\x1b[31mError\x1b[0m [1mold[0m");got!="Error old"{t.Fatal(got)}
}
func TestLinkSingleLineAndCopy(t *testing.T){
 link:="echoguard://"+strings.Repeat("a",170)
 m:=Model{Width:80,Height:30,Link:&linkView{name:"blu",link:link,width:80,height:30}}
 if strings.Count(m.View(),"echoguard://")!=1||strings.Contains(m.View(),strings.Repeat("a",100)){t.Fatal("link must occupy one viewport line")}
 next,cmd:=m.Update(tea.KeyMsg{Type:tea.KeyRunes,Runes:[]rune("c")});if cmd==nil||next.(Model).Link.link!=link{t.Fatal("missing full-link copy command")}
 next,_=m.Update(tea.KeyMsg{Type:tea.KeyEnd});if next.(Model).Link.offset!=len(link)-78{t.Fatal("end must scroll to last characters")}
}
func TestDiagnosticResultTable(t *testing.T){
 m:=Model{Width:80,Height:30,Name:"blu"}
 next,_:=m.processReturned(returned{kind:"diagnostics",output:`[{"Title":"WireGuard","Rows":[{"Label":"Status","Value":"Unavailable","Color":"203"}]}]`})
 if !strings.Contains(next.View(),"│")||!strings.Contains(next.View(),"Unavailable"){t.Fatal("missing diagnostic table")}
}
