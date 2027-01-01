package tui

import(
 "fmt"
 "os"
 "os/exec"
 "path/filepath"
 "sort"
 "strings"
 "time"

 tea "github.com/charmbracelet/bubbletea"
 "github.com/charmbracelet/lipgloss"
 "github.com/LordDeveloper/echoguard/internal/config"
 "github.com/LordDeveloper/echoguard/internal/engine"
)
type item struct{label string;args []string}
var items=[]item{
 {"Create tunnel",[]string{"__create"}},
 {"Join tunnel",[]string{"join"}},
 {"Tunnel management",nil},
 {"Port mapping",[]string{"port","menu"}},
 {"Live statistics",[]string{"stats"}},
 {"Diagnostics",[]string{"doctor"}},
 {"Configuration / service",[]string{"service","menu"}},
 {"Exit",nil},
}
var actions=[]item{
 {"SetUp Link",[]string{"__setup-link"}},
 {"Edit configuration",[]string{"tunnel","edit"}},
 {"Start",[]string{"tunnel","start"}},
 {"Stop",[]string{"tunnel","stop"}},
 {"Restart",[]string{"tunnel","restart"}},
 {"Internet Exit / SNAT",[]string{"tunnel","exit"}},
 {"Diagnose",[]string{"tunnel","diagnose"}},
 {"Delete",[]string{"tunnel","delete"}},
 {"Back",nil},
}
type tick time.Time
type returned struct{err error}
type Model struct{Cursor,Page,TunnelCursor,ActionCursor int;Dir,Runtime,Version,Name string;States []engine.State;Err string}
func refresh()tea.Cmd{return tea.Tick(time.Second,func(t time.Time)tea.Msg{return tick(t)})}
func (m Model) Init()tea.Cmd{return refresh()}
func (m *Model) reload(){
 m.States,_=engine.ReadStatus(m.Runtime)
 seen:=map[string]bool{};for _,s:=range m.States{seen[s.Name]=true}
 entries,_:=os.ReadDir(m.Dir)
 for _,ent:=range entries{
  if ent.IsDir()||!strings.HasSuffix(ent.Name(),".yaml"){continue}
  name:=strings.TrimSuffix(ent.Name(),".yaml");if name=="config"||!config.NameRE.MatchString(name)||seen[name]{continue}
  s:=engine.State{Name:name,Status:"not applied"}
  if c,e:=config.Read(filepath.Join(m.Dir,ent.Name()));e==nil{s.Role=c.Role;s.Local=c.Tunnel.LocalAddr;s.Remote=c.Tunnel.RemoteAddr;if !c.Enabled{s.Status="disabled"}}else{s.Status="invalid"}
  m.States=append(m.States,s)
 }
 sort.Slice(m.States,func(i,j int)bool{return m.States[i].Name<m.States[j].Name})
 if m.TunnelCursor>=len(m.States){m.TunnelCursor=0}
}
func runCommand(args []string)tea.Cmd{
 return tea.ExecProcess(exec.Command(os.Args[0],args...),func(e error)tea.Msg{return returned{e}})
}
func (m Model) Update(msg tea.Msg)(tea.Model,tea.Cmd){
 switch v:=msg.(type){
 case tick:m.reload();return m,refresh()
 case returned:if v.err!=nil{m.Err=v.err.Error()}else{m.Err=""};m.reload();return m,nil
 case tea.KeyMsg:
  key:=v.String()
  if key=="ctrl+c"{return m,tea.Quit}
  if key=="esc"||key=="q"||key=="0"{if m.Page==0{return m,tea.Quit};m.Page--;m.Err="";return m,nil}
  var pos *int;var n int
  switch m.Page{case 0:pos=&m.Cursor;n=len(items);case 1:pos=&m.TunnelCursor;n=len(m.States);case 2:pos=&m.ActionCursor;n=len(actions)}
  if n>0{
   switch key{
   case "up","k":*pos=(*pos+n-1)%n
   case "down","j":*pos=(*pos+1)%n
   case "enter":
    m.Err=""
    switch m.Page{
    case 0:
     if m.Cursor==2{m.Page=1;m.reload();return m,nil}
     i:=items[m.Cursor];if i.args==nil{return m,tea.Quit};return m,runCommand(i.args)
    case 1:
     m.Name=m.States[m.TunnelCursor].Name;m.Page=2;m.ActionCursor=0
    case 2:
     i:=actions[m.ActionCursor];if i.args==nil{m.Page=1;return m,nil}
     return m,runCommand(append(append([]string(nil),i.args...),m.Name))
    }
   default:
    if len(key)==1&&key[0]>='1'&&int(key[0]-'1')<n{*pos=int(key[0]-'1')}
   }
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
func menuLine(b *strings.Builder,label string,active bool){
 if active{b.WriteString(selected.Render("❯ "+label)+"\n")}else{b.WriteString(cyan.Render("  "+label)+"\n")}
}
func(m Model)View()string{
 var b strings.Builder
 b.WriteString(cyan.Render("███████╗ ██████╗██╗  ██╗ ██████╗\n██╔════╝██╔════╝██║  ██║██╔═══██╗\n█████╗  ██║     ███████║██║   ██║\n██║     ██║     ██║  ██║██║   ██║\n███████╗╚██████╗██║  ██║╚██████╔╝\n╚══════╝ ╚═════╝╚═╝  ╚═╝ ╚═════╝\nG U A R D")+"\n")
 b.WriteString(grey.Render("Kernel-based ICMP tunnel manager")+"\n"+yellow.Render(strings.Repeat("═",62))+"\n")
 fmt.Fprintf(&b,"Version:       %s\nGitHub:        LordDeveloper/echoguard\n",green.Render(m.Version))
 status:="Unavailable";if _,e:=engine.ReadStatus(m.Runtime);e==nil{status="Running"}
 fmt.Fprintf(&b,"Daemon:        %s\n",status)
 live:=0;for _,s:=range m.States{if s.Status=="running"{live++}}
 fmt.Fprintf(&b,"Active tunnels: %d / %d\n",live,len(m.States))
 b.WriteString(yellow.Render(strings.Repeat("═",62))+"\n")
 switch m.Page{
 case 0:
  for n,i:=range items{num:=fmt.Sprint(n+1);if n==len(items)-1{num="0"};menuLine(&b,num+") "+i.label,n==m.Cursor)}
 case 1:
  b.WriteString("Tunnel list — select a tunnel\n")
  if len(m.States)==0{b.WriteString(grey.Render("No tunnels configured")+"\n")}
  for n,s:=range m.States{menuLine(&b,fmt.Sprintf("%-15s %-12s %s → %s",s.Name,s.Status,s.Local,s.Remote),n==m.TunnelCursor)}
 case 2:
  fmt.Fprintf(&b,"Tunnel: %s  |  Interface: %s\n",m.Name,m.Name)
  for n,i:=range actions{menuLine(&b,fmt.Sprintf("%d) %s",n+1,i.label),n==m.ActionCursor)}
 }
 if m.Err!=""{b.WriteString(red.Render(m.Err)+"\n")}
 b.WriteString("\n"+grey.Render("↑/↓ Move   Enter Select   Esc Back/Exit")+"\n")
 return b.String()
}
func Run(dir,runtime,version string)error{m:=Model{Dir:dir,Runtime:runtime,Version:version};m.reload();_,e:=tea.NewProgram(m).Run();return e}
