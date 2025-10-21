package main

import (
	"errors"
	"fmt"
)

func main() {
	a, b, err := gooo(10, 0)
	if err != nil {
		fmt.Println(err.Error())
	} else {
		fmt.Println(a)
		fmt.Println(b)

}
fmt.Println("good morning")}

func gooo (a int, b int) (int, int, error) {
	var err error
	if b == 0 {
		err = errors.New("good night")
		return 0, 0, err
	}
	return a / b, a % b, err

}
