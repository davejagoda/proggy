package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("number of arguments:", len(os.Args))
	for i, x := range os.Args {
		fmt.Printf("index: %d value: %s type: %T\n", i, x, x)
	}
}
