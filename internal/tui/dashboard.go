package tui

import (
 "fmt"
 "strings"
)

// Dashboard is the shared header for every EchoGuard screen. The header's
// layout depends only on terminal dimensions, not on the active page.
type Dashboard struct {
 Version string
 Available bool
 Running, Total int
}

// HeaderInfo supplies the same dashboard to fullscreen CLI wizards.
func HeaderInfo(dir,runtime,version string)Dashboard{
 m:=Model{Dir:dir,Runtime:runtime,Version:version}
 m.reload()
 return m.dashboard()
}
func (m Model) dashboard()Dashboard{
 d:=Dashboard{Version:m.Version,Available:m.DaemonAvailable,Total:len(m.States)}
 for _,s:=range m.States{if s.Status=="running"{d.Running++}}
 return d
}
func (d Dashboard) layout(width,height int)(string,int){
 w:=contentWidth(width)
 var b strings.Builder
 version:=d.Version;if version==""{version="unknown"}
 status,color:="Unavailable","203";if d.Available{status,color="Running","42"}
 active:=fmt.Sprintf("%d / %d",d.Running,d.Total)
 // Normal-size terminals retain the exact logo, rule and info table from home.
 // Smaller terminals retain all four fields in a more compact visual layout.
 if (height==0||height>=27)&&w>=54{
  top(&b,w);b.WriteByte('\n')
  writeLines(&b,infoTable([]tableRow{{"Version",version,"117"},{"GitHub","LordDeveloper/echoguard",""},{"Daemon",status,color},{"Active tunnels",active,"42"}},w))
  b.WriteByte('\n')
 }else if height==0||height>=21{
  b.WriteString(cyan.Render(clipCell("ECHOGUARD",w))+"\n"+grey.Render(clipCell("Kernel-based ICMP tunnel manager",w))+"\n"+rule(w)+"\n")
  if w>=52{
   writeLines(&b,infoTable([]tableRow{{"Version",version,"117"},{"GitHub","LordDeveloper/echoguard",""},{"Daemon",status,color},{"Active tunnels",active,"42"}},w))
  }else{
   b.WriteString(cyan.Render(clipCell("Version: "+version,w))+"\n"+grey.Render(clipCell("GitHub: LordDeveloper/echoguard",w))+"\n"+colored(clipCell("Daemon: "+status,w),color)+"\n"+colored(clipCell("Active tunnels: "+active,w),"42")+"\n")
  }
  b.WriteByte('\n')
 }else{
  b.WriteString(cyan.Render(clipCell("ECHOGUARD  "+version,w))+"\n")
  if len("Daemon: "+status+"  |  Active tunnels: "+active)<=w{b.WriteString(colored(clipCell("Daemon: "+status,w),color)+"  |  "+colored("Active tunnels: "+active,"42")+"\n")}else{b.WriteString(colored(clipCell("Daemon: "+status,w),color)+"\n"+colored(clipCell("Active tunnels: "+active,w),"42")+"\n")}
  b.WriteString(grey.Render(clipCell("GitHub: LordDeveloper/echoguard",w))+"\n"+rule(w)+"\n")
 }
 remaining:=0
 if height>0{remaining=height-strings.Count(b.String(),"\n");if remaining<1{remaining=1}}
 return b.String(),remaining
}
func (m Model) bodyHeight()int{_,h:=m.dashboard().layout(m.Width,m.Height);return h}

// Keep controls visible; an extremely tiny viewport cannot hold both the
// persistent dashboard and an interactive page.
func tooSmall(width,bodyHeight int)bool{return (width>0&&width<24)||(bodyHeight>0&&bodyHeight<8)}
func resizeNotice(width int)string{return yellow.Render(clipCell("Resize terminal to continue",contentWidth(width)))}
