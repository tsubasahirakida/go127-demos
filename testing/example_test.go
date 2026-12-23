package main

import "fmt"

func ExampleParsePriority() {
	p, err := ParsePriority("high")
	fmt.Println(p, err)
	// Output: 3 <nil>
}
