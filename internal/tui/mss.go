package tui

import (
 "fmt"
 "strconv"
 "strings"

 "github.com/LordDeveloper/echoguard/internal/config"
)

func newMSSWizard(c config.Config)wizard{
 mode,value:="off",strconv.Itoa(c.Tunnel.MTU-40)
 if n,e:=config.MSSLimit(c.Tunnel.MTU,c.MSS);e==nil&&n>0{
  if strings.EqualFold(strings.TrimSpace(c.MSS),"auto"){mode="auto"}else{mode="custom";value=strconv.Itoa(n)}
 }
 w:=wizard{title:"TCP MSS — "+c.Name,fields:[]field{
  {title:"Select MSS mode",hint:mode,choices:[]choice{{"auto",fmt.Sprintf("Auto (MTU - 40 = %d bytes)",c.Tunnel.MTU-40)},{"off","Disabled"},{"custom","Custom value"}}},
  {title:fmt.Sprintf("TCP MSS in bytes (48–%d)",c.Tunnel.MTU-40),hint:value,validate:number(48,c.Tunnel.MTU-40)},
 }}
 w.skip=func(w *wizard,n int)bool{return n==1&&(len(w.values)==0||w.values[0]!="custom")}
 return w
}
