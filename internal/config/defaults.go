package config
import (
 "crypto/rand"
 "fmt"
 "math/big"
 "net/netip"
)
type Suggestions struct { Name, LocalAddr, RemoteAddr string; UID, Port int }
func choose(n int)(int,error){x,e:=rand.Int(rand.Reader,big.NewInt(int64(n)));if e!=nil{return 0,e};return int(x.Int64()),nil}
// Suggest reserves nothing: the caller must revalidate before writing/starting.
func Suggest(usedNames map[string]bool, usedUIDs,usedPorts map[int]bool, usedNets []netip.Prefix, blockedPort func(int)bool)(Suggestions,error){
 var s Suggestions
 for n:=0;n<100;n++{x,e:=choose(1<<24);if e!=nil{return s,e};v:=fmt.Sprintf("eg-%06x",x);if !usedNames[v]{s.Name=v;break}}
 for n:=0;n<256;n++{x,e:=choose(255);if e!=nil{return s,e};v:=(x+n)%255+1;if !usedUIDs[v]{s.UID=v;break}}
 if s.UID==0{for v:=1;v<=255;v++{if !usedUIDs[v]{s.UID=v;break}}}
 for n:=0;n<256;n++{x,e:=choose(16384);if e!=nil{return s,e};v:=49152+x;if !usedPorts[v]&&!blockedPort(v){s.Port=v;break}}
 // Random /30 inside 10.128/9; avoid overlap with existing routes and configurations.
 for n:=0;n<1024;n++{x,e:=choose(1<<21);if e!=nil{return s,e};v:=uint32(0x0a800000)+uint32(x)*4
  a:=netip.AddrFrom4([4]byte{byte(v>>24),byte(v>>16),byte(v>>8),byte(v)})
  p:=netip.PrefixFrom(a,30);bad:=false;for _,u:=range usedNets{if u.Overlaps(p){bad=true;break}}
  if !bad{s.LocalAddr=a.Next().String()+"/30";s.RemoteAddr=a.Next().Next().String()+"/30";break}
 }
 if s.Name==""||s.UID==0||s.Port==0||s.LocalAddr==""{return s,fmt.Errorf("could not find free random tunnel defaults; check UID, port and subnet usage")}
 return s,nil
}

// SubnetPair derives the two addresses from a single canonical point-to-point subnet.
// /30 uses the two host addresses; /31 uses both addresses.
func SubnetPair(s string)(string,string,error){
 p,e:=netip.ParsePrefix(s)
 if e!=nil||!p.Addr().Is4()||(p.Bits()!=30&&p.Bits()!=31){return "","",fmt.Errorf("enter an IPv4 /30 or /31 subnet, e.g. 10.250.98.0/30")}
 if p!=p.Masked(){return "","",fmt.Errorf("enter the network address: %s",p.Masked())}
 a:=p.Addr()
 if p.Bits()==30{a=a.Next()}
 b:=a.Next()
 return fmt.Sprintf("%s/%d",a,p.Bits()),fmt.Sprintf("%s/%d",b,p.Bits()),nil
}
