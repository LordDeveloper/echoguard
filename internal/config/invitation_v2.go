package config

import (
 "bytes"
 "encoding/base64"
 "encoding/binary"
 "encoding/json"
 "fmt"
 "io"
 "net/netip"
)

const inviteMagic = "EG2"
var inviteProfiles = []string{"balanced","performance","low-resource","restricted","gaming","custom"}

type inviteHeader struct {
 Expires int64
 Flags, NameLen, InterfaceLen, Profile, Prefix, UID uint8
 Port, MTU, Keepalive uint16
 Local, Remote, InnerLocal, InnerRemote [4]byte
}
type inviteExtra struct {
 Routes []string `json:"r,omitempty"`
 AllowedIPs []string `json:"a,omitempty"`
 Ports []string `json:"p,omitempty"`
 MSS string `json:"m,omitempty"`
}

func encodeInviteV2(c Config, expires int64)([]byte,error){
 if e:=Validate(c);e!=nil{return nil,e}
 h:=inviteHeader{Expires:expires,NameLen:uint8(len(c.Name)),InterfaceLen:uint8(len(c.Network.Interface)),UID:uint8(c.Tunnel.UID),Port:uint16(c.Tunnel.Port),MTU:uint16(c.Tunnel.MTU),Keepalive:uint16(c.Tunnel.Keepalive)}
 if c.Enabled{h.Flags|=1};if c.Exit{h.Flags|=2};if c.Security.PSK!=""{h.Flags|=4}
 if len(c.Routes)+len(c.AllowedIPs)+len(c.Ports)>0||c.MSS!=""{h.Flags|=8}
 for i,p:=range inviteProfiles{if p==c.Profile{h.Profile=uint8(i)}}
 h.Local=netip.MustParseAddr(c.Network.LocalIP).As4();h.Remote=netip.MustParseAddr(c.Network.RemoteIP).As4()
 a,b:=netip.MustParsePrefix(c.Tunnel.LocalAddr),netip.MustParsePrefix(c.Tunnel.RemoteAddr)
 h.InnerLocal=a.Addr().As4();h.InnerRemote=b.Addr().As4();h.Prefix=uint8(a.Bits())
 var out bytes.Buffer
 out.WriteString(inviteMagic)
 if e:=binary.Write(&out,binary.BigEndian,h);e!=nil{return nil,e}
 out.WriteString(c.Name);out.WriteString(c.Network.Interface)
 for _,k:=range []string{c.Security.PrivateKey,c.Security.PeerPublicKey,c.Security.PSK}{if k!=""{raw,e:=base64.StdEncoding.DecodeString(k);if e!=nil{return nil,e};out.Write(raw)}}
 if h.Flags&8!=0{b,e:=json.Marshal(inviteExtra{Routes:c.Routes,AllowedIPs:c.AllowedIPs,Ports:c.Ports,MSS:c.MSS});if e!=nil{return nil,e};out.Write(b)}
 if base64.RawURLEncoding.EncodedLen(out.Len())+len("echoguard://")>65536{return nil,fmt.Errorf("invitation too large")}
 return out.Bytes(),nil
}
func decodeInviteV2(b []byte)(invitation,error){
 var i invitation
 if len(b)<len(inviteMagic)||string(b[:len(inviteMagic)])!=inviteMagic{return i,fmt.Errorf("invalid invitation header")}
 r:=bytes.NewReader(b[len(inviteMagic):]);var h inviteHeader
 if e:=binary.Read(r,binary.BigEndian,&h);e!=nil{return i,e}
 if h.Flags&^uint8(15)!=0||int(h.Profile)>=len(inviteProfiles)||h.NameLen<1||h.NameLen>15||h.InterfaceLen<1||h.InterfaceLen>15||(h.Prefix!=30&&h.Prefix!=31){return i,fmt.Errorf("invalid invitation fields")}
 read:=func(n int)([]byte,error){p:=make([]byte,n);_,e:=io.ReadFull(r,p);return p,e}
 name,e:=read(int(h.NameLen));if e!=nil{return i,e};iface,e:=read(int(h.InterfaceLen));if e!=nil{return i,e}
 k1,e:=read(32);if e!=nil{return i,e};k2,e:=read(32);if e!=nil{return i,e}
 enc:=base64.StdEncoding.EncodeToString
 c:=Config{Name:string(name),Role:"server",Enabled:h.Flags&1!=0,Exit:h.Flags&2!=0,Profile:inviteProfiles[h.Profile],
 Network:Network{string(iface),netip.AddrFrom4(h.Local).String(),netip.AddrFrom4(h.Remote).String()},
 Tunnel:Tunnel{netip.PrefixFrom(netip.AddrFrom4(h.InnerLocal),int(h.Prefix)).String(),netip.PrefixFrom(netip.AddrFrom4(h.InnerRemote),int(h.Prefix)).String(),int(h.UID),int(h.Port),int(h.MTU),int(h.Keepalive)},
 Security:Security{PrivateKey:enc(k1),PeerPublicKey:enc(k2)}}
 if h.Flags&4!=0{k,e:=read(32);if e!=nil{return i,e};c.Security.PSK=enc(k)}
 if h.Flags&8!=0{var extra inviteExtra;d:=json.NewDecoder(r);d.DisallowUnknownFields();if e:=d.Decode(&extra);e!=nil{return i,e};var trailing any;if d.Decode(&trailing)!=io.EOF{return i,fmt.Errorf("trailing invitation data")};c.Routes,c.AllowedIPs,c.Ports,c.MSS=extra.Routes,extra.AllowedIPs,extra.Ports,extra.MSS}else if r.Len()!=0{return i,fmt.Errorf("trailing invitation data")}
 return invitation{2,h.Expires,c},nil
}
