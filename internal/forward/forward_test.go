package forward
import("testing";"net";"encoding/hex";"strings")
func TestProxy(t *testing.T){a:=&net.TCPAddr{IP:net.ParseIP("192.0.2.1"),Port:1000};b:=&net.TCPAddr{IP:net.ParseIP("198.51.100.1"),Port:443};if string(proxyHeader(a,b,1))!="PROXY TCP4 192.0.2.1 198.51.100.1 1000 443\r\n"{t.Fatal("v1")};if h:=hex.EncodeToString(proxyHeader(a,b,2));!strings.HasSuffix(h,"c0000201c633640103e801bb")||len(h)!=56{t.Fatal(h)}}
