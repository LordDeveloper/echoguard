package engine
import("testing";"errors";"github.com/LordDeveloper/echoguard/internal/config";"strings")
type fake struct{calls []string;fail string}
func(f *fake) Run(b string,a ...string)(string,error){s:=b+" "+strings.Join(a," ");f.calls=append(f.calls,s);if strings.Contains(s,f.fail)&&f.fail!=""{return "",errors.New("fail")};return "",nil}
func TestCleanupOrder(t *testing.T){r:=&fake{};i:=&Instance{R:r};if e:=i.owned("ip",[]string{"add","first"},[]string{"del","first"});e!=nil{t.Fatal(e)};if e:=i.owned("ip",[]string{"add","second"},[]string{"del","second"});e!=nil{t.Fatal(e)};if e:=i.Close();e!=nil{t.Fatal(e)};if strings.Join(r.calls,"|")!="ip add first|ip add second|ip del second|ip del first"{t.Fatal(r.calls)}}
func TestOverlap(t *testing.T){c:=config.Config{Tunnel:config.Tunnel{LocalAddr:"172.24.2.1/30"}};if overlap(c,[]route{{Dst:"default"},{Dst:"172.24.2.0/24"}})==nil{t.Fatal("overlap accepted")};if e:=overlap(c,[]route{{Dst:"default"},{Dst:"172.24.3.0/24"}});e!=nil{t.Fatal(e)}}
