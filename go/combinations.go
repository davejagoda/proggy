// need at least 2 arguments:
// how many to choose
// list of values
// go get github.com/mxschmitt/golang-combinations

package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"github.com/mxschmitt/golang-combinations"
)

func main() {
	if len(os.Args) < 3 {
		log.Fatal("require at least 2 args: number of items and values")
	}
	r, err := strconv.Atoi(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	n := os.Args[2:]
	fmt.Printf("r: %d\n", r)
	fmt.Println("set: ", n)
	fmt.Println("Combinations")
	fmt.Println(combinations.Combinations(n, r))
}
