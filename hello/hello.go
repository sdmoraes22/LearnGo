package main

import (
	"fmt"

	"example.com/greetings"
)

func main() {
	message := greetings.Hello("Cristiano")
	fmt.Println(message)
}
