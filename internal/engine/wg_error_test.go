package engine

import (
 "errors"
 "fmt"
 "os"
 "strings"
 "testing"

 "github.com/LordDeveloper/echoguard/internal/config"
)

type wgDiagnosticRunner struct { output string; err error; path string; configText string; dir string }
func (r *wgDiagnosticRunner) Run(bin string,args ...string)(string,error){
 if bin!="wg"||len(args)!=3||args[0]!="setconf"{return "",errors.New("unexpected command")}
 r.path=args[2]
 b,e:=os.ReadFile(r.path);if e!=nil{return "",e};r.configText=string(b);fi,e:=os.Stat(r.path);if e!=nil||fi.Mode().Perm()!=0600{return "",errors.New("unsafe permissions")}
 return r.output,r.err
}
func(r *wgDiagnosticRunner) SetWGConfig(name string,data []byte)(string,error){return setWGConfigAt(r,r.dir,name,data)}
func TestWGSetconfRetainsActualErrorWithoutSecrets(t *testing.T){
 c,_,e:=config.Pair(config.Config{Name:"blu",Enabled:true,Network:config.Network{Interface:"eth0",LocalIP:"192.0.2.1",RemoteIP:"198.51.100.2"},Tunnel:config.Tunnel{LocalAddr:"172.24.2.1/30",RemoteAddr:"172.24.2.2/30",UID:123,Port:52997,MTU:1280,Keepalive:15},Profile:"balanced"})
 if e!=nil{t.Fatal(e)}
 r:=&wgDiagnosticRunner{dir:t.TempDir(),output:fmt.Sprintf("Unable to modify interface: Address already in use\nPrivateKey=%s\nPresharedKey=%s\nInvalid key: %s",c.Security.PrivateKey,c.Security.PSK,c.Security.PeerPublicKey),err:errors.New("exit status 1")}
 i:=Instance{C:c,R:r}
 e=i.configureWG();if e==nil{t.Fatal("expected error")}
 for _,key:=range []string{c.Security.PrivateKey,c.Security.PSK,c.Security.PeerPublicKey}{if strings.Contains(e.Error(),key){t.Fatal("key leaked")}}
 if !strings.Contains(e.Error(),"Address already in use")||!strings.Contains(e.Error(),"wg setconf failed for blu"){t.Fatal(e)}
 if !strings.Contains(r.configText,"PrivateKey = "+c.Security.PrivateKey){t.Fatal("invalid generated config")}
 if _,e=os.Stat(r.path);!os.IsNotExist(e){t.Fatal("temporary key file was not removed")}
}
func TestWGErrorFallback(t *testing.T){
 s:=safeWGError(config.Config{},"",errors.New("operation not supported"))
 if s!="operation not supported"{t.Fatal(s)}
}
func TestCommandErrorTrimsUsageAndColor(t *testing.T){
 raw:="\x1b[1m\x1b[31mError\x1b[0m UID and address must be specified.\nUsage: tuctl client-del\nLong help"
 if got:=cleanCommandError(raw);got!="Error UID and address must be specified."{t.Fatal(got)}
}
