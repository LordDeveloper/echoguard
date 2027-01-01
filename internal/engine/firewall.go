package engine

import (
 "errors"
 "fmt"
 "os/exec"
 "strconv"
 "strings"

 "github.com/LordDeveloper/echoguard/internal/config"
)

// The Tutu TC ingress program reconstructs IPv4 UDP before netfilter INPUT.
// Allow only the configured physical interface, peer IP, local IP and WG
// port. Do not match the source port: Tutu may preserve a NAT-rewritten ID.
func wireGuardInputRule(c config.Config)[]string{
 return []string{
  "-i",c.Network.Interface,
  "-s",c.Network.RemoteIP+"/32",
  "-d",c.Network.LocalIP+"/32",
  "-p","udp","--dport",strconv.Itoa(c.Tunnel.Port),
  "-m","comment","--comment","echoguard-managed:"+c.Name,
  "-j","ACCEPT",
 }
}
func wireGuardInputArgs(c config.Config,action string)[]string{
 args:=[]string{"-w","5","-t","filter",action,"INPUT"}
 if action=="-I"{args=append(args,"1")}
 return append(args,wireGuardInputRule(c)...)
}

// iptables -C returns status 1 when the exact rule is absent. Do not treat
// arbitrary command failures (permission, lock, unavailable table) as absence.
func ruleAbsent(output string,err error)bool{
 if err==nil{return false}
 message:=strings.ToLower(strings.TrimSpace(output))
 if strings.Contains(message,"does a matching rule exist in that chain"){return true}
 var exit *exec.ExitError
 return message==""&&errors.As(err,&exit)&&exit.ExitCode()==1
}

// WireGuardInputInstalled is read-only and used by diagnostics and ownership
// checks. A successful check alone cannot prove all native nft hooks accept.
func WireGuardInputInstalled(c config.Config,r interface{Run(string,...string)(string,error)})(bool,error){
 out,e:=r.Run("iptables",wireGuardInputArgs(c,"-C")...)
 if e==nil{return true,nil}
 if ruleAbsent(out,e){return false,nil}
 return false,fmt.Errorf("check managed WireGuard INPUT rule: %w",e)
}
func (i *Instance) setupWireGuardInput()error{
 c:=i.C
 exists,e:=WireGuardInputInstalled(c,i.R)
 if e!=nil{return e}
 if !exists{
  if e=i.run("iptables",wireGuardInputArgs(c,"-I")...);e!=nil{return fmt.Errorf("install managed WireGuard INPUT rule: %w",e)}
 }
 // An exact rule with our reserved comment is ours, including one left
 // behind by a crash. Never adopt/delete an operator's untagged rule.
 i.addCleanup(func()error{
  exists,e:=WireGuardInputInstalled(c,i.R);if e!=nil{return e};if !exists{return nil}
  if e=i.run("iptables",wireGuardInputArgs(c,"-D")...);e!=nil{return fmt.Errorf("remove managed WireGuard INPUT rule: %w",e)}
  return nil
 })
 return nil
}
