package tui
import(
 "testing"
 tea "github.com/charmbracelet/bubbletea"
 "github.com/LordDeveloper/echoguard/internal/config"
)
func profileWizard(t *testing.T)wizard{
 t.Helper()
 w,e:=createWizardWithDevices(config.Suggestions{Name:"blu",LocalAddr:"172.24.2.1/30",RemoteAddr:"172.24.2.2/30",UID:123,Port:52997},func(string,string)string{return ""},[]choice{{"eth0","eth0"}})
 if e!=nil{t.Fatal(e)}
 w.values=make([]string,len(w.fields));w.step=8;w.enterStep();return w
}
func TestPresetSkipsManualTuning(t *testing.T){
 for index,name:=range []string{"balanced","performance","low-resource","restricted","gaming"}{
  w:=profileWizard(t);w.cursor=index
  out,_:=w.Update(tea.KeyMsg{Type:tea.KeyEnter});w=out.(wizard)
  if w.step!=12{t.Fatalf("%s did not skip tuning, step %d",name,w.step)}
  current,total:=w.stepNumbers();if current!=10||total!=11{t.Fatalf("wrong visible step numbers: %d/%d",current,total)}
  out,_=w.Update(tea.KeyMsg{Type:tea.KeyEsc});w=out.(wizard);if w.step!=8||w.cursor!=index{t.Fatal("back navigation wrong")}
  w.values[13]="yes";w.values[9]="999";w.values[10]="999";w.values[11]="off"
  r,e:=resultFromWizard(w.values);p:=config.Profiles[name];if e!=nil||r.MTU!=p.MTU||r.Keepalive!=p.Keepalive||r.MSS!="auto"{t.Fatal("preset did not overwrite manual values",e)}
 }
}
func TestCustomKeepsTuning(t *testing.T){
 w:=profileWizard(t);w.cursor=5
 out,_:=w.Update(tea.KeyMsg{Type:tea.KeyEnter});w=out.(wizard);if w.step!=9{t.Fatal("custom skipped MTU")}
 out,_=w.Update(tea.KeyMsg{Type:tea.KeyEnter});w=out.(wizard);if w.step!=10{t.Fatal("custom skipped keepalive")}
 out,_=w.Update(tea.KeyMsg{Type:tea.KeyEnter});w=out.(wizard);if w.step!=11{t.Fatal("custom skipped MSS")}
 out,_=w.Update(tea.KeyMsg{Type:tea.KeyEnter});w=out.(wizard);if w.step!=12{t.Fatal("custom did not advance")}
 w.values[13]="yes";r,e:=resultFromWizard(w.values);if e!=nil||r.MSS!="auto"||r.MTU!=1280{t.Fatal(e)}
}
func TestMSSModeSelection(t *testing.T){
 w:=newMSSWizard(config.Config{Name:"blu",Tunnel:config.Tunnel{MTU:1280}})
 w.values=make([]string,len(w.fields));w.enterStep()
 out,_:=w.Update(tea.KeyMsg{Type:tea.KeyEnter});if !out.(wizard).done{t.Fatal("off mode should skip manual value")}
 w=newMSSWizard(config.Config{Name:"blu",Tunnel:config.Tunnel{MTU:1280},MSS:"1100"})
 w.values=make([]string,len(w.fields));w.enterStep()
 out,_=w.Update(tea.KeyMsg{Type:tea.KeyEnter});w=out.(wizard);if w.step!=1||w.done{t.Fatal("manual mode missing input")}
}
