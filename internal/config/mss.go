package config

import (
 "fmt"
 "strconv"
 "strings"
)

// MSSLimit returns the IPv4 TCP payload limit. Empty/off leaves existing
// configurations untouched; auto uses the configured inner MTU minus 40.
func MSSLimit(mtu int,setting string)(int,error){
 s:=strings.ToLower(strings.TrimSpace(setting))
 switch s{
 case "","off","0":return 0,nil
 case "auto":if mtu>=128&&mtu<=1420{return mtu-40,nil};return 0,fmt.Errorf("MSS auto requires a valid IPv4 MTU")
 }
 n,e:=strconv.Atoi(s)
 if e!=nil||n<48||n>mtu-40{return 0,fmt.Errorf("MSS must be auto, off, or 48..%d (MTU minus 40)",mtu-40)}
 return n,nil
}
func MSSLabel(mtu int,setting string)string{
 n,e:=MSSLimit(mtu,setting);if e!=nil{return "Invalid"}
 if n==0{return "Off"}
 if strings.EqualFold(strings.TrimSpace(setting),"auto"){return fmt.Sprintf("Auto (%d bytes)",n)}
 return fmt.Sprintf("%d bytes",n)
}
