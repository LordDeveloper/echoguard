package config

import (
 "bytes"
 "crypto/ecdh"
 "crypto/rand"
 "encoding/base64"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net/netip"
 "os"
 "path/filepath"
 "regexp"
 "strconv"
 "strings"
 "time"
 "unicode"

 "gopkg.in/yaml.v3"
)

const Dir = "/etc/echoguard"
var NameRE = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]{0,14}$`)
type Network struct {
 Interface string `yaml:"interface" json:"interface"`
 LocalIP string `yaml:"local_ip" json:"local_ip"`
 RemoteIP string `yaml:"remote_ip" json:"remote_ip"`
}
type Tunnel struct {
 LocalAddr string `yaml:"local_addr" json:"local_addr"`
 RemoteAddr string `yaml:"remote_addr" json:"remote_addr"`
 UID int `yaml:"uid" json:"uid"`
 Port int `yaml:"port" json:"port"`
 MTU int `yaml:"mtu" json:"mtu"`
 Keepalive int `yaml:"keepalive" json:"keepalive"`
}
type Security struct {
 PrivateKey string `yaml:"private_key" json:"private_key"`
 PeerPublicKey string `yaml:"peer_public_key" json:"peer_public_key"`
 PSK string `yaml:"preshared_key" json:"preshared_key"`
}
type Config struct {
 Name string `yaml:"name" json:"name"`
 Enabled bool `yaml:"enabled" json:"enabled"`
 Role string `yaml:"role" json:"role"`
 Network Network `yaml:"network" json:"network"`
 Tunnel Tunnel `yaml:"tunnel" json:"tunnel"`
 Security Security `yaml:"security" json:"security"`
 Profile string `yaml:"profile" json:"profile"`
 MSS string `yaml:"mss,omitempty" json:"mss,omitempty"`
 Routes []string `yaml:"routes" json:"routes"`
 AllowedIPs []string `yaml:"allowed_ips,omitempty" json:"allowed_ips,omitempty"`
 Exit bool `yaml:"exit,omitempty" json:"exit,omitempty"`
 Ports []string `yaml:"ports" json:"ports"`
}
type Profile struct { MTU, Keepalive int }
var Profiles = map[string]Profile{
 "balanced": {1280,15}, "performance": {1420,15}, "low-resource": {1280,25},
 "restricted": {256,15}, "gaming": {1200,10}, "custom": {1280,15},
}
type Mapping struct { Proto string; Listen string; From, To int; Proxy int; L2TP bool }
func (m Mapping) Label() string { return fmt.Sprintf("%s %s:%d -> %d",m.Proto,m.Listen,m.From,m.To) }
func port(s string) (int,error) {
 if s=="" || strings.TrimSpace(s)!=s { return 0,errors.New("invalid port") }
 n,e:=strconv.Atoi(s); if e!=nil || n<1 || n>65535 || strconv.Itoa(n)!=s { return 0,fmt.Errorf("invalid port %q",s) }; return n,nil
}
func ParsePorts(entries []string, listen string) ([]Mapping,error) {
 out:=[]Mapping{}
 for _,entry:=range entries {
  if len(out)>4096 { return nil,errors.New("too many mappings") }
  s:=strings.TrimSpace(entry)
  if s=="l2tp" || s=="l2tp ports" { for _,p:=range []int{500,4500,1701} { out=append(out,Mapping{Proto:"udp",Listen:listen,From:p,To:p,L2TP:true}) }; continue }
  proto:="tcp"; pp:=0
  if p,rest,ok:=strings.Cut(s,"://");ok { proto=p;s=rest }
  switch proto {case "tcp","udp","both":case "pp","pp2":proto="tcp";pp=2;case "pp1":proto="tcp";pp=1;default:return nil,fmt.Errorf("unknown mapping protocol %q",proto)}
  left,right,has:=strings.Cut(s,"=")
  addr:=listen
  if a,p,ok:=strings.Cut(left,":");ok { ip,e:=netip.ParseAddr(a);if e!=nil || !ip.Is4(){return nil,fmt.Errorf("invalid listen IP %q",a)};addr=a;left=p }
  f,l,rg:=strings.Cut(left,"-");lo,e:=port(f);if e!=nil{return nil,e};hi:=lo
  if rg { hi,e=port(l);if e!=nil || hi<lo {return nil,fmt.Errorf("invalid range %q",left)} }
  target:=lo
  if has {target,e=port(right);if e!=nil{return nil,e}}
  if target+hi-lo>65535 || hi-lo+1>4096 {return nil,fmt.Errorf("range too large: %q",entry)}
  for n:=lo;n<=hi;n++ {
   ps:=[]string{proto};if proto=="both"{ps=[]string{"tcp","udp"}}
   for _,p:=range ps {out=append(out,Mapping{Proto:p,Listen:addr,From:n,To:target+n-lo,Proxy:pp})}
  }
 }
 if len(out)>4096{return nil,errors.New("mapping limit 4096 exceeded")}
 seen:=map[string]bool{}
 for _,m:=range out { k:=fmt.Sprintf("%s/%s/%d",m.Proto,m.Listen,m.From);if seen[k]{return nil,fmt.Errorf("duplicate listener %s",k)};seen[k]=true }
 return out,nil
}
func IPv4(s string) bool { a,e:=netip.ParseAddr(s);return e==nil && a.Is4() && !a.IsUnspecified() && !a.IsMulticast() && !a.IsLoopback() }
func Inner(s string) string { return strings.Split(s,"/")[0] }
func keyOK(s string) bool { b,e:=base64.StdEncoding.DecodeString(s);if e!=nil||len(b)!=32{return false};for _,x:=range b{if x!=0{return true}};return false }
func Validate(c Config) error {
 if !NameRE.MatchString(c.Name)||c.Name=="config"||c.Name=="lo" {return errors.New("invalid tunnel name")}
 if c.Role!="client"&&c.Role!="server"{return errors.New("role must be client or server")}
 if !NameRE.MatchString(c.Network.Interface)||c.Network.Interface==c.Name{return errors.New("invalid physical interface")}
 if !IPv4(c.Network.LocalIP)||!IPv4(c.Network.RemoteIP)||c.Network.LocalIP==c.Network.RemoteIP{return errors.New("invalid public endpoints")}
 a,e:=netip.ParsePrefix(c.Tunnel.LocalAddr);b,f:=netip.ParsePrefix(c.Tunnel.RemoteAddr)
 if e!=nil||f!=nil||!a.Addr().Is4()||!b.Addr().Is4()||a.Addr()==b.Addr()||a.Masked()!=b.Masked()||(a.Bits()!=30&&a.Bits()!=31){return errors.New("inner addresses must be distinct IPv4 hosts on the same /30 or /31")}
 if a.Bits()==30{ for _,p:=range []netip.Prefix{a,b}{v:=p.Addr().As4()[3]&3;if v==0||v==3{return errors.New("use host addresses, not network or broadcast")}} }
 if c.Tunnel.UID<1||c.Tunnel.UID>255||c.Tunnel.Port<1||c.Tunnel.Port>65535{return errors.New("UID must be 1..255 and port 1..65535")}
 if c.Tunnel.MTU<128||c.Tunnel.MTU>1420||c.Tunnel.Keepalive<0||c.Tunnel.Keepalive>65535{return errors.New("invalid IPv4 MTU or keepalive")}
 if _,e:=MSSLimit(c.Tunnel.MTU,c.MSS);e!=nil{return e}
 if !keyOK(c.Security.PrivateKey)||!keyOK(c.Security.PeerPublicKey)||(c.Security.PSK!=""&&!keyOK(c.Security.PSK)){return errors.New("invalid WireGuard key")}
 if _,ok:=Profiles[c.Profile];!ok{return errors.New("unknown profile")}
 for _,s:=range c.Routes {p,e:=netip.ParsePrefix(s);if e!=nil||!p.Addr().Is4()||p.Bits()==0||p.Contains(netip.MustParseAddr(c.Network.RemoteIP))||p.Contains(netip.MustParseAddr(c.Network.LocalIP)){return fmt.Errorf("unsafe route %q",s)}}
 for _,s:=range c.AllowedIPs {p,e:=netip.ParsePrefix(s);if e!=nil||!p.Addr().Is4(){return fmt.Errorf("invalid allowed_ips prefix %q",s)}}
 ms,e:=ParsePorts(c.Ports,c.Network.LocalIP);if e!=nil{return e}
 for _,m:=range ms {if m.Proto=="udp"&&m.From==c.Tunnel.Port{return errors.New("mapping conflicts with WireGuard port")}}
 return nil
}
func Read(path string) (Config,error) {
 var c Config
 b,e:=os.ReadFile(path);if e!=nil{return c,e};if len(b)>1<<20{return c,errors.New("configuration exceeds 1 MiB")}
 dec:=yaml.NewDecoder(bytes.NewReader(b));dec.KnownFields(true)
 if e=dec.Decode(&c);e!=nil{return c,e}
 var extra any;if e=dec.Decode(&extra);e!=io.EOF{return c,errors.New("only one YAML document allowed")}
 if filepath.Base(path)!=c.Name+".yaml"{return c,errors.New("filename must match tunnel name")}
 return c,Validate(c)
}
func Atomic(path string,b []byte, exclusive bool) error {
 if e:=os.MkdirAll(filepath.Dir(path),0700);e!=nil{return e}
 f,e:=os.CreateTemp(filepath.Dir(path),".echoguard-");if e!=nil{return e};defer os.Remove(f.Name())
 if e=f.Chmod(0600);e==nil{_,e=f.Write(b)};if e==nil{e=f.Sync()};ce:=f.Close();if e!=nil{return e};if ce!=nil{return ce}
 if exclusive {return os.Link(f.Name(),path)}
 return os.Rename(f.Name(),path)
}
func Write(dir string,c Config,exclusive bool) error{if e:=Validate(c);e!=nil{return e};b,e:=Format(c);if e!=nil{return e};return Atomic(filepath.Join(dir,c.Name+".yaml"),b,exclusive)}
func Pair(a Config) (Config,Config,error) {
 a.Role="client";b:=a;b.Role="server"
 b.Network.LocalIP,b.Network.RemoteIP=a.Network.RemoteIP,a.Network.LocalIP
 b.Tunnel.LocalAddr,b.Tunnel.RemoteAddr=a.Tunnel.RemoteAddr,a.Tunnel.LocalAddr
 b.Ports=nil;b.Routes=nil;b.Exit=false
 ka,e:=ecdh.X25519().GenerateKey(rand.Reader);if e!=nil{return a,b,e}
 kb,e:=ecdh.X25519().GenerateKey(rand.Reader);if e!=nil{return a,b,e}
 p:=make([]byte,32);if _,e=rand.Read(p);e!=nil{return a,b,e}
 enc:=base64.StdEncoding.EncodeToString
 a.Security=Security{enc(ka.Bytes()),enc(kb.PublicKey().Bytes()),enc(p)}
 b.Security=Security{enc(kb.Bytes()),enc(ka.PublicKey().Bytes()),enc(p)}
 if e=Validate(a);e!=nil{return a,b,e};return a,b,Validate(b)
}
type invitation struct { Version int `json:"version"`; Expires int64 `json:"expires"`; Config Config `json:"config"` }
func JoinLink(c Config) (string,error) {
 if c.Role!="server"{return "",errors.New("invalid join role")}
 b,e:=encodeInviteV2(c,time.Now().Add(24*time.Hour).Unix());if e!=nil{return "",e};return "echoguard://"+base64.RawURLEncoding.EncodeToString(b),nil
}
func DecodeJoin(s string)(Config,error){return decodeJoin(s,true)}
// Only use this for refreshing a root-owned local invitation, never for incoming joins.
func RefreshJoin(s string,a Config)(string,error){
 b,e:=decodeJoin(s,false);if e!=nil{return "",e}
 if a.Role!="client"||b.Name!=a.Name{return "",errors.New("invitation does not belong to this client")}
 raw,e:=base64.StdEncoding.DecodeString(b.Security.PrivateKey);if e!=nil{return "",e}
 k,e:=ecdh.X25519().NewPrivateKey(raw);if e!=nil{return "",e}
 if base64.StdEncoding.EncodeToString(k.PublicKey().Bytes())!=a.Security.PeerPublicKey{return "",errors.New("remote key changed; cannot refresh old invitation")}
 raw,e=base64.StdEncoding.DecodeString(a.Security.PrivateKey);if e!=nil{return "",e}
 k,e=ecdh.X25519().NewPrivateKey(raw);if e!=nil{return "",e}
 b.Security.PeerPublicKey=base64.StdEncoding.EncodeToString(k.PublicKey().Bytes());b.Security.PSK=a.Security.PSK
 b.Network.LocalIP,b.Network.RemoteIP=a.Network.RemoteIP,a.Network.LocalIP
 b.Tunnel=a.Tunnel;b.Tunnel.LocalAddr,b.Tunnel.RemoteAddr=a.Tunnel.RemoteAddr,a.Tunnel.LocalAddr
 b.Profile=a.Profile;b.MSS=a.MSS
 if e=Validate(b);e!=nil{return "",e};return JoinLink(b)
}
// PeerAllowedIPs only controls WireGuard cryptokey routing; it never creates OS routes.
func PeerAllowedIPs(c Config) []string {
 if len(c.AllowedIPs)==0{return []string{"0.0.0.0/0"}}
 out:=append([]string{Inner(c.Tunnel.RemoteAddr)+"/32"},c.AllowedIPs...)
 return append(out,c.Routes...)
}
// NormalizeJoin accepts terminal-wrapped invitations and removes invisible
// formatting artifacts copied from terminal emulators. It never guesses data.
func NormalizeJoin(s string)string{
 return strings.Map(func(r rune)rune{if unicode.IsSpace(r)||r=='\u200b'||r=='\ufeff'||r=='\u00ad'{return -1};return r},s)
}
var ErrIncompleteInvitation=errors.New("Incomplete invitation: copy the entire Setup Link on A (press C) and paste again")
func decodeJoin(s string,checkExpiry bool)(Config,error){
 var i invitation
 s=NormalizeJoin(s)
 if len(s)>65536{return i.Config,errors.New("Invitation exceeds maximum length")}
 if s==""{return i.Config,errors.New("Paste a complete EchoGuard invitation")}
 if !strings.HasPrefix(s,"echoguard://"){return i.Config,errors.New("Invalid invitation: expected echoguard://")}
 payload:=strings.TrimPrefix(s,"echoguard://")
 payload=strings.TrimPrefix(payload,"join/") // legacy links
 if payload==""{return i.Config,ErrIncompleteInvitation}
 for _,r:=range payload{if !(r>='a'&&r<='z'||r>='A'&&r<='Z'||r>='0'&&r<='9'||r=='-'||r=='_'){return i.Config,errors.New("Invalid characters in invitation; copy only the complete Setup Link")}}
 if len(payload)%4==1{return i.Config,ErrIncompleteInvitation}
 b,e:=base64.RawURLEncoding.DecodeString(payload);if e!=nil{return i.Config,errors.New("Invalid invitation encoding; copy the full Setup Link again")}
 if len(b)==0||bytes.HasPrefix([]byte(inviteMagic),b){return i.Config,ErrIncompleteInvitation}
 if bytes.HasPrefix(b,[]byte(inviteMagic)){i,e=decodeInviteV2(b)}else{
  d:=json.NewDecoder(bytes.NewReader(b));d.DisallowUnknownFields();e=d.Decode(&i)
  if e==nil{var trailing any;if d.Decode(&trailing)!=io.EOF{return i.Config,errors.New("Unexpected data after invitation")};if i.Version!=1{return i.Config,errors.New("Unsupported legacy invitation")}}
 }
 if errors.Is(e,io.EOF)||errors.Is(e,io.ErrUnexpectedEOF){return i.Config,ErrIncompleteInvitation}
 if e!=nil{return i.Config,errors.New("Invalid or damaged invitation; generate a fresh Setup Link on A")}
 if i.Version!=1&&i.Version!=2||i.Config.Role!="server"{return i.Config,errors.New("Unsupported invitation")}
 if checkExpiry&&i.Expires<time.Now().Unix(){return i.Config,errors.New("Invitation expired; open a fresh Setup Link on A")}
 return i.Config,Validate(i.Config)
}
