package main
import "fmt"
func main() {
	fmt.Print("hii")
	var a =[]int{10,20}
	fmt.Println(a,len(a))
	fmt.Print(a[0])
	a[0]=200
	a=append(a,40)
	fmt.Print(a)
	b:=a[1:3]
	fmt.Print(b)
}