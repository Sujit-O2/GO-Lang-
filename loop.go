package main
import "fmt"
func main(){
	//for loop
 for i:=0;i<10;i++{
	fmt.Println(i)
 }
 s:="hii i am sujit "
 for i:=0;i<len(s);i++{
	fmt.Println(string(s[i]))

 }
 for _,vlue:=range s{
	fmt.Println(" ",string(vlue))
 }
 gooo()

}