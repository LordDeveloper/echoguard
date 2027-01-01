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
 r:=[]rune(label);if len(r)>width-3&&width>=4{label=string(r[:width-4])+"…"}
 if active{b.WriteString(selected.Width(width).Render("● "+label)+"\n")}else{b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(palette[index%len(palette)])).Render("  "+label)+"\n")}
}
func rule(w int)string{if w<1{return ""};return yellow.Render(strings.Repeat("═",w))}
func top(b *strings.Builder,w int){b.WriteString(logo(w)+"\n");b.WriteString(grey.Render("Kernel-based ICMP tunnel manager")+"\n"+rule(w)+"\n")}
func window(total,cursor,limit int)(int,int){if limit<1{limit=1};start:=0;if cursor>=limit{start=cursor-limit+1};end:=start+limit;if end>total{end=total};return start,end}
func fieldLine(title,value string)string{return fmt.Sprintf("%s  %s",grey.Render(title+":"),cyan.Render(value))}
