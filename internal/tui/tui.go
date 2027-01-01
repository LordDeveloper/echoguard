package tui

import(
 "fmt"
 "os"
 "os/exec"
 "sort"
 "strings"
 "time"

 tea "github.com/charmbracelet/bubbletea"
 "github.com/charmbracelet/lipgloss"
 "github.com/LordDeveloper/echoguard/internal/engine"
)
type item struct{label string;args []string}
var items=[]item{
 {"Create tunnel",[]string{"tunnel","add"}},
 {"Join tunnel",[]string{"join"}},
 {"Tunnel management",[]string{"tunnel","list"}},
 {"Port mapping",[]string{"port","menu"}},
 {"Live statistics",[]string{"stats"}},
 {"Diagnostics",[]string{"doctor"}},
 {"Configuration / service",[]string{"service","menu"}},
 {"Exit",nil},
}
type tick time.Time
type returned struct{err error}
type Model struct{Cursor int;Runtime string;Version string;States []engine.State;Err string}
func refresh()tea.Cmd{return tea.Tick(time.Second,func(t time.Time)tea.Msg{return tick(t)})}
func (m Model) Init()tea.Cmd{return refresh()}
func (m Model) Update(msg tea.Msg)(tea.Model,tea.Cmd){
 switch v:=msg.(type){
 case tick:m.States,_=engine.ReadStatus(m.Runtime);return m,refresh()
 case returned:if v.err!=nil{m.Err=v.err.Error()}else{m.Err=""};m.States,_=engine.ReadStatus(m.Runtime);return m,nil
 case tea.KeyMsg:
  switch v.String(){
  case "ctrl+c","q","esc","0":return m,tea.Quit
  case "up","k":m.Cursor=(m.Cursor+len(items)-1)%len(items)
  case "down","j":m.Cursor=(m.Cursor+1)%len(items)
  case "enter":
   i:=items[m.Cursor];if i.args==nil{return m,tea.Quit}
   cmd:=exec.Command(os.Args[0],i.args...)
   return m,tea.ExecProcess(cmd,func(e error)tea.Msg{return returned{e}})
  default:
   if len(v.String())==1&&v.String()[0]>='1'&&v.String()[0]<='7'{m.Cursor=int(v.String()[0]-'1')}
  }
 }
 return m,nil
}
var cyan=lipgloss.NewStyle().Foreground(lipgloss.Color("117")).Bold(true)
var green=lipgloss.NewStyle().Foreground(lipgloss.Color("35"))
var yellow=lipgloss.NewStyle().Foreground(lipgloss.Color("185"))
var grey=lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
var red=lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
var selected=lipgloss.NewStyle().Background(lipgloss.Color("35")).Foreground(lipgloss.Color("16"))
func(m Model)View()string{
 var b strings.Builder
 b.WriteString(cyan.Render("███████╗ ██████╗██╗  ██╗ ██████╗\n██╔════╝██╔════╝██║  ██║██╔═══██╗\n█████╗  ██║     ███████║██║   ██║\n██║     ██║     ██║  ██║██║   ██║\n███████╗╚██████╗██║  ██║╚██████╔╝\n╚══════╝ ╚═════╝╚═╝  ╚═╝ ╚═════╝\nG U A R D")+"\n")
 b.WriteString(grey.Render("Kernel-based ICMP tunnel manager")+"\n"+yellow.Render(strings.Repeat("═",62))+"\n")
 fmt.Fprintf(&b,"Version:       %s\nGitHub:        LordDeveloper/echoguard\n",green.Render(m.Version))
 status:="Unavailable";if _,e:=engine.ReadStatus(m.Runtime);e==nil{status="Running"}
 fmt.Fprintf(&b,"Daemon:        %s\n",status)
 states:=append([]engine.State(nil),m.States...);sort.Slice(states,func(i,j int)bool{return states[i].Name<states[j].Name})
 live:=0;for _,s:=range states{if s.Status=="running"{live++}}
 fmt.Fprintf(&b,"Active tunnels: %d / %d\n",live,len(states))
 for _,s:=range states{style:=yellow;if s.Status=="running"{style=green}else if s.Status=="error"{style=red};fmt.Fprintf(&b,"  %-15s %-10s RX %-9d TX %-9d\n",s.Name,style.Render(s.Status),s.RX,s.TX)}
 b.WriteString(yellow.Render(strings.Repeat("═",62))+"\n")
 for n,i:=range items{num:=fmt.Sprint(n+1);if i.args==nil{num="0"};label:=fmt.Sprintf("  %s) %s",num,i.label);if n==m.Cursor{label=selected.Render("❯ "+strings.TrimPrefix(label,"  "))}else{label=cyan.Render(label)};b.WriteString(label+"\n")}
 if m.Err!=""{b.WriteString(red.Render(m.Err)+"\n")}
 b.WriteString("\n"+grey.Render("↑/↓ Move   Enter Select   Esc Exit")+"\n")
 return b.String()
}
func Run(runtime,version string)error{s,_:=engine.ReadStatus(runtime);_,e:=tea.NewProgram(Model{Runtime:runtime,Version:version,States:s}).Run();return e}
