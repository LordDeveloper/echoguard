package engine

import (
 "encoding/json"
 "fmt"
 "sort"
 "strings"

 "github.com/LordDeveloper/echoguard/internal/config"
)

// ResolveJoinInterface only discovers the receiving host's physical interface.
// The invited local public address must stay unchanged, since it is the
// remote endpoint configured on the creating peer.
func ResolveJoinInterface(c config.Config,r Runner)(config.Config,error){
 if e:=config.Validate(c);e!=nil{return c,e}
 b,e:=r.Run("ip","-j","-4","addr","show");if e!=nil{return c,e}
 var links []struct{
  Name string `json:"ifname"`
  Flags []string `json:"flags"`
  AddrInfo []struct{Local string `json:"local"`} `json:"addr_info"`
 }
 if e=json.Unmarshal([]byte(b),&links);e!=nil{return c,fmt.Errorf("read local IPv4 interfaces: %w",e)}
 candidates:=map[string]bool{}
 var available []string
 for _,l:=range links{
  if l.Name=="lo"||l.Name==c.Name{continue}
  up:=false;for _,f:=range l.Flags{if f=="UP"{up=true}}
  for _,a:=range l.AddrInfo{
   if !config.IPv4(a.Local){continue}
   state:="";if !up{state=" (down)"}
   available=append(available,l.Name+"="+a.Local+state)
   if a.Local==c.Network.LocalIP&&up&&config.NameRE.MatchString(l.Name){candidates[l.Name]=true}
  }
 }
 sort.Strings(available)
 if len(available)==0{available=[]string{"none"}}
 if len(candidates)==0{
  if c.Role=="client"{return c,fmt.Errorf("configured local IPv4 %s is not assigned to an active interface on server A. Local IPv4s: %s",c.Network.LocalIP,strings.Join(available,", "))}
  return c,fmt.Errorf("invited local IPv4 %s is not assigned to an active interface on server B (invitation hint: %s). Local IPv4s: %s. On A choose Change B endpoint, then refresh SetUp Link. On B use the same endpoint for an existing tunnel; otherwise join the refreshed link.",c.Network.LocalIP,c.Network.Interface,strings.Join(available,", "))
 }
 rs,e:=routes(r,"get",c.Network.RemoteIP,"from",c.Network.LocalIP)
 if e!=nil{return c,fmt.Errorf("no usable route from invited IPv4 %s to peer %s: %w",c.Network.LocalIP,c.Network.RemoteIP,e)}
 if len(rs)!=1||!candidates[rs[0].Dev]{
  var names []string;for n:=range candidates{names=append(names,n)};sort.Strings(names)
  dev:="unknown";if len(rs)>0{dev=rs[0].Dev}
  return c,fmt.Errorf("invited IPv4 %s is assigned to %s but route to peer %s uses %s; check source routing before joining",c.Network.LocalIP,strings.Join(names,", "),c.Network.RemoteIP,dev)
 }
 c.Network.Interface=rs[0].Dev
 return c,config.Validate(c)
}
