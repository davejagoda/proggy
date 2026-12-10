// need at least 2 arguments:
// how many to choose
// list of values
// go get github.com/mxschmitt/golang-combinations

/*
This:
   time go run combinations.go 2 $(echo {a..z}) $(echo {A..J})
takes a little over 2 minutes to run
While this:
   time go run combinations.go 2 $(echo {a..z}) $(echo {A..K})
takes a little over 4 minutes to run
*/

package main

import (
	"fmt"
	"github.com/mxschmitt/golang-combinations"
	"log"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) < 3 {
		log.Fatal("need 2 or more args: # of items and set of values")
	}
	r, err := strconv.Atoi(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	n := os.Args[2:]
	fmt.Printf("r: %d\n", r)
	fmt.Println("set: ", n)
	fmt.Println("set size: ", len(n))
	c := combinations.Combinations(n, r)
	fmt.Println("combinations size: ", len(c))
	fmt.Println("combinations")
	fmt.Println(c)
}
