package tui

import "strings"

// Verifier dumps often run to hundreds of lines. Preserve the full output,
// but surface the command and final diagnostic messages before the trace.
func failureDetails(message string)([]DiagnosticSection,string){
 lower:=strings.ToLower(message)
 if !strings.Contains(lower,"tuctl load")&&!(strings.Contains(lower,"libbpf")&&(strings.Contains(lower,"load")||strings.Contains(lower,"verifier"))){
  return []DiagnosticSection{{Title:"Error",Rows:[]DiagnosticRow{{Label:"Details",Value:message,Color:"203"}}}},""
 }
 lines:=strings.Split(strings.TrimSpace(message),"\n")
 details:=[]string{}
 for i:=len(lines)-1;i>=0&&len(details)<6;i--{
  line:=strings.TrimSpace(cleanText(lines[i]));low:=strings.ToLower(line)
  if line==""{continue}
  for _,word:=range []string{"failed","invalid","error","not allowed","permission denied","not supported","cannot","unbounded","unknown","expected"}{
   if strings.Contains(low,word){details=append([]string{clipCell(line,240)},details...);break}
  }
 }
 if len(details)==0{
  for i:=len(lines)-1;i>=0&&len(details)<3;i--{
   if line:=strings.TrimSpace(cleanText(lines[i]));line!=""{details=append([]string{clipCell(line,240)},details...)}
  }
 }
 rows:=[]DiagnosticRow{
  {Label:"Component",Value:"Tutu eBPF loader",Color:"117"},
  {Label:"Failure",Value:"Loading the eBPF program failed. Inspect the final diagnostic lines below.",Color:"203"},
  {Label:"Final messages",Value:strings.Join(details,"\n"),Color:"203"},
  {Label:"Kernel details",Value:"uname -r; journalctl -u echoguard -b -n 80 --no-pager",Color:"245"},
 }
 return []DiagnosticSection{{Title:"Error summary",Rows:rows}},message
}
