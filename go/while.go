package main

import "fmt"

func main() {
	count := 0
	for true {
		if count > 9 {
			break
		}
		fmt.Println(count)
		count++
	}
}
