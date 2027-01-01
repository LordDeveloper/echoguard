package tui

import(
 "fmt"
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
func TestFullLinkDefaultAndPrint(t *testing.T){
 link:="echoguard://"+strings.Repeat("abcdef",30)
 m:=Model{Width:80,Height:30,Link:&linkView{name:"blu",link:link,width:80,height:30}}
 view:=m.View()
 if !strings.Contains(view,"Full link")||!strings.Contains(strings.ReplaceAll(view,"\n",""),link){t.Fatal("complete link must be visible by default")}
 next,cmd:=m.Update(tea.KeyMsg{Type:tea.KeyRunes,Runes:[]rune("p")})
 if cmd==nil||next.(Model).PrintLink!=link{t.Fatal("print must preserve entire link")}
}
func TestDiagnosticResultTable(t *testing.T){
 m:=Model{Width:80,Height:30,Name:"blu"}
 next,_:=m.processReturned(returned{kind:"diagnostics",output:`[{"Title":"WireGuard","Rows":[{"Label":"Status","Value":"Unavailable","Color":"203"}]}]`})
 if !strings.Contains(next.View(),"│")||!strings.Contains(next.View(),"Unavailable"){t.Fatal("missing diagnostic table")}
}

func TestBPFJoinFailureSummaryAndFullTrace(t *testing.T){
 msg:="Configuration saved, but daemon apply failed: tuctl load iface eth0: exit status 1\nlibbpf: loading program\n"+strings.Repeat("21: (bf) r4 = r2\n",100)+"invalid access to packet, off=42 size=4\nlibbpf: failed to load BPF skeleton"
 m:=Model{Width:100,Height:45}
 next,_:=m.processReturned(returned{kind:"join",err:fmt.Errorf("exit status 1"),output:msg})
 if next.OutputTitle!="Join failed"||next.Output!=msg||len(next.Diagnostics)==0{t.Fatal("failure must preserve full trace")}
 lines:=strings.Join(next.outputLines(),"\n")
 if !strings.Contains(lines,"Error summary")||!strings.Contains(lines,"invalid access to packet")||!strings.Contains(lines,"Full log"){t.Fatal("missing verifier summary or full trace")}
 if strings.Index(lines,"Final messages")>strings.Index(lines,"Full log"){t.Fatal("summary must precede trace")}
 out,_:=next.Update(tea.KeyMsg{Type:tea.KeyEnd})
 if out.(Model).OutputOffset==0{t.Fatal("End must jump to final verifier lines")}
}
