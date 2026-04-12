package main

import "fmt"
 func reverse (s string) {
  var s_reversed string
  for i:=len(s) -1;i>=0;i--{
	s_reversed += string(s[i])
  }
  if s == s_reversed {
	fmt.Println("是回文数")
  }else{
	fmt.Println("不是回文数")
  }
  }
func main() {
  var s string
  fmt.Println("请输入要测试的数字")
  fmt.Scanln(&s)

 
  reverse(s)
}	
