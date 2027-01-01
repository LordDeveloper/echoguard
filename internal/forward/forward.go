package forward

import (
 "context"
 "encoding/binary"
 "fmt"
 "io"
 "net"
 "strconv"
 "sync"
 "time"

 "github.com/LordDeveloper/echoguard/internal/config"
)

// Group owns userspace port relays only; no global forwarding or firewall changes.
type Group struct {
 ctx context.Context
 cancel context.CancelFunc
 closers []io.Closer
 done sync.WaitGroup
 sessions chan struct{}
}
func Start(ms []config.Mapping,local,remote string)(*Group,error){
 ctx,cancel:=context.WithCancel(context.Background())
 g:=&Group{ctx:ctx,cancel:cancel,sessions:make(chan struct{},1024)}
 for _,m:=range ms {
  addr:=net.JoinHostPort(m.Listen,strconv.Itoa(m.From));target:=net.JoinHostPort(remote,strconv.Itoa(m.To))
  if m.Proto=="tcp" {
   l,e:=net.Listen("tcp4",addr);if e!=nil{g.Close();return nil,fmt.Errorf("%s: %w",m.Label(),e)}
   g.closers=append(g.closers,l);g.done.Add(1);go g.tcp(l,local,target,m.Proxy)
  } else {
   a,e:=net.ResolveUDPAddr("udp4",addr);if e!=nil{g.Close();return nil,e}
   l,e:=net.ListenUDP("udp4",a);if e!=nil{g.Close();return nil,fmt.Errorf("%s: %w",m.Label(),e)}
   g.closers=append(g.closers,l);g.done.Add(1);go g.udp(l,local,target)
  }
 }
 return g,nil
}
func(g *Group) Close(){g.cancel();for _,c:=range g.closers{_ = c.Close()};g.done.Wait()}
func proxyHeader(src,dst *net.TCPAddr,v int) []byte {
 if v==1 {return []byte(fmt.Sprintf("PROXY TCP4 %s %s %d %d\r\n",src.IP,dst.IP,src.Port,dst.Port))}
 b:=[]byte{13,10,13,10,0,13,10,81,85,73,84,10,0x21,0x11,0,12}
 b=append(b,src.IP.To4()...);b=append(b,dst.IP.To4()...);b=binary.BigEndian.AppendUint16(b,uint16(src.Port));return binary.BigEndian.AppendUint16(b,uint16(dst.Port))
}
func(g *Group) tcp(l net.Listener,local,target string,pp int){
 defer g.done.Done()
 for {c,e:=l.Accept();if e!=nil{return}
  select{case g.sessions<-struct{}{}:default:c.Close();continue}
  g.done.Add(1);go func(c net.Conn){
   defer g.done.Done();defer func(){<-g.sessions}();defer c.Close()
   stop:=context.AfterFunc(g.ctx,func(){c.Close()});defer stop()
   d:=net.Dialer{Timeout:10*time.Second,LocalAddr:&net.TCPAddr{IP:net.ParseIP(local)}}
   peer,e:=d.DialContext(g.ctx,"tcp4",target);if e!=nil{return};defer peer.Close()
   stop2:=context.AfterFunc(g.ctx,func(){peer.Close()});defer stop2()
   if pp!=0{_ = peer.SetWriteDeadline(time.Now().Add(10*time.Second));h:=proxyHeader(c.RemoteAddr().(*net.TCPAddr),c.LocalAddr().(*net.TCPAddr),pp);if _,e=io.Copy(peer,bytesReader(h));e!=nil{return};_ = peer.SetWriteDeadline(time.Time{})}
   var w sync.WaitGroup;w.Add(2)
   go func(){defer w.Done();_,_=io.Copy(peer,c);_ = peer.(*net.TCPConn).CloseWrite()}()
   go func(){defer w.Done();_,_=io.Copy(c,peer);_ = c.(*net.TCPConn).CloseWrite()}()
   w.Wait()
  }(c)
 }
}
type byteReader struct{b []byte}
func bytesReader(b []byte)*byteReader{return &byteReader{b}}
func(r *byteReader) Read(p []byte)(int,error){if len(r.b)==0{return 0,io.EOF};n:=copy(p,r.b);r.b=r.b[n:];return n,nil}
func(g *Group) udp(l *net.UDPConn,local,target string){
 defer g.done.Done()
 dst,e:=net.ResolveUDPAddr("udp4",target);if e!=nil{return}
 var mu sync.Mutex
 clients:=map[string]*net.UDPConn{}
 defer func(){mu.Lock();for _,c:=range clients{c.Close()};mu.Unlock()}()
 buf:=make([]byte,65535)
 for {n,a,e:=l.ReadFromUDP(buf);if e!=nil{return};key:=a.String()
  mu.Lock();c:=clients[key]
  if c==nil {
   select{case g.sessions<-struct{}{}:default:mu.Unlock();continue}
   c,e=net.DialUDP("udp4",&net.UDPAddr{IP:net.ParseIP(local)},dst)
   if e!=nil{<-g.sessions;mu.Unlock();continue}
   clients[key]=c;g.done.Add(1)
   go func(c *net.UDPConn,a *net.UDPAddr,key string){
    defer g.done.Done();defer func(){mu.Lock();if clients[key]==c{delete(clients,key)};mu.Unlock();c.Close();<-g.sessions}()
    b:=make([]byte,65535);for{_ = c.SetReadDeadline(time.Now().Add(90*time.Second));n,e:=c.Read(b);if e!=nil{return};_,_=l.WriteToUDP(b[:n],a)}
   }(c,a,key)
  }
  mu.Unlock();_ = c.SetWriteDeadline(time.Now().Add(time.Second));_,_=c.Write(buf[:n])
 }
}
