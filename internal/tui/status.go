package tui

import (
 "fmt"
 "strings"
 "time"

 "github.com/LordDeveloper/echoguard/internal/engine"
 "github.com/charmbracelet/lipgloss"
)

func statusColor(status string) string {
 switch status {
 case "running": return "42"
 case "stopped","disabled": return "208"
 default: return "203"
 }
}
func statusLabel(status string) string {
 if status=="disabled" {return "stopped"}
 return status
}
func tunnelLine(b *strings.Builder,s engine.State,active bool,width int){
 if width<4{return}
 label:=fmt.Sprintf("%-15s %-12s %s → %s",s.Name,statusLabel(s.Status),s.Local,s.Remote)
 if s.Error!=""&&s.Status=="running"{label=fmt.Sprintf("%-15s %-12s %s → %s",s.Name,"running (!)",s.Local,s.Remote)}
 r:=[]rune(label);if len(r)>width-3{label=string(r[:width-4])+"…"}
 prefix:="  ";if active{prefix="● "}
 color:=statusColor(s.Status)
 // An entire tinted row for selected tunnel, with a matching status label on other rows.
 style:=lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Bold(true)
 if active{style=style.Background(lipgloss.Color(color)).Foreground(lipgloss.Color("16")).Width(width)}
 b.WriteString(style.Render(prefix+label)+"\n")
}
func statusText(s engine.State,found bool) []string{
 if !found{return []string{"Tunnel is no longer configured."}}
 handshake:="Never"
 if s.LastHandshake>0{handshake=time.Unix(s.LastHandshake,0).Format("2006-01-02 15:04:05 MST")+" ("+time.Since(time.Unix(s.LastHandshake,0)).Round(time.Second).String()+" ago)"}
 rows:=[]string{"Tunnel: "+s.Name,"Status: "+statusLabel(s.Status),"","Current error:"}
 current:=s.Error;if current==""{current="None"}
 rows=append(rows,strings.Split(current,"\n")...);rows=append(rows,"","Last recorded error:")
 last:=s.LastError;if last==""{last=s.Error};if last==""{last="None recorded"}
 if s.LastErrorAt>0{rows=append(rows,time.Unix(s.LastErrorAt,0).Format("2006-01-02 15:04:05 MST"))}
 rows=append(rows,strings.Split(last,"\n")...)
 return append(rows,"","Role: "+s.Role,"Local: "+s.Local,"Remote: "+s.Remote,"Public peer: "+s.Outer,fmt.Sprintf("UID: %d   UDP port: %d   MTU: %d",s.UID,s.Port,s.MTU),fmt.Sprintf("Mappings: %d",s.Mappings),"Last handshake: "+handshake,fmt.Sprintf("RX: %d bytes   TX: %d bytes",s.RX,s.TX))

}
func wrapStatus(lines []string,w int)[]string{
 if w<1{w=1};var out []string
 for _,line:=range lines{
  // Strip terminal control characters from command output before display.
  line=strings.Map(func(r rune)rune{if r=='\t'{return ' '};if r<32||r==127||r==0x1b{return -1};return r},line)
  rs:=[]rune(line);for len(rs)>w{out=append(out,string(rs[:w]));rs=rs[w:]};out=append(out,string(rs))
 }
 return out
}
func (m Model) statusLines(w int)[]string{
 for _,s:=range m.States{if s.Name==m.Name{return wrapStatus(statusText(s,true),w)}}
 return wrapStatus(statusText(engine.State{},false),w)
}
func (m Model) statusLimit()int{n:=m.Height-12;if n<1{n=1};if m.Height==0{n=30};return n}
func (m Model) statusView()string{
 var b strings.Builder;w:=contentWidth(m.Width);top(&b,w)
 b.WriteString(cyan.Render("Tunnel status — "+m.Name)+"\n")
 rows:=m.statusLines(w);limit:=m.statusLimit();max:=len(rows)-limit;if max<0{max=0};start:=m.StatusOffset;if start>max{start=max};if start<0{start=0};end:=start+limit;if end>len(rows){end=len(rows)}
 for _,line:=range rows[start:end]{
  if strings.HasPrefix(line,"Status: ")&&len(strings.Fields(line))>1{b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(statusColor(strings.Fields(line)[1]))).Bold(true).Render(line))}else if line=="Current error:"||line=="Last recorded error:"{b.WriteString(yellow.Render(line))}else{b.WriteString(line)};b.WriteByte('\n')
 }
 b.WriteString(grey.Render(fmt.Sprintf("↑/↓ Scroll   Esc Back   Auto-refresh · %d/%d",end,len(rows))))
 return b.String()
}
