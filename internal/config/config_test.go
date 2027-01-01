package config
import ("testing";"path/filepath";"os";"strings")
func sample() Config{return Config{Name:"blu",Enabled:true,Role:"client",Network:Network{"eth0","192.0.2.1","198.51.100.2"},Tunnel:Tunnel{"172.24.2.1/30","172.24.2.2/30",123,52997,1280,15},Profile:"balanced"}}
func TestMapping(t *testing.T){ms,e:=ParsePorts([]string{"123","udp://123=321","pp://1234=4321","tcp://8000-8002=9000","both://444","l2tp"},"192.0.2.1");if e!=nil||len(ms)!=11{t.Fatalf("%v %#v",e,ms)};if ms[2].Proxy!=2||ms[5].To!=9002{t.Fatal(ms)}}
func TestBadMappings(t *testing.T){for _,x:=range [][]string{{"0"},{"65535-65536"},{"tcp://8-9=65535"},{"123","tcp://123"},{"pp9://12"},{"1=2=3"},{"both://1-4097"}}{if _,e:=ParsePorts(x,"192.0.2.1");e==nil{t.Fatal(x)}}}
func TestPairRoundTrip(t *testing.T){a,b,e:=Pair(sample());if e!=nil{t.Fatal(e)};s,e:=JoinLink(b);if e!=nil{t.Fatal(e)};c,e:=DecodeJoin(s);if e!=nil||c.Security!=b.Security||strings.Contains(s,a.Security.PrivateKey){t.Fatal(e)};d:=t.TempDir();if e=Write(d,a,true);e!=nil{t.Fatal(e)};if _,e=Read(filepath.Join(d,"blu.yaml"));e!=nil{t.Fatal(e)};if e=Write(d,b,true);e==nil{t.Fatal("overwritten")};fi,_:=os.Stat(filepath.Join(d,"blu.yaml"));if fi.Mode().Perm()!=0600{t.Fatal(fi.Mode())}}
func TestAllowedIPDefaults(t *testing.T){c:=sample();if a:=PeerAllowedIPs(c);len(a)!=1||a[0]!="0.0.0.0/0"{t.Fatal(a)};c.AllowedIPs=[]string{"8.8.8.8/32"};if a:=PeerAllowedIPs(c);len(a)!=2||a[0]!="172.24.2.2/32"{t.Fatal(a)}}
func TestRefreshLink(t *testing.T){a,b,e:=Pair(sample());if e!=nil{t.Fatal(e)};s,e:=JoinLink(b);if e!=nil{t.Fatal(e)};a.Network.LocalIP="192.0.2.9";s,e=RefreshJoin(s,a);if e!=nil{t.Fatal(e)};c,e:=DecodeJoin(s);if e!=nil||c.Network.RemoteIP!="192.0.2.9"||c.Security.PrivateKey!=b.Security.PrivateKey{t.Fatal(e)}}
func TestSuggestions(t *testing.T){s,e:=Suggest(map[string]bool{},map[int]bool{},map[int]bool{},nil,func(int)bool{return false});if e!=nil||s.Port<49152||s.UID<1||s.UID>255||!NameRE.MatchString(s.Name)||!strings.HasSuffix(s.LocalAddr,"/30"){t.Fatal(s,e)}}

func TestSubnetPair(t *testing.T){
 for _,tc:=range []struct{net,a,b string}{{"1.2.3.0/30","1.2.3.1/30","1.2.3.2/30"},{"10.250.98.8/30","10.250.98.9/30","10.250.98.10/30"},{"10.250.98.0/31","10.250.98.0/31","10.250.98.1/31"}}{
  a,b,e:=SubnetPair(tc.net);if e!=nil||a!=tc.a||b!=tc.b{t.Fatalf("%s: %s %s %v",tc.net,a,b,e)}
 }
 for _,s:=range []string{"1.2.3.1/30","10.0.0.0/24","2001:db8::/31","invalid"}{if _,_,e:=SubnetPair(s);e==nil{t.Fatalf("invalid subnet accepted: %s",s)}}
}

func TestShortAndLegacyJoinLinks(t *testing.T){_,b,e:=Pair(sample());if e!=nil{t.Fatal(e)};s,e:=JoinLink(b);if e!=nil||!strings.HasPrefix(s,"echoguard://")||strings.HasPrefix(s,"echoguard://join/"){t.Fatal("unexpected link format")};legacy:="echoguard://join/"+strings.TrimPrefix(s,"echoguard://");for _,link:=range []string{s,legacy}{c,e:=DecodeJoin(link);if e!=nil||c.Security!=b.Security{t.Fatal(e)}}}
