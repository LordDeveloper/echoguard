package engine
import("testing";"errors";"github.com/LordDeveloper/echoguard/internal/config";"strings")
type fake struct{calls []string;fail string}
func(f *fake) Run(b string,a ...string)(string,error){s:=b+" "+strings.Join(a," ");f.calls=append(f.calls,s);if strings.Contains(s,f.fail)&&f.fail!=""{return "",errors.New("fail")};return "",nil}
func(f *fake) SetWGConfig(name string,data []byte)(string,error){return f.Run("wg","setconf",name,"/etc/wireguard/.echoguard-test.conf")}
func TestCleanupOrder(t *testing.T){r:=&fake{};i:=&Instance{R:r};if e:=i.owned("ip",[]string{"add","first"},[]string{"del","first"});e!=nil{t.Fatal(e)};if e:=i.owned("ip",[]string{"add","second"},[]string{"del","second"});e!=nil{t.Fatal(e)};if e:=i.Close();e!=nil{t.Fatal(e)};if strings.Join(r.calls,"|")!="ip add first|ip add second|ip del second|ip del first"{t.Fatal(r.calls)}}
func TestOverlap(t *testing.T){c:=config.Config{Tunnel:config.Tunnel{LocalAddr:"172.24.2.1/30"}};if overlap(c,[]route{{Dst:"default"},{Dst:"172.24.2.0/24"}})==nil{t.Fatal("overlap accepted")};if e:=overlap(c,[]route{{Dst:"default"},{Dst:"172.24.3.0/24"}});e!=nil{t.Fatal(e)}}
type mockHost struct{calls []string;fail string;inputRule bool}
func(h *mockHost) Run(b string,a ...string)(string,error){
 s:=b+" "+strings.Join(a," ");h.calls=append(h.calls,s)
 if h.fail!=""&&strings.Contains(s,h.fail){return "",errors.New("injected failure")}
 switch {
 case strings.HasPrefix(s,"iptables -w 5 -t filter -C INPUT"):if !h.inputRule{return "iptables: Bad rule (does a matching rule exist in that chain?).",errors.New("not found")};return "",nil
 case strings.HasPrefix(s,"iptables -w 5 -t filter -I INPUT"):h.inputRule=true;return "",nil
 case strings.HasPrefix(s,"iptables -w 5 -t filter -D INPUT"):h.inputRule=false;return "",nil
 case strings.HasPrefix(s,"ip link show"):return "",errors.New("not found")
 case strings.HasPrefix(s,"ip -j -4 addr show"):return `[{"addr_info":[{"local":"192.0.2.1"}]}]`,nil
 case strings.HasPrefix(s,"ip -j -4 route show"):return `[{"dst":"default","dev":"eth0"}]`,nil
 case strings.HasPrefix(s,"ip -j -4 route get"):return `[{"dev":"eth0","gateway":"192.0.2.254"}]`,nil
 case s=="tuctl status":return "tutuicmptunnel: Role: Client\nPeers:\n",nil
 case strings.HasPrefix(s,"tc filter show dev eth0 "):return "handle_"+a[len(a)-1],nil
 }
 return "",nil
}
func(h *mockHost) SetWGConfig(name string,data []byte)(string,error){return h.Run("wg","setconf",name,"/etc/wireguard/.echoguard-test.conf")}
func TestStartLifecycle(t *testing.T){
 c,_,e:=config.Pair(config.Config{Name:"blu",Enabled:true,Network:config.Network{Interface:"eth0",LocalIP:"192.0.2.1",RemoteIP:"198.51.100.2"},Tunnel:config.Tunnel{LocalAddr:"172.24.2.1/30",RemoteAddr:"172.24.2.2/30",UID:123,Port:52997,MTU:1280,Keepalive:15},Profile:"balanced"})
 if e!=nil{t.Fatal(e)}
 h:=&mockHost{};i,e:=Start(c,h);if e!=nil{t.Fatal(e)};if e=i.Close();e!=nil{t.Fatal(e)}
 calls:=strings.Join(h.calls,"\n");for _,needle:=range []string{"tuctl client-add uid 123 address 198.51.100.2 port 52997","src 192.0.2.1 table 452997","wg setconf blu","iptables -w 5 -t filter -I INPUT 1","iptables -w 5 -t filter -D INPUT","ip link del dev blu","tuctl client-del uid 123 address 198.51.100.2"}{if !strings.Contains(calls,needle){t.Fatalf("missing %s:\n%s",needle,calls)}}
 h=&mockHost{fail:"wg setconf"};if _,e=Start(c,h);e==nil{t.Fatal("expected failure")};calls=strings.Join(h.calls,"\n");for _,needle:=range []string{"ip link del dev blu","ip -4 rule del","ip -4 route del","tuctl client-del uid 123 address 198.51.100.2"}{if !strings.Contains(calls,needle){t.Fatalf("missing rollback %s:\n%s",needle,calls)}}
}
