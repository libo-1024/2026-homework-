package main
import (
	"fmt"
	"sort"
)

	type pair struct {
		char   rune
		count int
	}

func main(){
var s string 
fmt.Println("Enter a string: ")
fmt.Scanln(&s)

m:=make(map[rune]int)

for _,c := range s{
   m[c] = m[c]+1
}

for k,v := range m{
   fmt.Printf("%c: %d\n",k,v)

}
var pairs []pair
for k,v := range m{
   pairs = append(pairs,pair{k,v})
}
sort.Slice(pairs, func(i, j int) bool {
   return pairs[i].count > pairs[j].count
})
fmt.Printf("最大出现次数的字符及其出现次数值: %c : %d\n", pairs[0].char, pairs[0].count)
}