package tui

import(
 "strings"
 "testing"

 "github.com/charmbracelet/lipgloss"
 "github.com/LordDeveloper/echoguard/internal/engine"
)
func TestTableWidths(t *testing.T){
 for _,w:=range []int{5,24,40,60,78,100}{
  for _,line:=range infoTable([]tableRow{{"Last error",strings.Repeat("x",130),"203"},{"MTU","1280",""}},w){
   if lipgloss.Width(line)>w{t.Fatalf("width %d overflow: %q",w,line)}
  }
  for _,stats:=range []bool{false,true}{
   var b strings.Builder
   tunnelListHeader(&b,w,stats);tunnelLine(&b,engine.State{Name:"example-tunnel",Status:"running",Local:"172.24.99.1/30",Remote:"172.24.99.2/30",RX:123456,TX:654321},true,w,stats)
   for _,line:=range strings.Split(b.String(),"\n"){if lipgloss.Width(line)>w{t.Fatalf("list width %d overflow: %q",w,line)}}
  }
 }
}
