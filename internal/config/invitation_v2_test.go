package config
import (
 "encoding/base64"
 "encoding/json"
 "reflect"
 "strings"
 "testing"
 "time"
)
func TestCompactInvitationAndLegacyJSON(t *testing.T){
 a,b,e:=Pair(sample());if e!=nil{t.Fatal(e)}
 legacy,e:=json.Marshal(invitation{1,time.Now().Add(time.Hour).Unix(),b});if e!=nil{t.Fatal(e)}
 old:="echoguard://join/"+base64.RawURLEncoding.EncodeToString(legacy)
 s,e:=JoinLink(b);if e!=nil{t.Fatal(e)}
 if len(s)>=len(old)/2||len(s)>220||strings.ContainsAny(s," \r\n"){t.Fatalf("link length=%d legacy=%d",len(s),len(old))}
 for _,link:=range []string{s,old}{got,e:=DecodeJoin(link);if e!=nil||!reflect.DeepEqual(got,b){t.Fatalf("round-trip failed: %v",e)}}
 a.Network.RemoteIP="198.51.100.9"
 refreshed,e:=RefreshJoin(old,a);if e!=nil{t.Fatal(e)}
 got,e:=DecodeJoin(refreshed);if e!=nil||got.Network.LocalIP!=a.Network.RemoteIP||got.Security!=b.Security{t.Fatal("endpoint refresh failed",e)}
}
func TestCompactInvitationExtrasAndMalformed(t *testing.T){
 _,b,e:=Pair(sample());if e!=nil{t.Fatal(e)}
 b.Enabled=false;b.Exit=true;b.Security.PSK="";b.Routes=[]string{"8.8.8.8/32"};b.AllowedIPs=[]string{"1.1.1.1/32"};b.Ports=[]string{"pp://1234=4321"};b.Profile="restricted";b.Tunnel.MTU=256
 s,e:=JoinLink(b);if e!=nil{t.Fatal(e)}
 got,e:=DecodeJoin(s);if e!=nil||!reflect.DeepEqual(got,b){t.Fatal("extras round-trip failed",e)}
 raw,e:=encodeInviteV2(b,time.Now().Add(-time.Hour).Unix());if e!=nil{t.Fatal(e)}
 if _,e=DecodeJoin("echoguard://"+base64.RawURLEncoding.EncodeToString(raw));e==nil{t.Fatal("expired invite accepted")}
 for n:=0;n<40;n++{if _,e=decodeInviteV2(raw[:n]);e==nil{t.Fatal("truncated invitation accepted",n)}}
}
