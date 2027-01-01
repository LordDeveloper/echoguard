package config
import("testing";"path/filepath")
func TestMSSLimitAndInvitation(t *testing.T){
 for setting,want:=range map[string]int{"":0,"off":0,"0":0,"auto":1240,"1200":1200,"48":48}{
  n,e:=MSSLimit(1280,setting);if e!=nil||n!=want{t.Fatalf("%q: %d %v",setting,n,e)}
 }
 for _,s:=range []string{"47","1241","bad","-1"}{if _,e:=MSSLimit(1280,s);e==nil{t.Fatalf("invalid MSS accepted: %s",s)}}
 c:=sample();c.MSS="auto";a,b,e:=Pair(c);if e!=nil{t.Fatal(e)}
 link,e:=JoinLink(b);if e!=nil{t.Fatal(e)};got,e:=DecodeJoin(link);if e!=nil||got.MSS!="auto"{t.Fatal("MSS lost in invitation",e)}
 a.MSS="1200";link,e=RefreshJoin(link,a);if e!=nil{t.Fatal(e)};got,e=DecodeJoin(link);if e!=nil||got.MSS!="1200"{t.Fatal("MSS lost on refresh",e)}
 d:=t.TempDir();if e=Write(d,a,true);e!=nil{t.Fatal(e)};got,e=Read(filepath.Join(d,a.Name+".yaml"));if e!=nil||got.MSS!="1200"{t.Fatal("MSS lost in YAML",e)}
}
