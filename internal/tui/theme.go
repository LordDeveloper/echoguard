package tui

import(
 "fmt"
 "strings"
 "github.com/charmbracelet/lipgloss"
)
var cyan=lipgloss.NewStyle().Foreground(lipgloss.Color("117")).Bold(true)
var green=lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
var yellow=lipgloss.NewStyle().Foreground(lipgloss.Color("185"))
var grey=lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
var red=lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
var selected=lipgloss.NewStyle().Background(lipgloss.Color("42")).Foreground(lipgloss.Color("16")).Bold(true)
var palette=[]string{"117","213","81","221","120","207","45","203","153"}
func contentWidth(w int)int{if w<=0{return 76};if w>100{return 100};if w<12{return w};return w-2}
func logo(w int)string{
 glyphs:=map[rune][]string{
  'E':{"#####","#    ","#### ","#    ","#####"},
  'C':{" ####","#    ","#    ","#    "," ####"},
  'H':{"#   #","#   #","#####","#   #","#   #"},
  'O':{" ### ","#   #","#   #","#   #"," ### "},
  'G':{" ####","#    ","# ###","#   #"," ####"},
  'U':{"#   #","#   #","#   #","#   #"," ### "},
  'A':{" ### ","#   #","#####","#   #","#   #"},
  'R':{"#### ","#   #","#### ","#  # ","#   #"},
  'D':{"#### ","#   #","#   #","#   #","#### "},
 }
 if w<54{return cyan.Render("ECHOGUARD")}
 colors:=[]string{"159","117","81","75","69"}
 var rows []string
 for n:=0;n<5;n++{var row strings.Builder;for j,ch:=range "ECHOGUARD"{if j>0{row.WriteByte(' ')};row.WriteString(glyphs[ch][n])};rows=append(rows,lipgloss.NewStyle().Foreground(lipgloss.Color(colors[n])).Bold(true).Render(strings.ReplaceAll(row.String(),"#","█")))}
 return strings.Join(rows,"\n")
}
func menuLine(b *strings.Builder,label string,active bool,index,width int){
 if width<4{return}
 // Clamp label before adding padding to keep menu highlight within terminal width.
 label=clipCell(label,width-2)
 if active{b.WriteString(selected.Width(width).Render("● "+label)+"\n")}else{b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(palette[index%len(palette)])).Render("  "+label)+"\n")}
}
func rule(w int)string{if w<1{return ""};return yellow.Render(strings.Repeat("═",w))}
func top(b *strings.Builder,w int){b.WriteString(logo(w)+"\n");b.WriteString(grey.Render(clipCell("Kernel-based ICMP tunnel manager",w))+"\n"+rule(w)+"\n")}
func window(total,cursor,limit int)(int,int){if limit<1{limit=1};start:=0;if cursor>=limit{start=cursor-limit+1};end:=start+limit;if end>total{end=total};return start,end}
func fieldLine(title,value string)string{return fmt.Sprintf("%s  %s",grey.Render(title+":"),cyan.Render(value))}

// Horizontal confirmation buttons share the same highlight as the menu, but
// occupy only their own box rather than the whole terminal row.
func buttonPair(left,right string,index,w int)string{
 if w<18{
  if index==0{return selected.Render(clipCell("[✓] "+left,w))}
  return selected.Render(clipCell("[✓] "+right,w))
 }
 labelWidth:=(w-14)/2
 natural:=lipgloss.Width(left);if n:=lipgloss.Width(right);n>natural{natural=n};if natural<labelWidth{labelWidth=natural}
 if labelWidth<2{labelWidth=2}
 button:=func(label string,active bool,color string)string{
  mark:="[ ] ";if active{mark="[✓] "}
  label=mark+padCell(label,labelWidth)
  if active{return selected.Render(label)}
  return colored(label,color)
 }
 return grey.Render("‹ ") + button(left,index==0,"213") + "  " + button(right,index==1,"117") + grey.Render(" ›")
}

// Render compact keycaps separately from their descriptions. Never truncate
// a keycap or leave a broken label on narrow terminals.
type keyHint struct{key,label string}
var keycap=lipgloss.NewStyle().Foreground(lipgloss.Color("117")).Background(lipgloss.Color("236")).Bold(true)
func keyHelp(w int,hints ...keyHint)string{
 width:=func(compact bool)int{
  n:=0
  for i,h:=range hints{if i>0{n+=2};n+=lipgloss.Width(h.key);if !compact{n+=3+lipgloss.Width(h.label)}}
  return n
 }
 compact:=width(false)>w
 var b strings.Builder;used:=0
 for _,h:=range hints{
  key:=h.key;label:=""
  if !compact{key=" "+key+" ";label=" "+h.label}
  part:=lipgloss.Width(key)+lipgloss.Width(label);gap:=0;if used>0{gap=2}
  if used+gap+part>w{break}
  if gap>0{b.WriteString("  ")}
  b.WriteString(keycap.Render(key));if label!=""{b.WriteString(grey.Render(label))}
  used+=gap+part
 }
 return b.String()
}
