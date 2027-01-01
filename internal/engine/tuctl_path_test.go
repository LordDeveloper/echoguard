package engine

import (
 "os"
 "path/filepath"
 "testing"
)

func TestManagedTuctlPreferredOnlyWhenExecutable(t *testing.T){
 path:=filepath.Join(t.TempDir(),"tuctl")
 calls:=0
 lookup:=func(name string)(string,error){calls++;if name!="tuctl"{t.Fatalf("unexpected lookup %s",name)};return "/usr/sbin/tuctl",nil}
 p,e:=resolveTuctlPath(path,lookup);if e!=nil||p!="/usr/sbin/tuctl"||calls!=1{t.Fatal("missing managed backend must fall back")}
 if e=os.WriteFile(path,[]byte("test"),0600);e!=nil{t.Fatal(e)}
 p,e=resolveTuctlPath(path,lookup);if e!=nil||p!="/usr/sbin/tuctl"||calls!=2{t.Fatal("non-executable backend must fall back")}
 if e=os.Chmod(path,0700);e!=nil{t.Fatal(e)}
 p,e=resolveTuctlPath(path,lookup);if e!=nil||p!=path||calls!=2{t.Fatal("managed executable must take precedence")}
}
