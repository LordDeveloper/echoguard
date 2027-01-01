package engine

import (
 "encoding/hex"
 "fmt"
 "strconv"

 "github.com/LordDeveloper/echoguard/internal/config"
)

// MSSTableName is unique per tunnel and does not overlap the exit NAT table.
func MSSTableName(name string)string{return "eg_mss_"+hex.EncodeToString([]byte(name))}

func (i *Instance) setupMSS()error{
 c:=i.C
 limit,e:=config.MSSLimit(c.Tunnel.MTU,c.MSS);if e!=nil{return e};if limit==0{return nil}
 table:=MSSTableName(c.Name)
 if _,e:=i.R.Run("nft","list","table","ip",table);e==nil{return fmt.Errorf("MSS table %s already exists; refusing to replace it",table)}
 if e=i.owned("nft",[]string{"create","table","ip",table},[]string{"delete","table","ip",table});e!=nil{return e}
 for _,hook:=range []string{"input","output","forward"}{
  if e=i.run("nft","add","chain","ip",table,hook,fmt.Sprintf("{ type filter hook %s priority mangle; policy accept; }",hook));e!=nil{return e}
  dirs:=[]string{"iifname","oifname"};if hook=="input"{dirs=[]string{"iifname"}}else if hook=="output"{dirs=[]string{"oifname"}}
  for _,dir:=range dirs{
   // SYN and SYN/ACK only: never increase an already lower MSS.
   n:=strconv.Itoa(limit)
   if e=i.run("nft","add","rule","ip",table,hook,dir,strconv.Quote(c.Name),"tcp","flags","&","syn","==","syn","tcp","option","maxseg","size",">",n,"counter","tcp","option","maxseg","size","set",n);e!=nil{return e}
  }
 }
 return nil
}
