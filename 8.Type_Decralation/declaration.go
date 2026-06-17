package main

import "fmt"

func main() {
	type noKTP string
	type merried bool

	var noKTPsaya noKTP = "1234567890"
	var statusMerried merried = false
	fmt.Println(noKTPsaya)
	fmt.Println(statusMerried)
}
