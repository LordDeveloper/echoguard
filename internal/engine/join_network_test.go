package engine

import (
 "fmt"
 "strings"
 "testing"

 "github.com/LordDeveloper/echoguard/internal/config"
)
type joinNetworkRunner struct{addresses,route string}
func(r joinNetworkRunner) Run(bin string,args ...string)(string,error){
 switch strings.Join(args," "){
 case "-j -4 addr show":return r.addresses,nil
 case "-j -4 route get 192.0.2.1 from 198.51.100.2":return r.route,nil
 default:return "",fmt.Errorf("unexpected command: %s %v",bin,args)
 }
}
func(r joinNetworkRunner) SetWGConfig(string,[]byte)(string,error){return "",fmt.Errorf("unexpected WG operation")}
func joinSample(t *testing.T)config.Config{
 t.Helper()
 _,c,e:=config.Pair(config.Config{Name:"blu",Enabled:true,Network:config.Network{Interface:"eth0",LocalIP:"192.0.2.1",RemoteIP:"198.51.100.2"},Tunnel:config.Tunnel{LocalAddr:"172.24.2.1/30",RemoteAddr:"172.24.2.2/30",UID:123,Port:52997,MTU:1280,Keepalive:15},Profile:"balanced"})
 if e!=nil{t.Fatal(e)};return c
}
func TestJoinDetectsActualPhysicalInterface(t *testing.T){
 c:=joinSample(t)
 r:=joinNetworkRunner{addresses:`[{"ifname":"ens3","flags":["UP"],"addr_info":[{"local":"198.51.100.2"}]}]`,route:`[{"dev":"ens3"}]`}
 got,e:=ResolveJoinInterface(c,r);if e!=nil{t.Fatal(e)}
 if got.Network.Interface!="ens3"||got.Network.LocalIP!=c.Network.LocalIP||got.Security!=c.Security{t.Fatal("unexpected changes to invitation")}
}
func TestJoinRejectsMissingPublicIP(t *testing.T){
 c:=joinSample(t)
 r:=joinNetworkRunner{addresses:`[{"ifname":"eth0","flags":["UP"],"addr_info":[{"local":"198.51.100.3"}]}]`}
 _,e:=ResolveJoinInterface(c,r)
 if e==nil||!strings.Contains(e.Error(),"198.51.100.2")||!strings.Contains(e.Error(),"eth0=198.51.100.3"){t.Fatal(e)}
}
func TestJoinRejectsMismatchedSourceRoute(t *testing.T){
 c:=joinSample(t)
 r:=joinNetworkRunner{addresses:`[{"ifname":"ens3","flags":["UP"],"addr_info":[{"local":"198.51.100.2"}]}]`,route:`[{"dev":"eth0"}]`}
 _,e:=ResolveJoinInterface(c,r);if e==nil||!strings.Contains(e.Error(),"uses eth0"){t.Fatal(e)}
}
