package main

import "fmt"

func main() {
	fmt.Println(greater("World"))
}

func greater(name string) string {
	return "Hello, " + name + "!"
}
