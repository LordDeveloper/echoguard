package tui

import (
 "bufio"
 "bytes"
 "context"
 "fmt"
 "os"
 "os/exec"
 "strconv"
 "strings"
 "time"

 tea "github.com/charmbracelet/bubbletea"
)

// Only stage numbers are streamed; the invitation stays on stdin and never
// appears in the process arguments, stage messages, or terminal logs.
const JoinStagePrefix="ECHOGUARD_JOIN_STAGE "
var joinStages=[]string{"Validate invitation","Check local IPv4 and peer route","Check conflicts and save configuration","Wait for daemon to apply"}

type joinEvent struct{stage int; result *returned; events <-chan joinEvent}
func nextJoinEvent(ch <-chan joinEvent)tea.Cmd{
 return func()tea.Msg{
  v,ok:=<-ch
  if !ok{return returned{kind:"join",err:fmt.Errorf("join progress ended unexpectedly")}}
  v.events=ch;return v
 }
}
func joinCommand(input string)tea.Cmd{
 return func()tea.Msg{
  ch:=make(chan joinEvent,8)
  go streamJoin(input,ch)
  return nextJoinEvent(ch)()
 }
}
func streamJoin(input string,ch chan<- joinEvent){
 defer close(ch)
 finish:=func(err error,output string){ch<-joinEvent{result:&returned{kind:"join",err:err,output:output}}}
 ctx,cancel:=context.WithTimeout(context.Background(),2*time.Minute);defer cancel()
 cmd:=exec.CommandContext(ctx,os.Args[0],"__join-confirmed")
 cmd.Stdin=strings.NewReader(input);cmd.Env=append(os.Environ(),"TERM=dumb","NO_COLOR=1")
 var stderr bytes.Buffer;cmd.Stderr=&stderr
 pipe,e:=cmd.StdoutPipe();if e!=nil{finish(e,"");return}
 if e=cmd.Start();e!=nil{finish(e,"");return}
 var out strings.Builder
 scanner:=bufio.NewScanner(pipe);scanner.Buffer(make([]byte,4096),1<<20)
 last:=0
 for scanner.Scan(){
  line:=scanner.Text()
  if strings.HasPrefix(line,JoinStagePrefix){
   n,e:=strconv.Atoi(strings.TrimPrefix(line,JoinStagePrefix));if e==nil&&n>last&&n<=len(joinStages){last=n;ch<-joinEvent{stage:n}}
   continue
  }
  out.WriteString(line+"\n")
 }
 scanErr:=scanner.Err();e=cmd.Wait()
 if e==nil&&scanErr!=nil{e=scanErr}
 if ctx.Err()!=nil{e=ctx.Err()}
 if stderr.Len()>0{out.WriteString(stderr.String())}
 finish(e,out.String())
}
func (m Model) joinView()string{
 var b strings.Builder;w:=contentWidth(m.Width)
 compactHeader(&b,w,"Joining tunnel")
 stage:=m.JoinStage;if stage<1{stage=1};if stage>len(joinStages){stage=len(joinStages)}
 elapsed:=time.Since(m.JoinStarted).Round(time.Second)
 if m.JoinStarted.IsZero(){elapsed=0}
 label:=fmt.Sprintf("%d / %d stages  •  %s",stage,len(joinStages),elapsed)
 b.WriteString(cyan.Render(clipCell(label,w))+"\n")
 barWidth:=w-4;if barWidth>36{barWidth=36};if barWidth<1{barWidth=1}
 done:=barWidth*(stage-1)/len(joinStages)
 b.WriteString(green.Render(strings.Repeat("━",done))+grey.Render(strings.Repeat("─",barWidth-done))+"\n")
 for i,name:=range joinStages{
  mark,color:="○ ","245"
  if i<stage-1{mark,color="✓ ","42"}else if i==stage-1{mark,color=[]string{"◐ ","◓ ","◑ ","◒ "}[int(elapsed/time.Second)%4],"117"}
  b.WriteString(colored(clipCell(mark+name,w),color)+"\n")
 }
 return strings.TrimRight(b.String(),"\n")
}
