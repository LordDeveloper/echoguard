package tui

import(
 "strings"
 "testing"
 tea "github.com/charmbracelet/bubbletea"
 "github.com/LordDeveloper/echoguard/internal/config"
 "github.com/charmbracelet/lipgloss"
)
func testInvitation(t *testing.T)string{
 t.Helper()
 _,b,e:=config.Pair(config.Config{Name:"blu",Enabled:true,Network:config.Network{Interface:"eth0",LocalIP:"192.0.2.1",RemoteIP:"198.51.100.2"},Tunnel:config.Tunnel{LocalAddr:"172.24.2.1/30",RemoteAddr:"172.24.2.2/30",UID:123,Port:52997,MTU:1280,Keepalive:15},Profile:"balanced"})
 if e!=nil{t.Fatal(e)};s,e:=config.JoinLink(b);if e!=nil{t.Fatal(e)};return s
}
func TestJoinBracketedPasteRoundTrip(t *testing.T){
 link:=testInvitation(t)
 m:=newJoinWizard();m.width=80;m.height=18;m.values=make([]string,1);m.enterStep()
 out,_:=m.Update(tea.KeyMsg{Type:tea.KeyRunes,Runes:[]rune(link[:78]),Paste:true})
 m=out.(wizard);out,_=m.Update(tea.KeyMsg{Type:tea.KeyEnter});m=out.(wizard)
 if m.done||!strings.Contains(m.err,"Incomplete"){t.Fatalf("bad truncation result: %s",m.err)}
 paste:=link[:66]+"\r\n"+link[66:132]+"\n"+link[132:]
 out,_=m.Update(tea.KeyMsg{Type:tea.KeyRunes,Runes:[]rune(paste),Paste:true});m=out.(wizard)
 if string(m.input)!=link||m.err!=""||m.done{t.Fatal("paste lost data or submitted early")}
 v:=m.View()
 if !strings.Contains(v,"Ready to join")||!strings.Contains(v,link[:60])||!strings.Contains(v,link[len(link)-20:]){t.Fatal("full link not displayed")}
 for _,line:=range strings.Split(v,"\n"){if lipgloss.Width(line)>80{t.Fatal("input width overflow")}}
 out,_=m.Update(tea.KeyMsg{Type:tea.KeyEnter});m=out.(wizard)
 if !m.done||m.values[0]!=link{t.Fatal("join validation failed")}
}
func TestJoinProgressReceivesStages(t *testing.T){
 m:=Model{Width:80,Height:30,Busy:true,JoinStage:1}
 ch:=make(chan joinEvent,1)
 out,cmd:=m.Update(joinEvent{stage:3,events:ch})
 got:=out.(Model)
 if cmd==nil||!strings.Contains(got.View(),"3 / 4 stages")||!strings.Contains(got.View(),"Check conflicts"){t.Fatal("stage not rendered")}
 out,_=got.Update(joinEvent{result:&returned{kind:"join",output:"Configuration saved"}})
 got=out.(Model)
 if got.Busy||got.JoinStage!=0||got.OutputTitle!="Join result"{t.Fatal("progress not completed")}
}
func TestSetupShowsCompleteLink(t *testing.T){
 link:=testInvitation(t)
 m:=linkView{link:link,width:80,height:20}
 if !strings.Contains(strings.ReplaceAll(m.View(),"\n",""),link){t.Fatal("full preview missing")}
}
func TestSetupLongLinkScrollKeepsChunkBoundaries(t *testing.T){
 link:="echoguard://"+strings.Repeat("abcde",200)
 m:=linkView{link:link,width:40,height:10}
 out,_:=m.Update(tea.KeyMsg{Type:tea.KeyEnd});m=out.(linkView)
 if m.offset%m.span()!=0||!strings.Contains(m.View(),link[len(link)-10:]){t.Fatal("end must show final wrapped row")}
 out,_=m.Update(tea.KeyMsg{Type:tea.KeyHome});m=out.(linkView)
 if m.offset!=0||!strings.Contains(m.View(),link[:38]){t.Fatal("home must show first row")}
}

func TestTextFieldEditingAfterPaste(t *testing.T){
 for _,invitation:=range []bool{false,true}{
  m:=wizard{fields:[]field{{title:"Input",invitation:invitation}},values:make([]string,1)}
  m.enterStep()
  send:=func(k tea.KeyMsg){t.Helper();out,_:=m.Update(k);m=out.(wizard)}
  paste:=func(s string){send(tea.KeyMsg{Type:tea.KeyRunes,Runes:[]rune(s),Paste:true})}
  paste("abcde")
  send(tea.KeyMsg{Type:tea.KeyCtrlH}) // terminal sends ASCII BS
  send(tea.KeyMsg{Type:tea.KeyBackspace})
  if string(m.input)!="abc"{t.Fatal("both backspace variants must work")}
  send(tea.KeyMsg{Type:tea.KeyHome})
  send(tea.KeyMsg{Type:tea.KeyDelete})
  if string(m.input)!="bc"{t.Fatal("delete must remove character at cursor")}
  send(tea.KeyMsg{Type:tea.KeyCtrlA});if !m.selectAll{t.Fatal("Ctrl+A must select all")}
  paste("replacement")
  if string(m.input)!="replacement"||m.selectAll{t.Fatal("paste must replace selection")}
  send(tea.KeyMsg{Type:tea.KeyCtrlA})
  send(tea.KeyMsg{Type:tea.KeyRunes,Runes:[]rune("x")})
  if string(m.input)!="x"{t.Fatal("typing must replace selection")}
  send(tea.KeyMsg{Type:tea.KeyCtrlA})
  send(tea.KeyMsg{Type:tea.KeyBackspace})
  if len(m.input)!=0||m.pos!=0||m.selectAll{t.Fatal("backspace must delete selected text")}
  paste("something")
  send(tea.KeyMsg{Type:tea.KeyCtrlU})
  if len(m.input)!=0||m.pos!=0{t.Fatal("clear must delete whole input")}
 }
}

func TestRoundedFieldAndKeyHelp(t *testing.T){
 m:=newJoinWizard();m.width=80;m.height=18;m.values=make([]string,1);m.enterStep()
 view:=m.View()
 for _,s:=range []string{"╭","╮","╰","╯","Ctrl+A","Ctrl+U","Enter","Esc"}{
  if !strings.Contains(view,s){t.Fatalf("missing %q",s)}
 }
 for _,w:=range []int{24,40,80,100}{
  m.width=w
  for _,line:=range strings.Split(m.View(),"\n"){if lipgloss.Width(line)>w{t.Fatalf("overflow at width %d",w)}}
 }
}

func TestEmbeddedFormCtrlCCancelsOnlyForm(t *testing.T){
 m:=Model{Page:1,Width:80,Height:30}
 m,_=m.openForm("join",newJoinWizard())
 out,cmd:=m.Update(tea.KeyMsg{Type:tea.KeyCtrlC})
 if cmd!=nil||out.(Model).Form!=nil||out.(Model).Page!=1{t.Fatal("Ctrl+C must cancel only current form")}
}

func TestLongInvitationClearAndRepaste(t *testing.T){
 link:=testInvitation(t)
 m:=Model{Width:80,Height:30}
 m,_=m.openForm("join",newJoinWizard())
 send:=func(k tea.KeyMsg){t.Helper();out,_:=m.Update(k);m=out.(Model)}
 send(tea.KeyMsg{Type:tea.KeyRunes,Runes:[]rune(link),Paste:true})
 send(tea.KeyMsg{Type:tea.KeyCtrlA})
 if !m.Form.selectAll||!strings.Contains(m.View(),"Selected"){t.Fatal("full invitation must be selected")}
 send(tea.KeyMsg{Type:tea.KeyDelete})
 if len(m.Form.input)!=0||m.Form.pos!=0{t.Fatal("long invitation was not cleared")}
 send(tea.KeyMsg{Type:tea.KeyRunes,Runes:[]rune(link),Paste:true})
 if string(m.Form.input)!=link||!strings.Contains(m.View(),"Ready to join"){t.Fatal("re-paste must preserve entire invitation")}
}
