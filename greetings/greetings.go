package greetings

import "fmt"

// Returnes "Hello, yours name"
func Hello(name string) string {

	message := fmt.Sprintf("Hello, %v. Welcome!", name)
	return message

}