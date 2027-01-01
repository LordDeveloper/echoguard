package forward
import("testing";"net";"encoding/hex";"strings";"fmt";"time";"bufio";"io";"github.com/LordDeveloper/echoguard/internal/config")
func TestProxy(t *testing.T){a:=&net.TCPAddr{IP:net.ParseIP("192.0.2.1"),Port:1000};b:=&net.TCPAddr{IP:net.ParseIP("198.51.100.1"),Port:443};if string(proxyHeader(a,b,1))!="PROXY TCP4 192.0.2.1 198.51.100.1 1000 443\r\n"{t.Fatal("v1")};if h:=hex.EncodeToString(proxyHeader(a,b,2));!strings.HasSuffix(h,"c0000201c633640103e801bb")||len(h)!=56{t.Fatal(h)}}
func TestTCPRelay(t *testing.T){
 target,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{t.Fatal(e)};defer target.Close()
 probe,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{t.Fatal(e)}
 p:=probe.Addr().(*net.TCPAddr).Port;probe.Close()
 g,e:=Start([]config.Mapping{{Proto:"tcp",Listen:"127.0.0.1",From:p,To:target.Addr().(*net.TCPAddr).Port,Proxy:1}},"127.0.0.1","127.0.0.1");if e!=nil{t.Fatal(e)};defer g.Close()
 c,e:=net.DialTimeout("tcp4",fmt.Sprintf("127.0.0.1:%d",p),time.Second);if e!=nil{t.Fatal(e)};defer c.Close();_ = c.SetDeadline(time.Now().Add(3*time.Second))
 if _,e=c.Write([]byte("hello"));e!=nil{t.Fatal(e)}
 _ = target.(*net.TCPListener).SetDeadline(time.Now().Add(3*time.Second));peer,e:=target.Accept();if e!=nil{t.Fatal(e)};defer peer.Close()
 _ = peer.SetDeadline(time.Now().Add(3*time.Second));r:=bufio.NewReader(peer);line,e:=r.ReadString('\n');if e!=nil||!strings.HasPrefix(line,"PROXY TCP4 127.0.0.1 127.0.0.1 "){t.Fatalf("%q %v",line,e)}
 payload:=make([]byte,5);if _,e=io.ReadFull(r,payload);e!=nil||string(payload)!="hello"{t.Fatal(e,string(payload))}
 if _,e=peer.Write([]byte("world"));e!=nil{t.Fatal(e)};if _,e=io.ReadFull(c,payload);e!=nil||string(payload)!="world"{t.Fatal(e,string(payload))}
}
func TestUDPRelay(t *testing.T){
 target,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:net.IPv4(127,0,0,1)});if e!=nil{t.Fatal(e)};defer target.Close()
 probe,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:net.IPv4(127,0,0,1)});if e!=nil{t.Fatal(e)};p:=probe.LocalAddr().(*net.UDPAddr).Port;probe.Close()
 g,e:=Start([]config.Mapping{{Proto:"udp",Listen:"127.0.0.1",From:p,To:target.LocalAddr().(*net.UDPAddr).Port}},"127.0.0.1","127.0.0.1");if e!=nil{t.Fatal(e)};defer g.Close()
 c,e:=net.DialUDP("udp4",nil,&net.UDPAddr{IP:net.IPv4(127,0,0,1),Port:p});if e!=nil{t.Fatal(e)};defer c.Close();_ = c.SetDeadline(time.Now().Add(3*time.Second));_ = target.SetDeadline(time.Now().Add(3*time.Second))
 if _,e=c.Write([]byte("hello"));e!=nil{t.Fatal(e)};b:=make([]byte,16);n,a,e:=target.ReadFromUDP(b);if e!=nil||string(b[:n])!="hello"{t.Fatal(e)}
 if _,e=target.WriteToUDP([]byte("world"),a);e!=nil{t.Fatal(e)};n,e=c.Read(b);if e!=nil||string(b[:n])!="world"{t.Fatal(e)}
}
