package main

import(
 "bufio"
 "context"
 "encoding/json"
 "errors"
 "flag"
 "fmt"
 "io"
 "os"
 "os/exec"
 "os/signal"
 "path/filepath"
 "sort"
 "strconv"
 "strings"
 "syscall"
 "time"

 "github.com/LordDeveloper/echoguard/internal/config"
 "github.com/LordDeveloper/echoguard/internal/engine"
 "github.com/LordDeveloper/echoguard/internal/tui"
)
var version="dev"
var dir=config.Dir
var runtimeDir="/run/echoguard"
var input=bufio.NewReader(os.Stdin)
func ask(label,def string)string{
 fmt.Fprintf(os.Stderr,"%s [%s]: ",label,def);s,e:=input.ReadString('\n');if e!=nil&&len(s)==0{return def};s=strings.TrimSpace(s);if s==""{return def};return s
}
func namePath(name string)(string,error){if !config.NameRE.MatchString(name)||name=="config"{return "",errors.New("invalid tunnel name")};return filepath.Join(dir,name+".yaml"),nil}
func read(name string)(config.Config,error){p,e:=namePath(name);if e!=nil{return config.Config{},e};return config.Read(p)}
func root()error{if os.Geteuid()!=0{return errors.New("run this command as root")};return nil}
func lockEdit(f func()error)error{
 if e:=root();e!=nil{return e};if e:=os.MkdirAll(dir,0700);e!=nil{return e}
 l,e:=os.OpenFile(filepath.Join(dir,".edit.lock"),os.O_CREATE|os.O_RDWR,0600);if e!=nil{return e};defer l.Close()
 if e=syscall.Flock(int(l.Fd()),syscall.LOCK_EX);e!=nil{return e};defer syscall.Flock(int(l.Fd()),syscall.LOCK_UN);return f()
}
func add(args []string)error{
 f:=flag.NewFlagSet("tunnel add",flag.ContinueOnError)
 name:=f.String("name","","tunnel name");local:=f.String("local","","A public IPv4");remote:=f.String("remote","","B public IPv4");iface:=f.String("interface","eth0","physical NIC on A");remoteIface:=f.String("remote-interface","eth0","physical NIC on B")
 a:=f.String("local-addr","10.250.98.1/30","inner A address");b:=f.String("remote-addr","10.250.98.2/30","inner B address");uid:=f.Int("uid",123,"Tutu UID");port:=f.Int("port",52997,"UDP port");profile:=f.String("profile","balanced","profile");mtu:=f.Int("mtu",0,"MTU override")
 if e:=f.Parse(args);e!=nil{return e};if f.NArg()!=0{return errors.New("unexpected positional argument")}
 if *name==""{*name=ask("Tunnel name","blu");*local=ask("A public IPv4",*local);*remote=ask("B public IPv4",*remote);*iface=ask("A physical device",*iface);*remoteIface=ask("B physical device",*remoteIface);*a=ask("A inner CIDR",*a);*b=ask("B inner CIDR",*b);u,e:=strconv.Atoi(ask("UID",strconv.Itoa(*uid)));if e!=nil{return e};*uid=u;p,e:=strconv.Atoi(ask("UDP port",strconv.Itoa(*port)));if e!=nil{return e};*port=p;*profile=ask("Profile",*profile)}
 pf,ok:=config.Profiles[*profile];if !ok{return errors.New("unknown profile")};if *mtu==0{*mtu=pf.MTU}
 ca,cb,e:=config.Pair(config.Config{Name:*name,Enabled:true,Network:config.Network{Interface:*iface,LocalIP:*local,RemoteIP:*remote},Tunnel:config.Tunnel{LocalAddr:*a,RemoteAddr:*b,UID:*uid,Port:*port,MTU:*mtu,Keepalive:pf.Keepalive},Profile:*profile})
 if e!=nil{return e}
 cb.Network.Interface=*remoteIface;if e=config.Validate(cb);e!=nil{return e}
 link,e:=config.JoinLink(cb);if e!=nil{return e}
 e=lockEdit(func()error{
  path,e:=namePath(ca.Name);if e!=nil{return e};if _,e=os.Lstat(path);!os.IsNotExist(e){return errors.New("tunnel config already exists or is inaccessible")}
  invitation:=filepath.Join(dir,"state",ca.Name+".join")
  if e=config.Atomic(invitation,[]byte(link+"\n"),true);e!=nil{return e}
  if e=config.Write(dir,ca,true);e!=nil{_ = os.Remove(invitation);return e};return nil
 })
 if e!=nil{return e}
 fmt.Printf("Configured %s. Apply is asynchronous; use 'echoguard status'.\nOn B: run 'echoguard join' and paste the private invitation (valid 24h):\n%s\n",ca.Name,link)
 return nil
}
func join(args []string)error{
 var link string
 if len(args)==0{link=ask("Paste private join link","")}else if len(args)==1&&args[0]=="--stdin"{b,e:=io.ReadAll(io.LimitReader(os.Stdin,65537));if e!=nil{return e};link=strings.TrimSpace(string(b))}else if len(args)==1{link=args[0]}else{return errors.New("usage: echoguard join [--stdin]")}
 c,e:=config.DecodeJoin(link);if e!=nil{return e};if e=lockEdit(func()error{return config.Write(dir,c,true)});e!=nil{return e};fmt.Println("Joined",c.Name,"— daemon will apply the config");return nil
}
func withName(args []string)(string,error){if len(args)==0{n:=ask("Tunnel name","");if n==""{return "",errors.New("name required")};return n,nil};if len(args)!=1{return "",errors.New("provide one tunnel name")};return args[0],nil}
func tunnel(args []string)error{
 if len(args)==0{return errors.New("tunnel add|list|start|stop|restart|delete|edit|join-link|diagnose")}
 cmd:=args[0];args=args[1:]
 switch cmd{
 case "add":return add(args)
 case "list":return show(false)
 case "start","stop","restart","edit","delete","join-link","diagnose":
  if cmd=="delete"&&len(args)==2&&args[1]=="--yes"{p,e:=namePath(args[0]);if e!=nil{return e};return lockEdit(func()error{if e=os.Remove(p);e!=nil{return e};_ = os.Remove(filepath.Join(dir,"state",args[0]+".join"));return nil})}
  name,e:=withName(args);if e!=nil{return e};p,e:=namePath(name);if e!=nil{return e}
  switch cmd{
  case "join-link":b,e:=os.ReadFile(filepath.Join(dir,"state",name+".join"));if e!=nil{return e};if _,e=config.DecodeJoin(strings.TrimSpace(string(b)));e!=nil{return e};fmt.Print(string(b));return nil
  case "diagnose":return diagnose(name)
  case "edit":
   if e=root();e!=nil{return e};if _,e=read(name);e!=nil{return e}
   editor:=strings.Fields(os.Getenv("EDITOR"));if len(editor)==0{editor=[]string{"nano"}}
   c:=exec.Command(editor[0],append(editor[1:],p)...);c.Stdin=os.Stdin;c.Stdout=os.Stdout;c.Stderr=os.Stderr;return c.Run()
  case "delete":if ask("Type tunnel name to confirm deletion","")!=name{return errors.New("cancelled")};return tunnel([]string{"delete",name,"--yes"})
  default:return lockEdit(func()error{c,e:=read(name);if e!=nil{return e};switch cmd{case "start":c.Enabled=true;case "stop":c.Enabled=false;case "restart":if !c.Enabled{return errors.New("tunnel disabled; start it first")};return os.Chtimes(p,time.Now(),time.Now())};return config.Write(dir,c,false)})
  }
 default:return errors.New("unknown tunnel command")
 }
}
func ports(args []string)error{
 if len(args)==0{return errors.New("port add|edit|remove|list|clear")}
 cmd:=args[0];args=args[1:]
 if cmd=="menu"{n:=ask("Tunnel name","");action:=ask("Action (list/add/edit/remove/clear)","list");if action=="list"||action=="clear"{return ports([]string{action,n})};m:=ask("Mapping expression","");if action=="edit"{return ports([]string{action,n,m,ask("Replacement mapping","")})};return ports([]string{action,n,m})}
 if len(args)<1{return errors.New("tunnel name required")};name:=args[0];args=args[1:]
 if cmd=="list"{c,e:=read(name);if e!=nil{return e};for _,m:=range c.Ports{fmt.Println(m)};return nil}
 return lockEdit(func()error{
  c,e:=read(name);if e!=nil{return e}
  switch cmd{
  case "add":if len(args)==0{return errors.New("mapping required")};c.Ports=append(c.Ports,args...)
  case "edit","remove":
   if (cmd=="edit"&&len(args)!=2)||(cmd=="remove"&&len(args)!=1){return errors.New("provide exact old mapping and replacement for edit")}
   found:=false;for n,m:=range c.Ports{if m==args[0]{found=true;if cmd=="edit"{c.Ports[n]=args[1]}else{c.Ports=append(c.Ports[:n],c.Ports[n+1:]...)};break}};if !found{return errors.New("exact mapping not found")}
  case "clear":if len(args)!=0{return errors.New("unexpected argument")};c.Ports=nil
  default:return errors.New("unknown port command")
  }
  return config.Write(dir,c,false)
 })
}
func show(asJSON bool)error{
 s,e:=engine.ReadStatus(runtimeDir);if e!=nil{return fmt.Errorf("daemon status unavailable: %w",e)}
 sort.Slice(s,func(i,j int)bool{return s[i].Name<s[j].Name})
 if asJSON{b,_:=json.MarshalIndent(s,"","  ");fmt.Println(string(b));return nil}
 fmt.Printf("%-15s %-10s %-20s %-20s %-10s %-10s\n","TUNNEL","STATUS","LOCAL","REMOTE","RX bytes","TX bytes")
 for _,v:=range s{fmt.Printf("%-15s %-10s %-20s %-20s %-10d %-10d\n",v.Name,v.Status,v.Local,v.Remote,v.RX,v.TX);fmt.Printf("  UID=%d PORT=%d MTU=%d mappings=%d",v.UID,v.Port,v.MTU,v.Mappings);if v.LastHandshake>0{fmt.Printf(" last-handshake=%s",time.Since(time.Unix(v.LastHandshake,0)).Round(time.Second))};fmt.Println();if v.Error!=""{fmt.Println("  ",v.Error)}}
 return nil
}
func diagnose(name string)error{
 c,e:=read(name);if e!=nil{return e};r:=engine.Exec{}
 for _,a:=range [][]string{{"wg","show",name},{"tuctl","status"},{"ip","-4","route","get",c.Network.RemoteIP,"from",c.Network.LocalIP},{"tc","-s","filter","show","dev",c.Network.Interface,"ingress"},{"tc","-s","filter","show","dev",c.Network.Interface,"egress"},{"ethtool","-k",c.Network.Interface}}{fmt.Println("===",strings.Join(a," "),"===");s,e:=r.Run(a[0],a[1:]...);fmt.Print(s);if e!=nil{fmt.Println(e)}}
 fmt.Printf("Capture: tcpdump -ni %s 'host %s and (icmp and icmp[1] = %d)'\n",c.Network.Interface,c.Network.RemoteIP,c.Tunnel.UID)
 return nil
}
func doctor()error{
 fmt.Println("EchoGuard",version)
 for _,b:=range []string{"ip","wg","tuctl","tc","ss","ethtool","systemctl"}{p,e:=exec.LookPath(b);if e!=nil{fmt.Println("MISSING",b)}else{fmt.Println("OK",b,p)}}
 if _,e:=os.Stat("/sys/module/tutu_csum_fixup");e!=nil{fmt.Println("Checksum fixup module not loaded; check outbound ICMP checksum. Do not disable offloading on a production NIC without approval.")}else{fmt.Println("Checksum fixup module loaded")}
 _,_=fmt.Fprintln(os.Stdout,"Tutu/daemon status:")
 r:=engine.Exec{};s,e:=r.Run("tuctl","status");fmt.Print(s);if e!=nil{fmt.Println(e)};return show(false)
}
func service(args []string)error{
 if len(args)==0||args[0]=="menu"{args=[]string{ask("Service action (status/start/stop/restart)","status")}}
 if e:=root();e!=nil{return e};if len(args)!=1{return errors.New("invalid service action")}
 switch args[0]{case "status","start","stop","restart":default:return errors.New("invalid action")}
 c:=exec.Command("systemctl",args[0],"echoguard.service","--no-pager");c.Stdout=os.Stdout;c.Stderr=os.Stderr;return c.Run()
}
func run(a []string)error{
 if len(a)==0{return tui.Run(runtimeDir,version)}
 switch a[0]{
 case "--version","version":fmt.Println("echoguard",version);return nil
 case "daemon":if e:=root();e!=nil{return e};ctx,cancel:=signal.NotifyContext(context.Background(),syscall.SIGTERM,syscall.SIGINT);defer cancel();return (&engine.Daemon{Dir:dir,Runtime:runtimeDir,Runner:engine.Exec{}}).Run(ctx)
 case "tunnel":return tunnel(a[1:])
 case "join":return join(a[1:])
 case "port":return ports(a[1:])
 case "status","stats":return show(len(a)>1&&a[1]=="--json")
 case "doctor":return doctor()
 case "service":return service(a[1:])
 case "help","--help","-h":fmt.Println("echoguard [tunnel|join|port|status|stats|doctor|service|version]");return nil
 default:return errors.New("unknown command; use echoguard help")
 }
}
func main(){if s:=os.Getenv("ECHOGUARD_CONFIG_DIR");s!=""{dir=s};if s:=os.Getenv("ECHOGUARD_RUNTIME_DIR");s!=""{runtimeDir=s};if e:=run(os.Args[1:]);e!=nil{fmt.Fprintln(os.Stderr,"Error:",e);os.Exit(1)}}
