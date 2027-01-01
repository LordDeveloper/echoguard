package main

import (
 "strings"
 "testing"
)

func TestNoPublicPortCommand(t *testing.T){
 err:=run([]string{"port","add","eg","123"})
 if err==nil||!strings.Contains(err.Error(),"unknown command"){t.Fatalf("public port command must not be available: %v",err)}
}
