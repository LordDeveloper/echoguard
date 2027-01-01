package engine

import(
 "context"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "log"
 "os"
 "path/filepath"
 "strings"
 "syscall"
 "time"

 "github.com/LordDeveloper/echoguard/internal/config"
)
type fingerprint struct{Mtime int64; Size int64; Inode uint64; Hash [32]byte}
func signature(path string)(fingerprint,error){
 var f fingerprint
 fi,e:=os.Lstat(path);if e!=nil{return f,e}
 if !fi.Mode().IsRegular()||fi.Size()>1<<20{return f,fmt.Errorf("unsafe config file")}
 b,e:=os.ReadFile(path);if e!=nil{return f,e}
 f=fingerprint{Mtime:fi.ModTime().UnixNano(),Size:fi.Size(),Hash:sha256.Sum256(b)}
 if s,ok:=fi.Sys().(*syscall.Stat_t);ok{f.Inode=s.Ino};return f,nil
}
type record struct{ sig fingerprint; inst *Instance; err string; initialized bool; deleted bool; attempted config.Config; lastError errorHistory; reportedError string }
type Daemon struct{ Dir string; Runtime string; Runner Runner; records map[string]*record }
func(d *Daemon) Run(ctx context.Context)error{
 if e:=os.MkdirAll(d.Dir,0700);e!=nil{return e};if e:=os.MkdirAll(d.Runtime,0700);e!=nil{return e}
 lock,e:=os.OpenFile(filepath.Join(d.Runtime,"daemon.lock"),os.O_CREATE|os.O_RDWR,0600);if e!=nil{return e};defer lock.Close()
 if e=syscall.Flock(int(lock.Fd()),syscall.LOCK_EX|syscall.LOCK_NB);e!=nil{return fmt.Errorf("another daemon holds lock: %w",e)}
 defer syscall.Flock(int(lock.Fd()),syscall.LOCK_UN)
 d.records=map[string]*record{}
 defer func(){for _,r:=range d.records{if r.inst!=nil{if e:=r.inst.Close();e!=nil{log.Print(e)}}};_ = os.Remove(StatusFile(d.Runtime))}()
 tick:=time.NewTicker(time.Second);defer tick.Stop()
 for {d.reconcile();d.status();select{case<-ctx.Done():return nil;case<-tick.C:}}
}
func(d *Daemon) reconcile(){
 entries,e:=os.ReadDir(d.Dir);if e!=nil{log.Printf("scan: %v",e);return}
 seen:=map[string]bool{}
 for _,ent:=range entries{
  name:=strings.TrimSuffix(ent.Name(),".yaml")
  if !strings.HasSuffix(ent.Name(),".yaml")||name=="config"||!config.NameRE.MatchString(name)||ent.IsDir(){continue}
  seen[name]=true;path:=filepath.Join(d.Dir,ent.Name());r:=d.records[name]
  if r==nil{r=&record{};if b,e:=os.ReadFile(d.errorPath(name));e==nil{_ = json.Unmarshal(b,&r.lastError)};d.records[name]=r}
  sig,e:=signature(path);if e!=nil{r.err=e.Error();continue}
  if r.initialized&&sig==r.sig{continue}
  // A brief debounce: write/rename bursts resolve at the next poll.
  if time.Since(time.Unix(0,sig.Mtime))<300*time.Millisecond{continue}
  r.sig=sig;r.initialized=true
  c,e:=config.Read(path);if e!=nil{r.err="invalid configuration; previous runtime retained: "+e.Error();continue}
  r.attempted=c;r.err=""
  var old *config.Config
  if r.inst!=nil{
   prev:=r.inst.C;old=&prev
   if e=r.inst.Close();e!=nil{r.err="cleanup failed; manual diagnosis required: "+e.Error();r.inst=nil;continue};r.inst=nil
  }
  if !c.Enabled{continue}
  inst,e:=Start(c,d.Runner)
  if e!=nil{
   r.err=e.Error();log.Printf("%s: %v",name,e)
   if old!=nil{
    if restored,x:=Start(*old,d.Runner);x==nil{r.inst=restored;r.err="new config failed; previous runtime restored: "+r.err}else{r.err+="; rollback failed: "+x.Error()}
   }
   continue
  }
  r.inst=inst
  if b,e:=os.ReadFile(path);e==nil{_ = config.Atomic(filepath.Join(d.Dir,"backups",name+".last-good.yaml"),b,false)}
  log.Printf("%s: applied",name)
 }
 for name,r:=range d.records{
  if seen[name]{continue}
  if r.inst!=nil{if e:=r.inst.Close();e!=nil{r.err=e.Error();r.inst=nil;r.deleted=true;continue}}
  if !r.deleted{delete(d.records,name);_ = os.Remove(d.errorPath(name))}
 }
}
type errorHistory struct { Message string `json:"message"`; At int64 `json:"at"` }
func(d *Daemon) errorPath(name string)string{return filepath.Join(d.Dir,"state",name+".error.json")}
func(d *Daemon) rememberError(name string,r *record,s *State){
 if s.Error!=""&&s.Error!=r.reportedError{
  r.lastError=errorHistory{Message:s.Error,At:time.Now().Unix()}
  if b,e:=json.Marshal(r.lastError);e==nil{if e=config.Atomic(d.errorPath(name),b,false);e!=nil{log.Printf("%s: save error history: %v",name,e)}}
 }
 r.reportedError=s.Error
 s.LastError=r.lastError.Message;s.LastErrorAt=r.lastError.At
}
func(d *Daemon) status(){
 states:=[]State{}
 for name,r:=range d.records{
  var s State
  if r.inst!=nil{s=r.inst.Status()}else{
   c:=r.attempted
   s=State{Name:name,Status:"stopped",Role:c.Role,Local:c.Tunnel.LocalAddr,Remote:c.Tunnel.RemoteAddr,Outer:c.Network.RemoteIP,LocalPublic:c.Network.LocalIP,PhysicalInterface:c.Network.Interface,Port:c.Tunnel.Port,UID:c.Tunnel.UID,MTU:c.Tunnel.MTU,MSS:c.MSS,Mappings:len(c.Ports)}
  }
  if r.err!=""{if s.Error!=""{s.Error=r.err+"; "+s.Error}else{s.Error=r.err};if r.inst==nil{s.Status="error"}}
  s.CleanupFailed=r.deleted
  d.rememberError(name,r,&s)
  states=append(states,s)
 }
 b,e:=json.MarshalIndent(states,"","  ");if e==nil{if e=config.Atomic(StatusFile(d.Runtime),b,false);e!=nil{log.Print(e)}}
}
func ReadStatus(dir string)([]State,error){
 b,e:=os.ReadFile(StatusFile(dir));if e!=nil{return nil,e};var s []State;e=json.Unmarshal(b,&s);return s,e
}
