package tui

import (
 "fmt"
 "strconv"
 "strings"

 "github.com/LordDeveloper/echoguard/internal/config"
 "github.com/charmbracelet/lipgloss"
)

type portRow struct {
 expression, protocol, bind, source, target, proxy, color string
}

func portRange(a,b int)string{
 if a==b{return strconv.Itoa(a)}
 return fmt.Sprintf("%d-%d",a,b)
}

// Keep one row per saved expression, not one row per listener. Ranges, L2TP,
// and both:// can expand into many listeners but remain single editable rules.
func portRows(c config.Config)[]portRow{
 rows:=make([]portRow,0,len(c.Ports))
 for _,s:=range c.Ports{
  ms,e:=config.ParsePorts([]string{s},c.Network.LocalIP)
  if e!=nil||len(ms)==0{rows=append(rows,portRow{expression:s,protocol:"Invalid",color:"203"});continue}
  first,last:=ms[0],ms[len(ms)-1]
  r:=portRow{expression:s,protocol:strings.ToUpper(first.Proto),bind:first.Listen,source:portRange(first.From,last.From),target:portRange(first.To,last.To),proxy:"—",color:"117"}
  if first.Proto=="udp"{r.color="213"}
  if first.Proxy>0{r.proxy=fmt.Sprintf("v%d",first.Proxy);r.color="120"}
  if first.L2TP{
   r.protocol="L2TP";r.color="221"
   r.source,r.target="500,4500,1701","500,4500,1701"
  }else if strings.HasPrefix(strings.TrimSpace(s),"both://"){r.protocol="TCP+UDP";r.color="81"}
  rows=append(rows,r)
 }
 return rows
}

type portColumn struct{ title string; width int }
func portColumns(w int)[]portColumn{
 if w>=70{
  a:=(w-44)/2
  return []portColumn{{"Protocol",8},{"Bind IPv4",15},{"Listen",a},{"Target",w-44-a},{"Proxy",5}}
 }
 if w>=44{
  a:=(w-18)/2
  return []portColumn{{"Protocol",8},{"Listen",a},{"Target",w-18-a}}
 }
 return []portColumn{{"Port expression",w-4}}
}

var portHeaderStyle=lipgloss.NewStyle().Foreground(lipgloss.Color("117")).Background(lipgloss.Color("236")).Bold(true)

// The row and border builders pad by terminal display width rather than raw
// string length, keeping ANSI colours and Unicode borders aligned.
func portTable(rows []portRow,w int,withHeader bool,empty string)[]string{
 if w<5{return []string{clipCell(empty,w)}}
 cols:=portColumns(w)
 if !withHeader{cols=[]portColumn{{"Port expression",w-4}}}
 border:=func(left,join,right string)string{
  parts:=make([]string,len(cols));for i,c:=range cols{parts[i]=strings.Repeat("─",c.width+2)}
  return inputBorder.Render(left+strings.Join(parts,join)+right)
 }
 fullBorder:=func(left,right string)string{return inputBorder.Render(left+strings.Repeat("─",w-2)+right)}
 if len(rows)==0{
  return []string{fullBorder("╭","╮"),inputBorder.Render("│ ")+grey.Render(padCell(empty,w-4))+inputBorder.Render(" │"),fullBorder("╰","╯")}
 }
 out:=[]string{border("╭","┬","╮")}
 line:=func(values,colors []string,header bool)string{
  parts:=make([]string,len(cols))
  for i,c:=range cols{
   text:=" "+padCell(values[i],c.width)+" "
   if header{parts[i]=portHeaderStyle.Render(text)}else{parts[i]=colored(text,colors[i])}
  }
  sep:=inputBorder.Render("│")
  return sep+strings.Join(parts,sep)+sep
 }
 if withHeader{
  titles:=make([]string,len(cols));for i,c:=range cols{titles[i]=c.title}
  out=append(out,line(titles,nil,true),border("├","┼","┤"))
 }
 for _,r:=range rows{
  switch len(cols){
  case 5:out=append(out,line([]string{r.protocol,r.bind,r.source,r.target,r.proxy},[]string{r.color,"245","117","255","120"},false))
  case 3:
   protocol:=r.protocol;if r.proxy!="—"&&r.proxy!=""{protocol+="/P"+strings.TrimPrefix(r.proxy,"v")}
   out=append(out,line([]string{protocol,r.source,r.target},[]string{r.color,"117","255"},false))
  default:out=append(out,line([]string{r.expression},[]string{r.color},false))
  }
 }
 return append(out,border("╰","┴","╯"))
}

// Reserve the menu and footer before sizing the scrollable table. On a
// short terminal, use the compact expression column to preserve all actions.
func (m Model) portLayout(h int)(limit int,headingGap,tableHeader,menuGap,showError bool){
 if h==0{return 12,true,true,true,m.Err!=""}
 headingGap=h>=13;tableHeader=h>=12;menuGap=h>=13
 showError=m.Err!=""&&h>=9
 fixed:=1+2+len(portActions)+1 // heading, table borders, actions, footer
 if headingGap{fixed++};if tableHeader{fixed+=2};if menuGap{fixed++};if showError{fixed++}
 limit=h-fixed;if limit<1{limit=1}
 return
}
func (m Model) portPageSize(h int)int{n,_,_,_,_:=m.portLayout(h);return n}
func portOffset(offset,total,limit int)int{
 max:=total-limit;if max<0{max=0};if offset>max{offset=max};if offset<0{offset=0};return offset
}
func (m *Model) scrollPorts(delta int){
 c,e:=m.portConfig();if e!=nil{return}
 limit:=m.portPageSize(m.bodyHeight())
 m.PortOffset=portOffset(portOffset(m.PortOffset,len(c.Ports),limit)+delta,len(c.Ports),limit)
}
func (m Model) portView(h int)string{
 var b strings.Builder
 w:=contentWidth(m.Width)
 limit,headingGap,tableHeader,menuGap,showError:=m.portLayout(h)
 c,e:=m.portConfig()
 var rows []portRow;empty:="No ports configured"
 if e!=nil{empty="Unable to read port configuration"}else{rows=portRows(c)}
 start:=portOffset(m.PortOffset,len(rows),limit);end:=start+limit;if end>len(rows){end=len(rows)}
 title:="Port mapping — "+m.Name
 if len(rows)>0{title+=fmt.Sprintf("  ·  %d–%d / %d",start+1,end,len(rows))}
 b.WriteString(heading(clipCell(title,w))+"\n");if headingGap{b.WriteByte('\n')}
 // At very small heights the header is omitted and raw expressions are shown.
 writeLines(&b,portTable(rows[start:end],w,tableHeader,empty))
 if menuGap{b.WriteByte('\n')}
 for n,a:=range portActions{menuLine(&b,a.label,n==m.PortCursor,n,w)}
 if showError{b.WriteString(red.Render(clipCell(m.Err,w))+"\n")}
 hints:=[]keyHint{{"↑/↓","Move"},{"Enter","Select"},{"Esc","Back"}}
 if len(rows)>limit{key:="PgUp/Dn";if w<45{key="←/→"};hints=append(hints,keyHint{key,"Ports"})}
 b.WriteString(keyHelp(w,hints...))
 return b.String()
}
