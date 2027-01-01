package engine

import (
 "errors"
 "reflect"
 "strings"
 "testing"

 "github.com/LordDeveloper/echoguard/internal/config"
)

func firewallTestConfig()config.Config{
 return config.Config{Name:"eg",Network:config.Network{Interface:"eth0",LocalIP:"159.69.211.195",RemoteIP:"5.160.145.117"},Tunnel:config.Tunnel{Port:51084}}
}
func TestWireGuardInputScope(t *testing.T){
 c:=firewallTestConfig()
 want:=[]string{"-w","5","-t","filter","-I","INPUT","1","-i","eth0","-s","5.160.145.117/32","-d","159.69.211.195/32","-p","udp","--dport","51084","-m","comment","--comment","echoguard-managed:eg","-j","ACCEPT"}
 if got:=wireGuardInputArgs(c,"-I");!reflect.DeepEqual(got,want){t.Fatalf("incorrect rule: %v",got)}
 if got:=wireGuardInputArgs(c,"-D");!reflect.DeepEqual(got,append([]string{"-w","5","-t","filter","-D","INPUT"},want[7:]...)){t.Fatalf("cleanup not exact: %v",got)}
}
func TestWireGuardInputAdoptsOnlyExactManagedRule(t *testing.T){
 for _,existing:=range []bool{false,true}{
  h:=&mockHost{inputRule:existing};i:=&Instance{C:firewallTestConfig(),R:h}
  if e:=i.setupWireGuardInput();e!=nil{t.Fatal(e)}
  if !h.inputRule{t.Fatal("rule not installed")}
  if exists:=strings.Contains(strings.Join(h.calls,"\n"),"-I INPUT 1");exists==existing{t.Fatal("duplicate insertion or missing install")}
  if e:=i.Close();e!=nil{t.Fatal(e)}
  if h.inputRule||!strings.Contains(strings.Join(h.calls,"\n"),"-D INPUT"){t.Fatal("owned rule not removed")}
 }
}
func TestWireGuardInputExternalRemovalDoesNotBreakCleanup(t *testing.T){
 h:=&mockHost{};i:=&Instance{C:firewallTestConfig(),R:h}
 if e:=i.setupWireGuardInput();e!=nil{t.Fatal(e)}
 h.inputRule=false
 if e:=i.Close();e!=nil{t.Fatal(e)}
 if strings.Contains(strings.Join(h.calls,"\n"),"-D INPUT"){t.Fatal("removed rule should not be deleted again")}
}
func TestWireGuardInputCheckErrorDoesNotInsert(t *testing.T){
 h:=&mockHost{fail:"iptables -w 5 -t filter -C INPUT"};i:=&Instance{C:firewallTestConfig(),R:h}
 if e:=i.setupWireGuardInput();e==nil{t.Fatal("must report check error")}
 if strings.Contains(strings.Join(h.calls,"\n"),"-I INPUT"){t.Fatal("unexpected insertion after arbitrary check error")}
 if ruleAbsent("Permission denied",errors.New("failed")){t.Fatal("permission denial is not absence")}
}
func TestWireGuardInputRollbackOnLaterFailure(t *testing.T){
 c:=config.Config{Name:"eg",Enabled:true,Network:config.Network{Interface:"eth0",LocalIP:"192.0.2.1",RemoteIP:"198.51.100.2"},Tunnel:config.Tunnel{LocalAddr:"172.24.2.1/30",RemoteAddr:"172.24.2.2/30",UID:123,Port:52997,MTU:1280,Keepalive:15},Profile:"balanced"}
 a,_,e:=config.Pair(c);if e!=nil{t.Fatal(e)}
 h:=&mockHost{fail:"ip link set dev eg mtu"}
 if _,e=Start(a,h);e==nil{t.Fatal("expected failure")}
 calls:=strings.Join(h.calls,"\n")
 if h.inputRule||!strings.Contains(calls,"-I INPUT 1")||!strings.Contains(calls,"-D INPUT"){t.Fatalf("rollback did not clean scoped input rule: %s",calls)}
}
