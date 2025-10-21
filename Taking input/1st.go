package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	raeder := bufio.NewReader(os.Stdin)
	fmt.Print("Enter your name: ")
	suuu, _ := raeder.ReadString('\n')
	fmt.Println("hello <", suuu)

}
