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
