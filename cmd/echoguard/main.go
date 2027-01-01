package main

import(
 "bufio"
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "net/netip"
 "regexp"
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
 if def==""{fmt.Fprintf(os.Stderr,"%s: ",label)}else{fmt.Fprintf(os.Stderr,"%s [%s]: ",label,def)};s,e:=input.ReadString('\n');if e!=nil&&len(s)==0{return def};s=strings.TrimSpace(s);if s==""{return def};return s
}
func confirm(label string)bool{answer:=strings.ToLower(ask(label+" (y/N)",""));return answer=="y"||answer=="yes"}
func namePath(name string)(string,error){if !config.NameRE.MatchString(name)||name=="config"{return "",errors.New("invalid tunnel name")};return filepath.Join(dir,name+".yaml"),nil}
func read(name string)(config.Config,error){p,e:=namePath(name);if e!=nil{return config.Config{},e};return config.Read(p)}
func root()error{if os.Geteuid()!=0{return errors.New("run this command as root")};return nil}
func lockEdit(f func()error)error{
 if e:=root();e!=nil{return e};if e:=os.MkdirAll(dir,0700);e!=nil{return e}
 l,e:=os.OpenFile(filepath.Join(dir,".edit.lock"),os.O_CREATE|os.O_RDWR,0600);if e!=nil{return e};defer l.Close()
 if e=syscall.Flock(int(l.Fd()),syscall.LOCK_EX);e!=nil{return e};defer syscall.Flock(int(l.Fd()),syscall.LOCK_UN);return f()
}
func existingConfigs() []config.Config {
 entries,_:=os.ReadDir(dir);var configs []config.Config
 for _,ent:=range entries{if ent.IsDir()||!strings.HasSuffix(ent.Name(),".yaml"){continue};if c,e:=config.Read(filepath.Join(dir,ent.Name()));e==nil{configs=append(configs,c)}}
 return configs
}
func wizardDefaults()(config.Suggestions,error){
 names:=map[string]bool{};uids:=map[int]bool{};ports:=map[int]bool{};var nets []netip.Prefix
 for _,c:=range existingConfigs(){names[c.Name]=true;uids[c.Tunnel.UID]=true;ports[c.Tunnel.Port]=true;if p,e:=netip.ParsePrefix(c.Tunnel.LocalAddr);e==nil{nets=append(nets,p.Masked())}}
 entries,_:=os.ReadDir(dir);for _,ent:=range entries{if strings.HasSuffix(ent.Name(),".yaml"){names[strings.TrimSuffix(ent.Name(),".yaml")]=true}}
 r:=engine.Exec{}
 if b,e:=r.Run("ip","-j","link","show");e==nil{var links []struct{IfName string `json:"ifname"`};if json.Unmarshal([]byte(b),&links)==nil{for _,l:=range links{names[l.IfName]=true}}}
 b,e:=r.Run("ip","-j","-4","route","show","table","all");if e!=nil{return config.Suggestions{},e}
 var routes []struct{Dst string `json:"dst"`};if e=json.Unmarshal([]byte(b),&routes);e!=nil{return config.Suggestions{},e}
 for _,rt:=range routes{if rt.Dst==""||rt.Dst=="default"{continue};if p,e:=netip.ParsePrefix(rt.Dst);e==nil{if p.Bits()>0{nets=append(nets,p.Masked())}}else if a,e:=netip.ParseAddr(rt.Dst);e==nil&&a.Is4(){nets=append(nets,netip.PrefixFrom(a,32))}}
 if b,e:=r.Run("tuctl","status");e==nil{re:=regexp.MustCompile(`UID:\s*([0-9]+)`);for _,m:=range re.FindAllStringSubmatch(b,-1){n,_:=strconv.Atoi(m[1]);uids[n]=true};re=regexp.MustCompile(`(?:Dport|Port):\s*([0-9]+)`);for _,m:=range re.FindAllStringSubmatch(b,-1){n,_:=strconv.Atoi(m[1]);ports[n]=true}}
 if b,e:=os.ReadFile("/etc/tutuicmptunnel/uids");e==nil{for _,line:=range strings.Split(string(b),"\n"){f:=strings.Fields(line);if len(f)>1{n,e:=strconv.Atoi(f[0]);if e==nil{uids[n]=true}}}}
 return config.Suggest(names,uids,ports,nets,func(p int)bool{b,e:=r.Run("ss","-H","-lun","sport","=",":"+strconv.Itoa(p));return e!=nil||strings.TrimSpace(b)!=""})
}
func localIPHint(remote,iface string)string{
 r:=engine.Exec{};if !config.IPv4(remote){return ""}
 b,e:=r.Run("ip","-j","-4","route","get",remote);if e!=nil{return ""}
 var rs []struct{Dev string `json:"dev"`;Src string `json:"prefsrc"`}
 if json.Unmarshal([]byte(b),&rs)==nil&&len(rs)>0&&rs[0].Dev==iface{return rs[0].Src};return ""
}
func checkPairConflicts(c config.Config)error{
 p:=netip.MustParsePrefix(c.Tunnel.LocalAddr).Masked()
 for _,other:=range existingConfigs(){q,e:=netip.ParsePrefix(other.Tunnel.LocalAddr);if other.Tunnel.UID==c.Tunnel.UID||other.Tunnel.Port==c.Tunnel.Port||(e==nil&&q.Overlaps(p)){return fmt.Errorf("UID, port or subnet conflicts with saved tunnel %s",other.Name)}}
 return nil
}
func add(args []string)error{
 if len(args)!=0{return errors.New("use the interactive Create tunnel wizard")}
 if e:=root();e!=nil{return e}
 def,e:=wizardDefaults();if e!=nil{return e}
 w,e:=tui.CreateWizard(def,localIPHint,tui.HeaderInfo(dir,runtimeDir,version));if errors.Is(e,tui.ErrCancelled){return nil};if e!=nil{return e}
 return saveWizard(w,true)
}
func saveWizard(w tui.WizardResult,show bool)error{
 if e:=root();e!=nil{return e}
 p,ok:=config.Profiles[w.Profile];if !ok{return errors.New("unknown profile")}
 if w.Profile!="custom"{w.MTU,w.Keepalive,w.MSS=p.MTU,p.Keepalive,"auto"}
 a,b,e:=config.SubnetPair(w.Subnet);if e!=nil{return e}
 ca,cb,e:=config.Pair(config.Config{Name:w.Name,Enabled:true,Network:config.Network{Interface:w.Interface,LocalIP:w.Local,RemoteIP:w.Remote},Tunnel:config.Tunnel{LocalAddr:a,RemoteAddr:b,UID:w.UID,Port:w.Port,MTU:w.MTU,Keepalive:w.Keepalive},Profile:w.Profile,MSS:w.MSS})
 if e!=nil{return e}
 cb.Network.Interface=w.RemoteInterface;cb.Exit=w.Exit;if e=config.Validate(cb);e!=nil{return e}
 link,e:=config.JoinLink(cb);if e!=nil{return e}
 e=lockEdit(func()error{
  path,e:=namePath(ca.Name);if e!=nil{return e};if _,e=os.Lstat(path);!os.IsNotExist(e){return errors.New("tunnel config already exists or is inaccessible")}
  if e=checkPairConflicts(ca);e!=nil{return e}
  invitation:=filepath.Join(dir,"state",ca.Name+".join")
  if e=config.Atomic(invitation,[]byte(link+"\n"),true);e!=nil{return e}
  if e=config.Write(dir,ca,true);e!=nil{_ = os.Remove(invitation);return e};return nil
 })
 if e!=nil{return e}
 if !show{return json.NewEncoder(os.Stdout).Encode(struct{Name,Link string}{ca.Name,link})}
 return tui.ShowLink(ca.Name,link,tui.HeaderInfo(dir,runtimeDir,version))
}
func setupLink(name string,pause bool)error{
 var link string
 e:=lockEdit(func()error{
  a,e:=read(name);if e!=nil{return e};if a.Role!="client"{return errors.New("Setup Link is only stored on the creating (A) server")}
  p:=filepath.Join(dir,"state",name+".join")
  b,e:=os.ReadFile(p);if e!=nil{return e};link,e=config.RefreshJoin(strings.TrimSpace(string(b)),a);if e!=nil{return e}
  return config.Atomic(p,[]byte(link+"\n"),false)
 })
 if e!=nil{return e};if pause{return tui.ShowLink(name,link,tui.HeaderInfo(dir,runtimeDir,version))};fmt.Println(link);return nil
}
func join(args []string)error{
 var link string
 if len(args)==0{var e error;link,e=tui.PromptLink(tui.HeaderInfo(dir,runtimeDir,version));if errors.Is(e,tui.ErrCancelled){return nil};if e!=nil{return e}}else if len(args)==1&&args[0]=="--stdin"{b,e:=io.ReadAll(io.LimitReader(os.Stdin,65537));if e!=nil{return e};link=strings.TrimSpace(string(b))}else if len(args)==1{link=args[0]}else{return errors.New("usage: echoguard join [--stdin]")}
 c,e:=config.DecodeJoin(link);if e!=nil{return e};if c.Exit{if len(args)!=0{return errors.New("join with Internet exit requires interactive Join tunnel confirmation")};answer,e:=tui.ConfirmExit(tui.HeaderInfo(dir,runtimeDir,version));if errors.Is(e,tui.ErrCancelled){return nil};if e!=nil{return e};c.Exit=answer};return saveJoined(c)
}
func withName(args []string)(string,error){if len(args)==0{n:=ask("Tunnel name","");if n==""{return "",errors.New("name required")};return n,nil};if len(args)!=1{return "",errors.New("provide one tunnel name")};return args[0],nil}
func tunnel(args []string)error{
 if len(args)==0{return errors.New("tunnel list|status|start|stop|restart|delete|edit|format|repair-interface|endpoint|mss|join-link|diagnose|exit")}
 cmd:=args[0];args=args[1:]
 switch cmd{
 case "list":return show(false)
 case "mss":if len(args)!=2{return errors.New("usage: echoguard tunnel mss NAME auto|off|BYTES")};return setMSS(args[0],args[1])
 case "endpoint":if len(args)!=2{return errors.New("usage: echoguard tunnel endpoint NAME B_IPV4")};return setEndpoint(args[0],args[1])
 case "status","start","stop","restart","edit","format","repair-interface","delete","join-link","diagnose","exit":
  if cmd=="delete"&&len(args)==2&&args[1]=="--yes"{p,e:=namePath(args[0]);if e!=nil{return e};return lockEdit(func()error{if e=os.Remove(p);e!=nil{return e};_ = os.Remove(filepath.Join(dir,"state",args[0]+".join"));_ = os.Remove(filepath.Join(dir,"state",args[0]+".error.json"));return nil})}
  name,e:=withName(args);if e!=nil{return e};p,e:=namePath(name);if e!=nil{return e}
  switch cmd{
  case "status":return tunnelStatus(name)
  case "repair-interface":return repairInterface(name)
  case "format":return lockEdit(func()error{
   c,e:=read(name);if e!=nil{return e};b,e:=config.Format(c);if e!=nil{return e};old,e:=os.ReadFile(p);if e!=nil{return e}
   if bytes.Equal(old,b){fmt.Println("Configuration already formatted.");return nil}
   if e=config.Atomic(p,b,false);e!=nil{return e}
   fmt.Println("Configuration formatted. The daemon will reapply this tunnel.");return nil
  })
  case "join-link":return setupLink(name,false)
  case "exit":return lockEdit(func()error{c,e:=read(name);if e!=nil{return e};def:="yes";if c.Exit{def="no"};answer:=strings.ToLower(ask("Enable Internet exit (SNAT + global IPv4 forwarding; yes/no)",def));if answer!="yes"&&answer!="no"{return errors.New("answer yes or no")};c.Exit=answer=="yes";return config.Write(dir,c,false)})
  case "diagnose":return diagnose(name)
  case "edit":
   if e=root();e!=nil{return e};if _,e=read(name);e!=nil{return e}
   editor:=strings.Fields(os.Getenv("EDITOR"));if len(editor)==0{editor=[]string{"nano"}}
   c:=exec.Command(editor[0],append(editor[1:],p)...);c.Stdin=os.Stdin;c.Stdout=os.Stdout;c.Stderr=os.Stderr;return c.Run()
  case "delete":if !confirm("Delete tunnel "+name+" and its saved configuration?"){return nil};return tunnel([]string{"delete",name,"--yes"})
  default:return lockEdit(func()error{c,e:=read(name);if e!=nil{return e};switch cmd{case "start":c.Enabled=true;case "stop":c.Enabled=false;case "restart":if !c.Enabled{return errors.New("tunnel disabled; start it first")};return os.Chtimes(p,time.Now(),time.Now())};return config.Write(dir,c,false)})
  }
 default:return errors.New("unknown tunnel command")
 }
}
func ports(args []string)error{
 if len(args)==0{return errors.New("port add|edit|remove|list|clear")}
 cmd:=args[0];args=args[1:]
 if cmd=="menu"{n:=ask("Tunnel name","");action:=ask("Action (list/add/edit/remove/clear)","list");if action=="list"||action=="clear"{if action=="clear"&&!confirm("Clear all port mappings for "+n+"?"){return nil};return ports([]string{action,n})};m:=ask("Mapping expression","");if action=="edit"{return ports([]string{action,n,m,ask("Replacement mapping","")})};return ports([]string{action,n,m})}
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
 for _,v:=range s{fmt.Printf("%-15s %-10s %-20s %-20s %-10d %-10d\n",v.Name,v.Status,v.Local,v.Remote,v.RX,v.TX);fmt.Printf("  UID=%d PORT=%d MTU=%d mappings=%d",v.UID,v.Port,v.MTU,v.Mappings);if v.LastHandshake>0{fmt.Printf(" last-handshake=%s",time.Since(time.Unix(v.LastHandshake,0)).Round(time.Second))};fmt.Println();if v.Error!=""{fmt.Println("  Current error:",v.Error)};if v.LastError!=""&&v.LastError!=v.Error{fmt.Println("  Last error:",v.LastError)};if v.LastErrorAt>0{fmt.Println("  Last error time:",time.Unix(v.LastErrorAt,0).Format(time.RFC3339))}}
 return nil
}
func tunnelStatus(name string)error{
 states,e:=engine.ReadStatus(runtimeDir)
 if e==nil{for _,s:=range states{if s.Name==name{b,e:=json.MarshalIndent(s,"","  ");if e!=nil{return e};fmt.Println(string(b));return nil}}}
 c,e:=read(name);if e!=nil{return e}
 status:="not applied";if !c.Enabled{status="stopped"}
 s:=engine.State{Name:name,Status:status,Role:c.Role,Local:c.Tunnel.LocalAddr,Remote:c.Tunnel.RemoteAddr,Outer:c.Network.RemoteIP,LocalPublic:c.Network.LocalIP,PhysicalInterface:c.Network.Interface,UID:c.Tunnel.UID,Port:c.Tunnel.Port,MTU:c.Tunnel.MTU,MSS:c.MSS,Error:"No daemon runtime status available"}
 if b,e:=os.ReadFile(filepath.Join(dir,"state",name+".error.json"));e==nil{var h struct{Message string `json:"message"`;At int64 `json:"at"`};if json.Unmarshal(b,&h)==nil{s.LastError=h.Message;s.LastErrorAt=h.At}}
 b,e:=json.MarshalIndent(s,"","  ");if e!=nil{return e};fmt.Println(string(b));return nil
}
func updateEchoGuard(interactive bool)error{
 if e:=root();e!=nil{return e}
 if interactive&&!confirm("Update EchoGuard? The service may restart."){return nil}
 tmp,e:=os.MkdirTemp("","echoguard-update-");if e!=nil{return e};defer os.RemoveAll(tmp)
 installer:=filepath.Join(tmp,"install.sh")
 download:=exec.Command("curl","-fLS","--retry","3","--connect-timeout","15","--max-time","120","https://raw.githubusercontent.com/LordDeveloper/echoguard/master/install.sh","-o",installer)
 download.Stdout=os.Stdout;download.Stderr=os.Stderr
 if e=download.Run();e!=nil{return fmt.Errorf("download installer: %w",e)}
 cmd:=exec.Command("bash",installer)
 for _,v:=range os.Environ(){if !strings.HasPrefix(v,"ECHOGUARD_VERSION=")&&!strings.HasPrefix(v,"ECHOGUARD_UPDATE_FROM=")&&!strings.HasPrefix(v,"ECHOGUARD_MENU_HANDOFF="){cmd.Env=append(cmd.Env,v)}}
 cmd.Env=append(cmd.Env,"ECHOGUARD_UPDATE_FROM="+version,"ECHOGUARD_VERSION=latest","ECHOGUARD_MENU_HANDOFF=parent")
 cmd.Stdin=os.Stdin;cmd.Stdout=os.Stdout;cmd.Stderr=os.Stderr
 e=cmd.Run()
 if e!=nil{
  fmt.Fprintln(os.Stderr,"Update failed:",e)
  if !interactive{fmt.Fprint(os.Stderr,"Press Enter to return to the menu...");_,_=input.ReadString('\n')}
  return e
 }
 if interactive{return tui.ErrUpdated}
 return nil
}
func diagnose(name string)error{
 sections,e:=diagnosticSections(name);if e!=nil{return e}
 for _,line:=range tui.DiagnosticLines(sections,100){fmt.Println(line)}
 return nil
}
func doctor()error{
 fmt.Println("EchoGuard",version)
 for _,b:=range []string{"ip","wg","tuctl","tc","ss","ethtool","nft","sysctl","systemctl"}{p,e:=exec.LookPath(b);if e!=nil{fmt.Println("MISSING",b)}else{fmt.Println("OK",b,p)}}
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
func reopenMenu(e error)error{
 if !errors.Is(e,tui.ErrUpdated){return e}
 if os.Getenv("ECHOGUARD_NO_MENU")=="1"{return nil}
 for _,f:=range []*os.File{os.Stdin,os.Stdout}{st,x:=f.Stat();if x!=nil||st.Mode()&os.ModeCharDevice==0{return nil}}
 path:="/usr/local/sbin/echoguard"
 return syscall.Exec(path,[]string{path},os.Environ())
}
func joinConfirmed()error{
 if e:=root();e!=nil{return e}
 stage:=func(n int){fmt.Printf("%s%d\n",tui.JoinStagePrefix,n)}
 stage(1)
 var req struct{Link string;Exit bool}
 if e:=json.NewDecoder(io.LimitReader(os.Stdin,131072)).Decode(&req);e!=nil{return errors.New("Incomplete join request; paste the full invitation again")}
 c,e:=config.DecodeJoin(req.Link);if e!=nil{return e}
 c.Exit=c.Exit&&req.Exit
 return saveJoinedProgress(c,stage)
}
func saveJoined(c config.Config)error{return saveJoinedProgress(c,nil)}
func saveJoinedProgress(c config.Config,stage func(int))error{
 if e:=root();e!=nil{return e}
 if stage!=nil{stage(2)}
 resolved,e:=engine.ResolveJoinInterface(c,engine.Exec{});if e!=nil{return e}
 if stage!=nil{stage(3)}
 saved:=time.Now()
 if e=lockEdit(func()error{if e:=checkPairConflicts(resolved);e!=nil{return e};return config.Write(dir,resolved,true)});e!=nil{return e}
 fmt.Printf("Configuration saved: %s — local IPv4 %s on %s\n",resolved.Name,resolved.Network.LocalIP,resolved.Network.Interface)
 if stage==nil{fmt.Println("Daemon will apply the config.");return nil}
 stage(4)
 if !resolved.Enabled{fmt.Println("Tunnel saved in stopped state.");return nil}
 // Reconciliation is asynchronous; use a bounded wait, never claim a
 // successful handshake just because the YAML was written.
 deadline:=time.Now().Add(12*time.Second)
 for time.Now().Before(deadline){
  if f,e:=os.Stat(engine.StatusFile(runtimeDir));e==nil&&!f.ModTime().Before(saved){
   if states,e:=engine.ReadStatus(runtimeDir);e==nil{
    for _,s:=range states{
     if s.Name!=resolved.Name||s.Role!=resolved.Role||s.Local!=resolved.Tunnel.LocalAddr||s.Outer!=resolved.Network.RemoteIP||s.UID!=resolved.Tunnel.UID{continue}
     switch s.Status{
     case "error","invalid":return fmt.Errorf("Configuration saved, but daemon apply failed: %s",s.Error)
     case "running":fmt.Println("Tunnel applied; handshake established.");return nil
     case "waiting","stale":fmt.Println("Tunnel applied; waiting for a fresh handshake. Check Tunnel status.");return nil
     }
    }
   }
  }
  time.Sleep(500*time.Millisecond)
 }
 fmt.Println("Configuration saved; daemon apply still pending. Check Tunnel status for the final result.")
 return nil
}
func repairInterface(name string)error{
 return lockEdit(func()error{
  c,e:=read(name);if e!=nil{return e}
  if c.Role!="server"{return errors.New("Repair interface is only for the joining server B")}
  resolved,e:=engine.ResolveJoinInterface(c,engine.Exec{});if e!=nil{return e}
  if resolved.Network.Interface==c.Network.Interface{fmt.Printf("Interface %s already matches local IPv4 %s and peer route. No changes made.\n",c.Network.Interface,c.Network.LocalIP);return nil}
  if e=config.Write(dir,resolved,false);e!=nil{return e}
  fmt.Printf("Updated %s: %s → %s (local IPv4 %s unchanged). Daemon will reapply the tunnel.\n",name,c.Network.Interface,resolved.Network.Interface,c.Network.LocalIP)
  return nil
 })
}
func setExitNoninteractive(name,value string)error{
 if value!="yes"&&value!="no"{return errors.New("invalid exit selection")}
 return lockEdit(func()error{c,e:=read(name);if e!=nil{return e};c.Exit=value=="yes";return config.Write(dir,c,false)})
}
func run(a []string)error{
 if len(a)==0{return reopenMenu(tui.Run(dir,runtimeDir,version))}
 switch a[0]{
 case "__create":return add(a[1:])
 case "__defaults":if e:=root();e!=nil{return e};d,e:=wizardDefaults();if e!=nil{return e};return json.NewEncoder(os.Stdout).Encode(d)
 case "__save-create":var w tui.WizardResult;if e:=json.NewDecoder(io.LimitReader(os.Stdin,65536)).Decode(&w);e!=nil{return e};return saveWizard(w,false)
 case "__join-confirmed":return joinConfirmed()
 case "__diagnose-json":if len(a)!=2{return errors.New("tunnel name required")};sections,e:=diagnosticSections(a[1]);if e!=nil{return e};return json.NewEncoder(os.Stdout).Encode(sections)
 case "__set-exit":if len(a)!=3{return errors.New("invalid exit command")};return setExitNoninteractive(a[1],a[2])
 case "__update":return updateEchoGuard(false)
 case "update":return reopenMenu(updateEchoGuard(true))
 case "__setup-link":if len(a)!=2{return errors.New("tunnel name required")};return setupLink(a[1],true)
 case "--version","version":fmt.Println("echoguard",version);return nil
 case "daemon":if e:=root();e!=nil{return e};ctx,cancel:=signal.NotifyContext(context.Background(),syscall.SIGTERM,syscall.SIGINT);defer cancel();return (&engine.Daemon{Dir:dir,Runtime:runtimeDir,Runner:engine.Exec{}}).Run(ctx)
 case "tunnel":return tunnel(a[1:])
 case "join":return join(a[1:])
 case "port":return ports(a[1:])
 case "status","stats":return show(len(a)>1&&a[1]=="--json")
 case "doctor":return doctor()
 case "service":return service(a[1:])
 case "help","--help","-h":fmt.Println("echoguard [tunnel|join|port|status|stats|doctor|service|update|version]");return nil
 default:return errors.New("unknown command; use echoguard help")
 }
}
func main(){if s:=os.Getenv("ECHOGUARD_CONFIG_DIR");s!=""{dir=s};if s:=os.Getenv("ECHOGUARD_RUNTIME_DIR");s!=""{runtimeDir=s};if e:=run(os.Args[1:]);e!=nil{fmt.Fprintln(os.Stderr,"Error:",e);os.Exit(1)}}
