package tui

import (
 "fmt"
 "path/filepath"

 tea "github.com/charmbracelet/bubbletea"
 "github.com/LordDeveloper/echoguard/internal/config"
)

// PortEditor is injected by the application, not exposed as a shell command.
type PortEditor func(name,action string,mappings ...string)(string,error)

var portActions=[]struct{label,action string}{
 {"List mappings","list"},
 {"Add mapping","add"},
 {"Edit mapping","edit"},
 {"Remove mapping","remove"},
 {"Clear all mappings","clear"},
 {"Back","back"},
}
func (m Model) portConfig()(config.Config,error){
 if !config.NameRE.MatchString(m.Name)||m.Name=="config"{return config.Config{},fmt.Errorf("Invalid tunnel name")}
 return config.Read(filepath.Join(m.Dir,m.Name+".yaml"))
}
func (m Model) openPortMenu()(Model,tea.Cmd){
 if _,e:=m.portConfig();e!=nil{m.Err=e.Error();return m,nil}
 m.Page=5;m.PortCursor=0;m.Err=""
 return m,nil
}
func (m Model) portAction(action string)(Model,tea.Cmd){
 if action=="back"{m.Page=2;m.Err="";return m,nil}
 c,e:=m.portConfig();if e!=nil{m.Err=e.Error();return m,nil}
 m.Err=""
 title:="Port mapping — "+m.Name
 validate:=func(s string)error{
  if e:=nonempty(s);e!=nil{return e}
  _,e:=config.ParsePorts([]string{s},c.Network.LocalIP);return e
 }
 switch action{
 case "list":
  rows:=[]DiagnosticRow{}
  for n,s:=range c.Ports{rows=append(rows,DiagnosticRow{Label:fmt.Sprintf("Mapping %d",n+1),Value:s,Color:"117"})}
  if len(rows)==0{rows=append(rows,DiagnosticRow{Label:"Mappings",Value:"No mappings configured",Color:"245"})}
  m.OutputTitle=title;m.Output="";m.OutputOffset=0
  m.Diagnostics=[]DiagnosticSection{{Title:"Saved mappings",Rows:rows}}
  return m,nil
 case "add":
  return m.openForm("port-add",wizard{title:title,fields:[]field{{title:"Mapping expression (e.g. tcp://123=231)",validate:validate}}})
 case "edit","remove":
  if len(c.Ports)==0{m.Err="No mappings configured";return m,nil}
  choices:=make([]choice,0,len(c.Ports));for _,s:=range c.Ports{choices=append(choices,choice{s,s})}
  fields:=[]field{{title:"Select existing mapping",choices:choices}}
  if action=="remove"{return m.openForm("port-remove",wizard{title:title,fields:fields})}
  fields=append(fields,field{title:"Replacement mapping",validate:validate})
  w:=wizard{title:title,fields:fields,prepare:func(w *wizard){if w.step==1{w.fields[1].hint=w.values[0]}}}
  return m.openForm("port-edit",w)
 case "clear":
  if len(c.Ports)==0{m.Err="No mappings configured";return m,nil}
  return m.confirmPortEdit(fmt.Sprintf("Clear all %d mappings for %s?",len(c.Ports),m.Name),"clear")
 default:m.Err="Unknown mapping action";return m,nil
 }
}
func (m Model) confirmPortEdit(title,action string,values ...string)(Model,tea.Cmd){
 m.ConfirmTitle=title;m.ConfirmArgs=append([]string{"port-operation",action,m.Name},values...)
 m.ConfirmYes=false;m.ConfirmOffset=0
 return m,nil
}
func (m Model) runPortEdit(action,name string,values ...string)(Model,tea.Cmd){
 edit:=m.PortEditor
 if edit==nil{m.Err="Port editor unavailable";return m,nil}
 values=append([]string(nil),values...)
 m.Busy=true;m.Err=""
 return m,func()tea.Msg{
  output,e:=edit(name,action,values...)
  return returned{err:e,output:output,kind:"output"}
 }
}
