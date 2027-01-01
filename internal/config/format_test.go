package config

import (
 "os"
 "path/filepath"
 "reflect"
 "strings"
 "testing"
)
func TestReadableYAML(t *testing.T){
 c,_,e:=Pair(sample());if e!=nil{t.Fatal(e)}
 c.Routes=[]string{"8.8.8.8/32"};c.Ports=[]string{"tcp://123=321"}
 d:=t.TempDir();if e=Write(d,c,true);e!=nil{t.Fatal(e)}
 p:=filepath.Join(d,c.Name+".yaml")
 b,e:=os.ReadFile(p);if e!=nil{t.Fatal(e)}
 for _,part:=range []string{"\n\nnetwork:\n  interface:","\n\ntunnel:\n  local_addr:","\n\nsecurity:\n  private_key:","\n\nprofile:","\n\nroutes:\n","\n\nports:\n"}{if !strings.Contains(string(b),part){t.Fatalf("missing spacing %q",part)}}
 got,e:=Read(p);if e!=nil{t.Fatal(e)};if !reflect.DeepEqual(got,c){t.Fatal("formatting changed config semantics")}
}
