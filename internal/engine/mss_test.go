package engine

import (
 "errors"
 "strings"
 "testing"

 "github.com/LordDeveloper/echoguard/internal/config"
)
type mssRunner struct{ calls []string; exists,fail bool }
func (r *mssRunner) Run(b string,a ...string)(string,error){
 line:=b+" "+strings.Join(a," ");r.calls=append(r.calls,line)
 if strings.HasPrefix(line,"nft list table")&&!r.exists{return "",errors.New("No such file or directory")}
 if r.fail&&strings.Contains(line,"add rule"){return "",errors.New("rule failed")}
 return "",nil
}
func (r *mssRunner) SetWGConfig(string,[]byte)(string,error){return "",nil}
func TestMSSRulesAndCleanup(t *testing.T){
 c:=config.Config{Name:"blu",Tunnel:config.Tunnel{MTU:1280},MSS:"auto"}
 r:=&mssRunner{};i:=&Instance{C:c,R:r}
 if e:=i.setupMSS();e!=nil{t.Fatal(e)}
 if e:=i.Close();e!=nil{t.Fatal(e)}
 calls:=strings.Join(r.calls,"\n");table:=MSSTableName(c.Name)
 for _,want:=range []string{"create table ip "+table,"input iifname \"blu\"","output oifname \"blu\"","forward iifname \"blu\"","forward oifname \"blu\"","tcp option maxseg size > 1240 counter tcp option maxseg size set 1240","delete table ip "+table}{if !strings.Contains(calls,want){t.Fatalf("missing %s",want)}}
 if strings.Count(calls,"add rule")!=4||strings.Contains(calls,"flush"){t.Fatal("unexpected rules",calls)}
}
func TestMSSDisabledCollisionAndRollback(t *testing.T){
 c:=config.Config{Name:"blu",Tunnel:config.Tunnel{MTU:1280}}
 r:=&mssRunner{};i:=&Instance{C:c,R:r};if e:=i.setupMSS();e!=nil||len(r.calls)!=0{t.Fatal("disabled must not touch nft")}
 c.MSS="1200";r=&mssRunner{exists:true};i=&Instance{C:c,R:r};if e:=i.setupMSS();e==nil||len(r.calls)!=1{t.Fatal("foreign table overwritten")}
 r=&mssRunner{fail:true};i=&Instance{C:c,R:r};if e:=i.setupMSS();e==nil{t.Fatal("expected failure")};if e:=i.Close();e!=nil{t.Fatal(e)}
 if !strings.HasPrefix(r.calls[len(r.calls)-1],"nft delete table ip eg_mss_"){t.Fatal("missing cleanup")}
}
