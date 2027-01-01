package engine

import(
 "bytes"
 "context"
 "encoding/json"
 "encoding/hex"
 "fmt"
 "net/netip"
 "os"
 "os/exec"
 "path/filepath"
 "regexp"
 "strconv"
 "strings"
 "time"

 "github.com/LordDeveloper/echoguard/internal/config"
 "github.com/LordDeveloper/echoguard/internal/forward"
)
type Runner interface { Run(string,...string)(string,error); SetWGConfig(string,[]byte)(string,error) }
type Exec struct{}
var ansiCSI=regexp.MustCompile("\x1b\\[[0-?]*[ -/]*[@-~]")
func cleanCommandError(s string)string{
 s=strings.TrimSpace(ansiCSI.ReplaceAllString(s,""))
 if i:=strings.Index(s,"\nUsage:");i>=0{s=strings.TrimSpace(s[:i])}
 return s
}
// WireGuard's AppArmor profile on newer Ubuntu releases grants access to
// /etc/wireguard, not arbitrary temporary paths. Keep generated config
// root-only and remove it immediately after applying.
func setWGConfigAt(r interface{Run(string,...string)(string,error)},dir,name string,data []byte)(string,error){
 if e:=os.MkdirAll(dir,0700);e!=nil{return "",e}
 f,e:=os.CreateTemp(dir,".echoguard-*.conf");if e!=nil{return "",e}
 defer os.Remove(f.Name())
 if _,e=f.Write(data);e!=nil{_ = f.Close();return "",e}
 if e=f.Close();e!=nil{return "",e}
 return r.Run("wg","setconf",name,f.Name())
}
func(r Exec) SetWGConfig(name string,data []byte)(string,error){
 return setWGConfigAt(r,"/etc/wireguard",name,data)
}
const managedTuctl = "/usr/local/libexec/echoguard/tuctl"

// Prefer EchoGuard's verifier-fixed native backend when the installer has
// provisioned it. Keep the system-wide tuctl executable untouched.
func TuctlPath()(string,error){return resolveTuctlPath(managedTuctl,exec.LookPath)}
func resolveTuctlPath(managed string,lookup func(string)(string,error))(string,error){
 if f,e:=os.Stat(managed);e==nil&&f.Mode().IsRegular()&&f.Mode()&0111!=0{return managed,nil}
 return lookup("tuctl")
}
func(Exec) Run(bin string,args ...string)(string,error){
 executable:=bin
 if bin=="tuctl"{p,e:=TuctlPath();if e!=nil{return "",e};executable=p}
 ctx,cancel:=context.WithTimeout(context.Background(),15*time.Second);defer cancel()
 b,e:=exec.CommandContext(ctx,executable,args...).CombinedOutput()
 if e!=nil{return string(b),fmt.Errorf("%s %s: %w: %s",bin,strings.Join(args," "),e,cleanCommandError(string(b)))}
 return string(b),nil
}
type Instance struct {
 C config.Config
 R Runner
 cleanup []func()error
 ports *forward.Group
}
func(i *Instance) addCleanup(f func()error){i.cleanup=append(i.cleanup,f)}
func(i *Instance) Close()error{
 if i.ports!=nil{i.ports.Close();i.ports=nil}
 var errs []string
 for n:=len(i.cleanup)-1;n>=0;n--{if e:=i.cleanup[n]();e!=nil{errs=append(errs,e.Error())}}
 i.cleanup=nil
 if len(errs)>0{return fmt.Errorf("%s",strings.Join(errs,"; "))};return nil
}
func(i *Instance) run(bin string,args ...string) error {_,e:=i.R.Run(bin,args...);return e}
func(i *Instance) owned(bin string,args,undo []string)error{
 if e:=i.run(bin,args...);e!=nil{return e}
 i.addCleanup(func()error{return i.run(bin,undo...)});return nil
}
type route struct{Dst string `json:"dst"`; Dev string `json:"dev"`; Gateway string `json:"gateway"`; PrefSrc string `json:"prefsrc"`}
type addrInfo struct{AddrInfo []struct{Local string `json:"local"`} `json:"addr_info"`}
func routes(r Runner,args ...string)([]route,error){
 s,e:=r.Run("ip",append([]string{"-j","-4","route"},args...)...);if e!=nil{return nil,e}
 var v []route;e=json.Unmarshal([]byte(s),&v);return v,e
}
func overlap(c config.Config,rs []route)error{
 others:=[]netip.Prefix{netip.MustParsePrefix(c.Tunnel.LocalAddr).Masked()}
 for _,s:=range c.Routes {others=append(others,netip.MustParsePrefix(s).Masked())}
 for _,r:=range rs{
  if r.Dst==""||r.Dst=="default"{continue};p,e:=netip.ParsePrefix(r.Dst)
  if e!=nil {a,x:=netip.ParseAddr(r.Dst);if x!=nil||!a.Is4(){continue};p=netip.PrefixFrom(a,32)}
  for _,o:=range others{if p.Overlaps(o){return fmt.Errorf("existing route %s overlaps %s",p,o)}}
 }
 return nil
}
func preflight(c config.Config,r Runner)(route,error){
 var zero route
 if _,e:=r.Run("ip","link","show","dev",c.Name);e==nil{return zero,fmt.Errorf("interface %s is already present; refusing to overwrite",c.Name)}
 s,e:=r.Run("ip","-j","-4","addr","show","dev",c.Network.Interface);if e!=nil{return zero,e}
 var as []addrInfo;if e=json.Unmarshal([]byte(s),&as);e!=nil{return zero,e}
 avail:=map[string]bool{};for _,a:=range as {for _,x:=range a.AddrInfo{avail[x.Local]=true}}
 if !avail[c.Network.LocalIP]{return zero,fmt.Errorf("configured local public IPv4 %s is not assigned to %s; verify the endpoint and physical interface",c.Network.LocalIP,c.Network.Interface)}
 // Specific bound addresses must exist locally; listen address defaults to selected public IP.
 ms,e:=config.ParsePorts(c.Ports,c.Network.LocalIP);if e!=nil{return zero,e}
 for _,m:=range ms {if !avail[m.Listen]{return zero,fmt.Errorf("mapping listen IP %s not assigned to %s",m.Listen,c.Network.Interface)}}
 rs,e:=routes(r,"show","table","main");if e!=nil{return zero,e};if e=overlap(c,rs);e!=nil{return zero,e}
 rs,e=routes(r,"get",c.Network.RemoteIP,"from",c.Network.LocalIP);if e!=nil{return zero,e}
 if len(rs)!=1||rs[0].Dev!=c.Network.Interface{return zero,fmt.Errorf("public route is not via %s",c.Network.Interface)}
 s,e=r.Run("ss","-H","-lun","sport","=",":"+strconv.Itoa(c.Tunnel.Port));if e!=nil{return zero,e};if strings.TrimSpace(s)!=""{return zero,fmt.Errorf("UDP port %d already occupied",c.Tunnel.Port)}
 return rs[0],nil
}
func (i *Instance) ensureTutu()error{
 c:=i.C;role:=c.Role; iface:=c.Network.Interface
 s,e:=i.R.Run("tuctl","status")
 if e!=nil {
  if !strings.Contains(strings.ToLower(s),"not loaded"){return e}
  // Never replace existing foreign TC filters.
  for _,d:=range []string{"ingress","egress"}{
   f,x:=i.R.Run("tc","filter","show","dev",iface,d);if x!=nil{return x};if strings.TrimSpace(f)!=""{return fmt.Errorf("foreign TC filters on %s/%s; refusing to load",iface,d)}
  }
  if e=i.run("tuctl","load","iface",iface);e!=nil{return e}
  if e=i.run("tuctl",role);e!=nil{return e}
  s,e=i.R.Run("tuctl","status");if e!=nil{return e}
 }
 if !strings.Contains(strings.ToLower(s),"role: "+role){return fmt.Errorf("Tutu role conflict, expected %s; existing role left intact",role)}
 for _,d:=range []string{"ingress","egress"}{
  f,e:=i.R.Run("tc","filter","show","dev",iface,d);if e!=nil{return e}
  if !strings.Contains(f,"handle_"+d){return fmt.Errorf("Tutu %s filter not found on %s",d,iface)}
 }
 uid:=strconv.Itoa(c.Tunnel.UID);p:=strconv.Itoa(c.Tunnel.Port)
 if b,e:=os.ReadFile("/etc/tutuicmptunnel/uids");e==nil{
  for _,line:=range strings.Split(string(b),"\n"){f:=strings.Fields(line);if len(f)>1&&f[0]==uid{return fmt.Errorf("UID %s has a named external mapping",uid)}}
 }
 uidRE:=regexp.MustCompile(`UID:\s*`+uid+`(?:,|\s|$)`)
 tupleRE:=regexp.MustCompile(`Address:\s*`+regexp.QuoteMeta(c.Network.RemoteIP)+`,\s*(?:Dport|Port):\s*`+p+`(?:,|\s|$)`)
 for _,line:=range strings.Split(s,"\n"){
  hasUID,hasTuple:=uidRE.MatchString(line),tupleRE.MatchString(line)
  if hasUID&&hasTuple{return nil}
  if hasUID||hasTuple{return fmt.Errorf("existing Tutu peer conflicts with UID/endpoint; refusing to overwrite")}
 }
 undo:=[]string{role+"-del","uid",uid}
 if role=="client"{undo=append(undo,"address",c.Network.RemoteIP)}
 return i.owned("tuctl",[]string{role+"-add","uid",uid,"address",c.Network.RemoteIP,"port",p},undo)
}
func (i *Instance) setupRoute(r route)error {
 c:=i.C; mark:=fmt.Sprintf("0x%x",0xec000000|c.Tunnel.Port);table:=strconv.Itoa(400000+c.Tunnel.Port);dest:=c.Network.RemoteIP+"/32"
 existing,e:=i.R.Run("ip","-4","route","show","table",table)
 if e!=nil && !strings.Contains(existing,"FIB table does not exist"){return e};if e==nil&&strings.TrimSpace(existing)!=""{return fmt.Errorf("policy table %s already used",table)}
 rules,e:=i.R.Run("ip","-4","rule","show");if e!=nil{return e}
 if strings.Contains(rules,"lookup "+table)||strings.Contains(rules,"fwmark "+mark){return fmt.Errorf("policy routing collision for tunnel %s",c.Name)}
 args:=[]string{"-4","route","add",dest}
 if r.Gateway!=""{args=append(args,"via",r.Gateway)}
 args=append(args,"dev",c.Network.Interface)
 if r.Gateway!=""{args=append(args,"onlink")}
 args=append(args,"src",c.Network.LocalIP,"table",table)
 if e=i.owned("ip",args,[]string{"-4","route","del",dest,"table",table});e!=nil{return e}
 rule:=[]string{"pref","10000","to",dest,"fwmark",mark+"/0xffffffff","lookup",table}
 if e=i.owned("ip",append([]string{"-4","rule","add"},rule...),append([]string{"-4","rule","del"},rule...));e!=nil{return e}
 return nil
}
// wg may echo a rejected configuration line or key in stderr. Keep the actual
// kernel/parser error, but never retain key material in status or journal.
var wgKeyAssignment = regexp.MustCompile(`(?i)(privatekey|publickey|presharedkey)[ \t]*=[^\r\n]*`)
var wgKeyToken = regexp.MustCompile(`[A-Za-z0-9+/_-]{43}=?`)
func safeWGError(c config.Config, output string, err error) string {
 message:=cleanCommandError(output)
 if message==""&&err!=nil{message=cleanCommandError(err.Error())}
 for _,key:=range []string{c.Security.PrivateKey,c.Security.PeerPublicKey,c.Security.PSK}{
  if key==""{continue}
  message=strings.ReplaceAll(message,key,"[redacted]")
  unpadded:=strings.TrimRight(key,"=")
  if unpadded!=""{message=strings.ReplaceAll(message,unpadded,"[redacted]")}
 }
 message=wgKeyAssignment.ReplaceAllString(message,"${1} = [redacted]")
 message=wgKeyToken.ReplaceAllString(message,"[redacted]")
 message=strings.Map(func(r rune)rune{if r=='\n'||r=='\t'{return r};if r<32||r==127||(r>=0x80&&r<=0x9f){return -1};return r},message)
 if message==""{message="no diagnostic output"}
 rr:=[]rune(message);if len(rr)>4096{message=string(rr[:4096])+"… (truncated)"}
 return message
}
func (i *Instance) configureWG()error{
 c:=i.C;mark:=fmt.Sprintf("0x%x",0xec000000|c.Tunnel.Port)
 var text bytes.Buffer
 fmt.Fprintf(&text,"[Interface]\nPrivateKey = %s\nListenPort = %d\nFwMark = %s\n[Peer]\nPublicKey = %s\nAllowedIPs = %s",c.Security.PrivateKey,c.Tunnel.Port,mark,c.Security.PeerPublicKey,strings.Join(config.PeerAllowedIPs(c),", "))
 text.WriteString("\n");if c.Security.PSK!=""{fmt.Fprintf(&text,"PresharedKey = %s\n",c.Security.PSK)}
 if c.Role=="client"{fmt.Fprintf(&text,"Endpoint = %s:%d\nPersistentKeepalive = %d\n",c.Network.RemoteIP,c.Tunnel.Port,c.Tunnel.Keepalive)}
 // Never include config contents or keys in command arguments.
 if output,e:=i.R.SetWGConfig(c.Name,text.Bytes());e!=nil{return fmt.Errorf("wg setconf failed for %s: %s",c.Name,safeWGError(c,output,e))}
 return nil
}
// setupExit installs a dedicated IPv4 SNAT table. It cannot override a separate
// firewall's forward-drop policy. It never flushes another table.
func (i *Instance) setupExit()error{
 c:=i.C
 table:="eg_"+hex.EncodeToString([]byte(c.Name))
 if _,e:=i.R.Run("nft","list","table","ip",table);e==nil{return fmt.Errorf("exit table %s already exists",table)}
 if e:=i.owned("nft",[]string{"add","table","ip",table},[]string{"delete","table","ip",table});e!=nil{return e}
 if e:=i.run("nft","add","chain","ip",table,"postrouting","{ type nat hook postrouting priority srcnat; policy accept; }");e!=nil{return e}
 if e:=i.run("nft","add","rule","ip",table,"postrouting","iifname",strconv.Quote(c.Name),"oifname",strconv.Quote(c.Network.Interface),"counter","snat","to",c.Network.LocalIP);e!=nil{return e}
 // IPv4 forwarding is a shared host setting. Only an explicit Exit opt-in
 // enables it; never automatically disable it, as other services may need it.
 v,e:=i.R.Run("sysctl","-n","net.ipv4.ip_forward");if e!=nil{return e}
 if strings.TrimSpace(v)!="1"{return i.run("sysctl","-w","net.ipv4.ip_forward=1")}
 return nil
}
func Start(c config.Config,r Runner)(inst *Instance,err error) {
 if err=config.Validate(c);err!=nil{return nil,err}
 rt,err:=preflight(c,r);if err!=nil{return nil,err}
 i:=&Instance{C:c,R:r}
 defer func(){if err!=nil{if x:=i.Close();x!=nil{err=fmt.Errorf("%w; rollback: %v",err,x)}}}()
 // Install peer translation before bringing the WG interface up.
 if err=i.ensureTutu();err!=nil{return nil,err}
 if err=i.setupRoute(rt);err!=nil{return nil,err}
 if err=i.owned("ip",[]string{"link","add","dev",c.Name,"type","wireguard"},[]string{"link","del","dev",c.Name});err!=nil{return nil,err}
 if err=i.run("ip","link","set","dev",c.Name,"alias","echoguard:"+c.Name);err!=nil{return nil,err}
 if err=i.run("ip","-4","addr","add",c.Tunnel.LocalAddr,"dev",c.Name);err!=nil{return nil,err}
 if err=i.configureWG();err!=nil{return nil,err}
 if err=i.setupWireGuardInput();err!=nil{return nil,err}
 if err=i.run("ip","link","set","dev",c.Name,"mtu",strconv.Itoa(c.Tunnel.MTU),"up");err!=nil{return nil,err}
 if err=i.setupMSS();err!=nil{return nil,err}
 for _,s:=range c.Routes{if err=i.owned("ip",[]string{"-4","route","add",s,"dev",c.Name},[]string{"-4","route","del",s,"dev",c.Name});err!=nil{return nil,err}}
 ms,_:=config.ParsePorts(c.Ports,c.Network.LocalIP)
 i.ports,err=forward.Start(ms,config.Inner(c.Tunnel.LocalAddr),config.Inner(c.Tunnel.RemoteAddr));if err!=nil{return nil,err}
 if c.Exit{if err=i.setupExit();err!=nil{return nil,err}}
 return i,nil
}
type State struct{ Name string `json:"name"`; Status string `json:"status"`; Role string `json:"role"`; Local string `json:"local"`; Remote string `json:"remote"`; Outer string `json:"outer"`; LocalPublic string `json:"local_public,omitempty"`; PhysicalInterface string `json:"physical_interface,omitempty"`; Port int `json:"port"`; UID int `json:"uid"`; MTU int `json:"mtu"`; MSS string `json:"mss,omitempty"`; Mappings int `json:"mappings"`; LastHandshake int64 `json:"last_handshake"`; RX uint64 `json:"rx"`; TX uint64 `json:"tx"`; Error string `json:"error,omitempty"`; LastError string `json:"last_error,omitempty"`; LastErrorAt int64 `json:"last_error_at,omitempty"`; CleanupFailed bool `json:"cleanup_failed,omitempty"` }
func(i *Instance) Status()State{
 c:=i.C;ms,_:=config.ParsePorts(c.Ports,c.Network.LocalIP)
 s:=State{Name:c.Name,Status:"running",Role:c.Role,Local:c.Tunnel.LocalAddr,Remote:c.Tunnel.RemoteAddr,Outer:c.Network.RemoteIP,LocalPublic:c.Network.LocalIP,PhysicalInterface:c.Network.Interface,Port:c.Tunnel.Port,UID:c.Tunnel.UID,MTU:c.Tunnel.MTU,MSS:c.MSS,Mappings:len(ms)}
 b,e:=i.R.Run("wg","show",c.Name,"latest-handshakes")
 if e!=nil{s.Status="error";s.Error="unable to read WireGuard status: "+e.Error();return s}
 f:=strings.Fields(b);if len(f)==2{s.LastHandshake,_=strconv.ParseInt(f[1],10,64)}
 if s.LastHandshake==0{s.Status="waiting"}else if time.Since(time.Unix(s.LastHandshake,0))>3*time.Minute{s.Status="stale"}
 b,e=i.R.Run("wg","show",c.Name,"transfer");if e==nil{f=strings.Fields(b);if len(f)==3{s.RX,_=strconv.ParseUint(f[1],10,64);s.TX,_=strconv.ParseUint(f[2],10,64)}}
 return s
}
func StatusFile(dir string)string{return filepath.Join(dir,"status.json")}
