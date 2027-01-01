package config

import (
 "bytes"
 "strings"

 "gopkg.in/yaml.v3"
)

// Format renders the same YAML schema with readable two-space indentation and
// whitespace between logical sections. Only generated YAML is split here;
// multiline values and sequence entries always remain indented.
func Format(c Config) ([]byte,error) {
 var raw bytes.Buffer
 enc:=yaml.NewEncoder(&raw)
 enc.SetIndent(2)
 if e:=enc.Encode(c);e!=nil{return nil,e}
 if e:=enc.Close();e!=nil{return nil,e}
 var out strings.Builder
 for i,line:=range strings.Split(strings.TrimSuffix(raw.String(),"\n"),"\n"){
  if i>0 {
   if key,_,ok:=strings.Cut(line,":");ok{
    switch key{
    case "network","tunnel","security","profile","mss","routes","allowed_ips","exit","ports":
     out.WriteByte('\n')
    }
   }
  }
  out.WriteString(line);out.WriteByte('\n')
 }
 return []byte(out.String()),nil
}
