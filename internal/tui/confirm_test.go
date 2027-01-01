package tui

import (
 "encoding/json"
 "errors"
 "os"
 "strings"
 "testing"

 tea "github.com/charmbracelet/bubbletea"
 "github.com/LordDeveloper/echoguard/internal/engine"
 "github.com/charmbracelet/lipgloss"
)
func TestDeletedTunnelReturnsToList(t *testing.T){
 m:=Model{Page:2,Name:"blu",Dir:t.TempDir(),Runtime:t.TempDir(),States:[]engine.State{{Name:"blu",Status:"running"}}}
 b,_:=json.Marshal(m.States)
 if e:=os.WriteFile(engine.StatusFile(m.Runtime),b,0600);e!=nil{t.Fatal(e)}
 out,_:=m.Update(returned{deleted:"blu"})
 got:=out.(Model)
 if got.Page!=1||got.Name!=""||len(got.States)!=0{t.Fatal("deleted tunnel still selected or listed")}
 // A stale daemon snapshot must not reintroduce a deleted tunnel.
 got.reload()
 if len(got.States)!=0{t.Fatal("stale snapshot restored deleted tunnel")}
 // Genuine cleanup failure remains visible.
 b,_=json.Marshal([]engine.State{{Name:"blu",Status:"error",CleanupFailed:true,Error:"cleanup failed"}})
 if e:=os.WriteFile(engine.StatusFile(m.Runtime),b,0600);e!=nil{t.Fatal(e)}
 got.reload()
 if len(got.States)!=1||!got.States[0].CleanupFailed{t.Fatal("cleanup failure hidden")}
 out,_=m.Update(returned{deleted:"blu",err:errors.New("delete failed")})
 if out.(Model).Page!=2{t.Fatal("failed deletion must keep tunnel menu")}
}
func TestHorizontalConfirmation(t *testing.T){
 m:=Model{Width:80,ConfirmTitle:"Delete?",ConfirmArgs:[]string{"tunnel","delete","blu","--yes"}}
 if !strings.Contains(m.View(),"[✓] Cancel"){t.Fatal("default cancel not highlighted")}
 out,_:=m.Update(tea.KeyMsg{Type:tea.KeyRight})
 if !strings.Contains(out.(Model).View(),"[✓] Confirm"){t.Fatal("confirm not highlighted")}
 for _,w:=range []int{8,18,24,80}{if lipgloss.Width(buttonPair("Cancel","Confirm",1,w))>w{t.Fatal("button overflow")}}
}
