package main

import (
 "fmt"
 "github.com/LordDeveloper/echoguard/internal/config"
 "github.com/LordDeveloper/echoguard/internal/engine"
)

func setEndpoint(name,ip string)error{
 return lockEdit(func()error{
  c,e:=read(name);if e!=nil{return e}
  if !config.IPv4(ip){return fmt.Errorf("invalid server B IPv4")}
  old:=c.Network
  if c.Role=="client"{c.Network.RemoteIP=ip}else{c.Network.LocalIP=ip}
  if e=config.Validate(c);e!=nil{return e}
  resolved,e:=engine.ResolveJoinInterface(c,engine.Exec{});if e!=nil{return e}
  // On A, don't silently switch the selected source's physical device.
  if c.Role=="client"&&resolved.Network.Interface!=old.Interface{return fmt.Errorf("source route uses %s instead of configured %s",resolved.Network.Interface,old.Interface)}
  if resolved.Network==old{fmt.Println("Endpoint already matches. No changes made.");return nil}
  if e=config.Write(dir,resolved,false);e!=nil{return e}
  fmt.Printf("Server B endpoint set to %s. Other peer must use the same B IPv4. Keys and subnet unchanged.\n",ip)
  if c.Role=="client"{fmt.Println("Open SetUp Link to obtain the updated invitation.")};return nil
 })
}
