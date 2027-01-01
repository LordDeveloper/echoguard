package main

import (
 "fmt"
 "strings"

 "github.com/LordDeveloper/echoguard/internal/engine"
 "github.com/LordDeveloper/echoguard/internal/config"
 "github.com/LordDeveloper/echoguard/internal/tui"
)

func diagnosticSections(name string)([]tui.DiagnosticSection,error){
 c,e:=read(name);if e!=nil{return nil,e}
 r:=engine.Exec{}
 row:=func(label,value,color string)tui.DiagnosticRow{return tui.DiagnosticRow{Label:label,Value:value,Color:color}}
 sections:=[]tui.DiagnosticSection{{Title:"Configuration",Rows:[]tui.DiagnosticRow{
  row("Tunnel",name,"117"),row("Role",c.Role,""),row("Interface",c.Network.Interface,""),row("Source IPv4",c.Network.LocalIP,""),row("Peer IPv4",c.Network.RemoteIP,""),row("UID / port",fmt.Sprintf("%d / %d",c.Tunnel.UID,c.Tunnel.Port),""),row("TCP MSS",config.MSSLabel(c.Tunnel.MTU,c.MSS),""),
 }}}
 resolved,e:=engine.ResolveJoinInterface(c,r)
 if e!=nil{sections=append(sections,tui.DiagnosticSection{Title:"Endpoint preflight",Rows:[]tui.DiagnosticRow{row("Status","Failed — tunnel cannot be applied","203"),row("Details",e.Error(),"203"),row("Next step","Verify both peers use the same server B endpoint. Use Change B endpoint; refresh SetUp Link on A if B has not joined.","185")}})}else if resolved.Network.Interface!=c.Network.Interface{sections=append(sections,tui.DiagnosticSection{Title:"Endpoint preflight",Rows:[]tui.DiagnosticRow{row("Status","Interface mismatch","203"),row("Configured",c.Network.Interface,""),row("Detected",resolved.Network.Interface,"185")}})}else{sections=append(sections,tui.DiagnosticSection{Title:"Endpoint preflight",Rows:[]tui.DiagnosticRow{row("Status","Local address and route verified","42"),row("Device",resolved.Network.Interface,"")}})}
 for _,check:=range []struct{title string;args []string;empty,parse bool}{
  {"WireGuard",[]string{"wg","show",name},false,true},
  {"Tutu eBPF",[]string{"tuctl","status"},false,true},
  {"Public route",[]string{"ip","-4","route","get",c.Network.RemoteIP,"from",c.Network.LocalIP},false,false},
  {"TC ingress",[]string{"tc","-s","filter","show","dev",c.Network.Interface,"ingress"},true,false},
  {"TC egress",[]string{"tc","-s","filter","show","dev",c.Network.Interface,"egress"},true,false},
  {"NIC offload features",[]string{"ethtool","-k",c.Network.Interface},false,true},
 }{
  out,err:=r.Run(check.args[0],check.args[1:]...);out=strings.TrimSpace(out)
  sec:=tui.DiagnosticSection{Title:check.title}
  if err!=nil{
   if out==""{out=err.Error()}
   sec.Rows=append(sec.Rows,row("Status","Unavailable","203"),row("Details",out,"203"))
  }else if out==""{
   value:="No output";if check.empty{value="No filters attached"};sec.Rows=append(sec.Rows,row("Status",value,"185"))
  }else{
   sec.Rows=append(sec.Rows,row("Status","Available","42"))
   if check.parse{
    for _,line:=range strings.Split(out,"\n"){
     line=strings.TrimSpace(line);if line==""{continue}
     label,value,ok:=strings.Cut(line,":");if !ok||strings.TrimSpace(value)==""{sec.Rows=append(sec.Rows,row("Info",line,""));continue}
     // Never display secret material, even if a future wg version prints it.
     key:=strings.ToLower(strings.TrimSpace(label))
     if strings.Contains(key,"private key")||strings.Contains(key,"preshared key"){value="(hidden)"}
     sec.Rows=append(sec.Rows,row(strings.TrimSpace(label),strings.TrimSpace(value),""))
    }
   }else{sec.Rows=append(sec.Rows,row("Output",out,""))}
  }
  sections=append(sections,sec)
 }
 present,firewallErr:=engine.WireGuardInputInstalled(c,r)
 firewallRows:=[]tui.DiagnosticRow{row("Device",c.Network.Interface,""),row("Source IPv4",c.Network.RemoteIP,""),row("Destination",fmt.Sprintf("%s:%d/udp",c.Network.LocalIP,c.Tunnel.Port),"")}
 if firewallErr!=nil{firewallRows=append(firewallRows,row("Status","Check failed","203"),row("Details",firewallErr.Error(),"203"))}else if present{firewallRows=append(firewallRows,row("Status","Managed INPUT rule installed","42"),row("Scope","Independent nftables hooks may still block this traffic.","245"))}else if !c.Enabled{firewallRows=append(firewallRows,row("Status","Not installed (tunnel stopped)","245"))}else{firewallRows=append(firewallRows,row("Status","Missing — restart tunnel to reapply","203"))}
 sections=append(sections,tui.DiagnosticSection{Title:"WireGuard input firewall",Rows:firewallRows})
 if limit,_:=config.MSSLimit(c.Tunnel.MTU,c.MSS);limit>0{
  out,e:=r.Run("nft","list","table","ip",engine.MSSTableName(c.Name))
  value,color:="Installed","42";if e!=nil{value,color="Unavailable","203";if strings.TrimSpace(out)==""{out=e.Error()}}
  sections=append(sections,tui.DiagnosticSection{Title:"TCP MSS rules",Rows:[]tui.DiagnosticRow{row("Status",value,color),row("Limit",fmt.Sprint(limit),""),row("Rules",strings.TrimSpace(out),"")}})
 }
 sections=append(sections,tui.DiagnosticSection{Title:"Packet capture",Rows:[]tui.DiagnosticRow{row("Command",fmt.Sprintf("tcpdump -ni %s 'host %s and (icmp and icmp[1] = %d)'",c.Network.Interface,c.Network.RemoteIP,c.Tunnel.UID),"")}})
 return sections,nil
}
