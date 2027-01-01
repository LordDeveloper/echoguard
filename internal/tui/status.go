package tui

import (
 "fmt"
 "strings"
 "time"

 "github.com/LordDeveloper/echoguard/internal/engine"
 "github.com/LordDeveloper/echoguard/internal/config"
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
func bytesLabel(n uint64)string{
 const unit=1024
 if n<unit{return fmt.Sprintf("%d B",n)}
 v:=float64(n);labels:=[]string{"KiB","MiB","GiB","TiB","PiB","EiB"}
 for _,label:=range labels{v/=unit;if v<unit||label=="EiB"{return fmt.Sprintf("%.1f %s",v,label)}}
 return fmt.Sprintf("%d B",n)
}
func listColumns(w int,stats bool)([]string,[]int){
 // The two essential columns remain visible at narrower terminal sizes.
 n:=w-4;if n<2{return nil,nil}
 if w<42||(stats&&w<58){return []string{"Tunnel","Status"},[]int{n/2,n-n/2}}
 if stats{return []string{"Tunnel","Status","RX","TX"},[]int{15,13,(w-36)/2,w-36-(w-36)/2}}
 if w<70{return []string{"Tunnel","Status","Local address"},[]int{15,13,w-34}}
 left:=(w-36)/2
 return []string{"Tunnel","Status","Local address","Remote address"},[]int{15,13,left,w-36-left}
}
func listRow(cells []string,widths []int)string{
 var cols []string;for i,w:=range widths{if i>=len(cells){break};cols=append(cols,padCell(cells[i],w))}
 return strings.Join(cols,"  ")
}
func tunnelListHeader(b *strings.Builder,w int,stats bool){
 headers,widths:=listColumns(w,stats);if len(headers)==0{return}
 b.WriteString(grey.Render("  "+listRow(headers,widths))+"\n")
 b.WriteString(grey.Render(strings.Repeat("─",w))+"\n")
}
func tunnelLine(b *strings.Builder,s engine.State,active bool,width int,stats bool){
 _,widths:=listColumns(width,stats);if len(widths)==0{return}
 status:=statusLabel(s.Status);if s.Error!=""&&s.Status=="running"{status="running (!)"}
 cells:=[]string{s.Name,status,s.Local,s.Remote}
 if stats{cells=[]string{s.Name,status,bytesLabel(s.RX),bytesLabel(s.TX)}}
 label:=listRow(cells,widths);prefix:="  ";if active{prefix="● "}
 color:=statusColor(s.Status)
 style:=lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Bold(true)
 if active{style=style.Background(lipgloss.Color(color)).Foreground(lipgloss.Color("16")).Width(width)}
 b.WriteString(style.Render(prefix+label)+"\n")
}
func statusTable(s engine.State,found bool,w int) []string{
 if !found{return wrapStatus([]string{"Tunnel is no longer configured."},w)}
 handshake:="Never"
 if s.LastHandshake>0{handshake=time.Unix(s.LastHandshake,0).Format("2006-01-02 15:04:05 MST")+" ("+time.Since(time.Unix(s.LastHandshake,0)).Round(time.Second).String()+" ago)"}
 overview:=[]tableRow{{"Tunnel",s.Name,"117"},{"Status",statusLabel(s.Status),statusColor(s.Status)},{"Role",s.Role,""}}
 current:=s.Error;currentColor:="203";if current==""{current="None";currentColor="42"}
 last:=s.LastError;if last==""{last=s.Error};lastColor:="203";if last==""{last="None recorded";lastColor="245"}
 if last==s.Error&&s.Error!=""{last="Same as current error";lastColor="245"}
 at:="—";if s.LastErrorAt>0{at=time.Unix(s.LastErrorAt,0).Format("2006-01-02 15:04:05 MST")}
 diagnostics:=[]tableRow{{"Current error",current,currentColor},{"Last error",last,lastColor},{"Recorded at",at,""}}
 connection:=[]tableRow{{"Local address",s.Local,""},{"Remote address",s.Remote,""},{"Local public IP",s.LocalPublic,""},{"Physical device",s.PhysicalInterface,""},{"Public peer",s.Outer,""},{"UID",fmt.Sprint(s.UID),""},{"UDP port",fmt.Sprint(s.Port),""},{"MTU",fmt.Sprint(s.MTU),""},{"TCP MSS",config.MSSLabel(s.MTU,s.MSS),""},{"Port mappings",fmt.Sprint(s.Mappings),""}}
 traffic:=[]tableRow{{"Last handshake",handshake,""},{"RX",fmt.Sprintf("%s (%d bytes)",bytesLabel(s.RX),s.RX),"42"},{"TX",fmt.Sprintf("%s (%d bytes)",bytesLabel(s.TX),s.TX),"117"}}
 var lines []string
 sections:=[]struct{title string;rows []tableRow}{{"Overview",overview},{"Diagnostics",diagnostics},{"Connection",connection},{"Traffic",traffic}}
 for i,sec:=range sections{if i>0{lines=append(lines,"")};lines=append(lines,heading(clipCell(sec.title,w)));lines=append(lines,infoTable(sec.rows,w)...)}
 return lines
}
func (m Model) statusLines(w int)[]string{
 for _,s:=range m.States{if s.Name==m.Name{return statusTable(s,true,w)}}
 return statusTable(engine.State{},false,w)
}
func (m Model) statusLimit()int{n:=m.bodyHeight()-4;if n<1{n=1};if m.Height==0{n=40};return n}
func (m Model) statusView()string{
 var b strings.Builder;w:=contentWidth(m.Width);compactHeader(&b,w,"Tunnel status — "+m.Name)
 rows:=m.statusLines(w);limit:=m.statusLimit();max:=len(rows)-limit;if max<0{max=0};start:=m.StatusOffset;if start>max{start=max};if start<0{start=0};end:=start+limit;if end>len(rows){end=len(rows)}
 writeLines(&b,rows[start:end])
 b.WriteString("\n"+keyHelp(w,keyHint{"↑/↓","Scroll"},keyHint{"Esc","Back"},keyHint{fmt.Sprintf("%d/%d",end,len(rows)),"Auto-refresh"}))
 return b.String()
}
