package tui

import (
 "fmt"
 "strings"
 "unicode"

 "github.com/LordDeveloper/echoguard/internal/config"
 "github.com/charmbracelet/lipgloss"
)

func newJoinWizard()wizard{
 return wizard{title:"Join tunnel",fields:[]field{{title:"Private invitation",invitation:true,validate:func(s string)error{_,e:=config.DecodeJoin(s);return e}}}}
}

func (m *wizard) moveCursor(pos int){
 if pos<0{pos=0};if pos>len(m.input){pos=len(m.input)}
 m.pos=pos;m.selectAll=false
}
func (m *wizard) clearInput(){m.input=nil;m.pos=0;m.selectAll=false;m.err=""}
func (m *wizard) deleteText(backward bool){
 if m.selectAll{m.clearInput();return}
 start,end:=m.pos,m.pos
 if backward&&start>0{start--}
 if !backward&&end<len(m.input){end++}
 if start==end{return}
 m.input=append(m.input[:start],m.input[end:]...);m.pos=start;m.err=""
}
// Validate a paste before replacing anything, so malformed data cannot
// destroy the previous value. Complete invitations replace partial links.
func (m *wizard) insertText(s string,paste bool){
 invitation:=m.fields[m.step].invitation
 if invitation{s=config.NormalizeJoin(s)}
 for _,c:=range s{if unicode.IsControl(c){m.err="Invalid control character in input";return}}
 r:=[]rune(s);if len(r)==0{return}
 replace:=m.selectAll||(paste&&invitation&&strings.HasPrefix(s,"echoguard://"))
 size:=len(m.input)+len(r);if replace{size=len(r)}
 if size>65536{m.err="Input too long; clear with Ctrl+U and paste again";return}
 if replace{m.clearInput()}
 tail:=append([]rune(nil),m.input[m.pos:]...)
 m.input=append(append(m.input[:m.pos],r...),tail...)
 m.pos+=len(r);m.err=""
}

var inputBorder=lipgloss.NewStyle().Foreground(lipgloss.Color("75"))
var inputText=lipgloss.NewStyle().Foreground(lipgloss.Color("255"))
var inputSelection=lipgloss.NewStyle().Background(lipgloss.Color("24")).Foreground(lipgloss.Color("255"))
var inputCursor=lipgloss.NewStyle().Background(lipgloss.Color("117")).Foreground(lipgloss.Color("16"))

// Render the cursor even for an empty field. The logical invitation is never
// truncated: only the visible rows follow the cursor.
func inputRows(input []rune,pos,inner,rows int,all bool,placeholder string)[]string{
 if inner<1{inner=1};if rows<1{rows=1}
 if pos<0{pos=0};if pos>len(input){pos=len(input)}
 if len(input)==0{
  return []string{inputCursor.Render(" ")+grey.Render(padCell(placeholder,inner-1))}
 }
 virtual:=append(append([]rune(nil),input...), ' ')
 type segment struct{start,end int}
 var lines []segment
 start,used:=0,0
 for n,r:=range virtual{
  size:=lipgloss.Width(string(r));if size>inner{size=1}
  if used+size>inner&&n>start{lines=append(lines,segment{start,n});start=n;used=0}
  used+=size
 }
 lines=append(lines,segment{start,len(virtual)})
 cursorLine:=0;for n,line:=range lines{if pos>=line.start&&pos<line.end{cursorLine=n;break}}
 first,last:=window(len(lines),cursorLine,rows)
 // For a selected link, show its start, not just its tail.
 if all{first=0;last=rows;if last>len(lines){last=len(lines)}}
 out:=make([]string,0,last-first)
 for _,line:=range lines[first:last]{
  var b,run strings.Builder;used,style:=0,-1
  flush:=func(){
   if run.Len()==0{return}
   switch style{case 1:b.WriteString(inputSelection.Render(run.String()));case 2:b.WriteString(inputCursor.Render(run.String()));default:b.WriteString(inputText.Render(run.String()))}
   run.Reset()
  }
  for i:=line.start;i<line.end;i++{
   r:=string(virtual[i]);size:=lipgloss.Width(r);if size>inner{r="?";size=1}
   next:=0;if all&&i<len(input){next=1}else if !all&&i==pos{next=2}
   if next!=style{flush();style=next}
   run.WriteString(r);used+=size
  }
  flush()
  if used<inner{b.WriteString(strings.Repeat(" ",inner-used))}
  out=append(out,b.String())
 }
 return out
}
func inputBox(b *strings.Builder,input []rune,pos,w,rows int,all bool,placeholder string){
 inner:=w-4;if inner<1{inner=1}
 b.WriteString(inputBorder.Render("╭"+strings.Repeat("─",inner+2)+"╮")+"\n")
 for _,line:=range inputRows(input,pos,inner,rows,all,placeholder){
  b.WriteString(inputBorder.Render("│ ")+line+inputBorder.Render(" │")+"\n")
 }
 b.WriteString(inputBorder.Render("╰"+strings.Repeat("─",inner+2)+"╯")+"\n")
}
// Compact fallback for a terminal too short for a three-line border.
func writeInputLine(b *strings.Builder,input []rune,pos,w int,all bool,placeholder string){
 for _,line:=range inputRows(input,pos,w-2,1,all,placeholder){b.WriteString(inputBorder.Render("│")+line+inputBorder.Render("│")+"\n")}
}
func editorHelp(w int,submit string)string{
 hints:=[]keyHint{{"Enter",submit},{"Ctrl+A","All"},{"Ctrl+U","Clear"},{"Esc","Back"}}
 if w>=78{hints=append(hints,keyHint{"Ctrl+C","Cancel"})}
 return keyHelp(w,hints...)
}

func (m wizard) invitationView()string{
 var b strings.Builder;w:=contentWidth(m.width)
 compactHeader(&b,w,"Join tunnel")
 if m.height==0||m.height>=10{b.WriteString(heading(clipCell("Paste private invitation from server A",w))+"\n")}
 length:=len(m.input)
 info:=fmt.Sprintf("%d characters",length);color:="245"
 if length>0{
  if _,e:=config.DecodeJoin(string(m.input));e==nil{info+="  •  Ready to join";color="42"}else{info+="  •  Not yet validated"}
 }
 if m.selectAll{info+="  •  Selected"}
 b.WriteString(colored(clipCell(info,w),color)+"\n")
 errLines:=[]string{};if m.err!=""{errLines=wrapStatus([]string{m.err},w);if len(errLines)>2{errLines=errLines[:2]};if m.height>0&&m.height<10&&len(errLines)>1{errLines=errLines[:1]}}
 rows:=m.height-strings.Count(b.String(),"\n")-3-len(errLines)
 if m.height==0{rows=12};if rows<1{rows=1};if rows>12{rows=12}
 inputBox(&b,m.input,m.pos,w,rows,m.selectAll,"echoguard://…")
 for _,line:=range errLines{b.WriteString(red.Render(line)+"\n")}
 b.WriteString(editorHelp(w,"Join"))
 return b.String()
}
