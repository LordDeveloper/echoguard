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

// insertText is used for individual keystrokes and bracketed paste events.
// A wrapped invitation is stored as one complete logical string.
func (m *wizard) insertText(s string){
 if m.fields[m.step].invitation{s=config.NormalizeJoin(s)}
 for _,c:=range s{if unicode.IsControl(c){m.err="Invalid control character in input";return}}
 r:=[]rune(s)
 if len(m.input)+len(r)>65536{m.err="Input too long; clear with Ctrl+U and paste again";return}
 if len(r)==0{return}
 tail:=append([]rune(nil),m.input[m.pos:]...)
 m.input=append(append(m.input[:m.pos],r...),tail...)
 m.pos+=len(r);m.err=""
}

func inputBox(b *strings.Builder,input []rune,pos,w,rows int,placeholder string){
 inner:=w-4;if inner<1{inner=1};if rows<1{rows=1}
 if pos<0{pos=0};if pos>len(input){pos=len(input)}
 b.WriteString(cyan.Render("┌"+strings.Repeat("─",inner+2)+"┐")+"\n")
 if len(input)==0{
  b.WriteString(cyan.Render("│ ")+grey.Render(padCell(placeholder,inner))+cyan.Render(" │")+"\n")
 }else{
  // Cursor following is based on logical characters, not the terminal's
  // wrapping. EchoGuard links consist entirely of ASCII.
  virtual:=append(append([]rune(nil),input...), ' ')
  total:=(len(virtual)+inner-1)/inner
  first,last:=window(total,pos/inner,rows)
  for n:=first;n<last;n++{
   start,end:=n*inner,(n+1)*inner;if end>len(virtual){end=len(virtual)}
   line:=string(virtual[start:end])
   b.WriteString(cyan.Render("│ "))
   if pos>=start&&pos<end&&lipgloss.Width(line)==end-start{
    before,after:=string(virtual[start:pos]),string(virtual[pos+1:end])
    b.WriteString(cyan.Render(before)+selected.Render(string(virtual[pos]))+cyan.Render(after)+strings.Repeat(" ",inner-(end-start)))
   }else{b.WriteString(cyan.Render(padCell(line,inner)))}
   b.WriteString(cyan.Render(" │")+"\n")
  }
 }
 b.WriteString(cyan.Render("└"+strings.Repeat("─",inner+2)+"┘")+"\n")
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
 b.WriteString(colored(clipCell(info,w),color)+"\n")
 // Fit the field, its footer, and at least one error line into the viewport.
 errLines:=[]string{};if m.err!=""{errLines=wrapStatus([]string{m.err},w);if len(errLines)>2{errLines=errLines[:2]};if m.height>0&&m.height<10&&len(errLines)>1{errLines=errLines[:1]}}
 rows:=m.height-7-len(errLines);if m.height>0&&m.height<10{rows++};if m.height==0{rows=12};if rows<1{rows=1};if rows>12{rows=12}
 inputBox(&b,m.input,m.pos,w,rows,"echoguard://…")
 for _,line:=range errLines{b.WriteString(red.Render(line)+"\n")}
 b.WriteString(grey.Render(clipCell("Paste • Enter Join • ↑/↓ Move • Ctrl+U Clear • Esc Back",w)))
 return b.String()
}
