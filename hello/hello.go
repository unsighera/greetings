package main

import (
	"fmt"
	"greetings"
)

func main() {

	// Gets greeting message and show it
	message := greetings.Hello("unsighera")
	fmt.Println(message)

}