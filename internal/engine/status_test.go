package engine

import (
 "encoding/json"
 "os"
 "testing"
)
func TestRememberLastError(t *testing.T){
 d:=Daemon{Dir:t.TempDir()}
 r:=&record{}
 s:=State{Error:"route collision"}
 d.rememberError("blu",r,&s)
 if s.LastError!="route collision"||s.LastErrorAt<=0{t.Fatal(s)}
 b,e:=os.ReadFile(d.errorPath("blu"));if e!=nil{t.Fatal(e)}
 var history errorHistory;if e=json.Unmarshal(b,&history);e!=nil||history.Message!=s.LastError{t.Fatal(history,e)}
 s=State{Status:"running"}
 d.rememberError("blu",r,&s)
 if s.Error!=""||s.LastError!="route collision"{t.Fatal(s)}
}
