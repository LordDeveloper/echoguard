package main

import (
 "fmt"
 "strings"

 "github.com/LordDeveloper/echoguard/internal/config"
)

func setMSS(name,value string)error{
 return lockEdit(func()error{
  c,e:=read(name);if e!=nil{return e}
  value=strings.ToLower(strings.TrimSpace(value))
  if value==""||value=="0"{value="off"}
  if _,e=config.MSSLimit(c.Tunnel.MTU,value);e!=nil{return e}
  if c.MSS==value||(c.MSS==""&&value=="off"){fmt.Println("MSS already set; no changes made.");return nil}
  c.MSS=value
  if e=config.Write(dir,c,false);e!=nil{return e}
  fmt.Printf("TCP MSS for %s: %s. The daemon will reapply this tunnel only.\n",name,config.MSSLabel(c.Tunnel.MTU,c.MSS))
  return nil
 })
}
