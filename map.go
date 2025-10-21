package main
import 
"fmt"
func main(){
	fmt.Println("good motning")
	menu:=map[string]int{
		"hii":2,
		"hello":4,
		"bye":5,
	}
	fmt.Print(menu)
	fmt.Println(menu["hii"])
}