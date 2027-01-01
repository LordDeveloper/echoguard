package tui

import (
 "strings"
 "testing"
)
func TestMenuRowsStayCompactOnTallTerminal(t *testing.T){
 m:=Model{Width:100,Height:70,Runtime:t.TempDir()}
 lines:=strings.Split(m.View(),"\n")
 for i,line:=range lines{
  if strings.Contains(line,"1) Create tunnel"){
   if i+1>=len(lines)||!strings.Contains(lines[i+1],"2) Join tunnel"){t.Fatal("menu options must occupy consecutive rows")}
   return
  }
 }
 t.Fatal("missing menu")
}
func TestWizardChoicesStayCompact(t *testing.T){
 m:=wizard{title:"Profile",height:70,width:100,fields:[]field{{title:"Select profile",choices:[]choice{{"balanced","Balanced"},{"gaming","Gaming"}}}}}
 lines:=strings.Split(m.View(),"\n")
 for i,line:=range lines{
  if strings.Contains(line,"Balanced"){
   if i+1>=len(lines)||!strings.Contains(lines[i+1],"Gaming"){t.Fatal("wizard choices must occupy consecutive rows")}
   return
  }
 }
 t.Fatal("missing choices")
}
