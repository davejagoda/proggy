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

// go run combinations.go 2 a b c d

package main

import (
	"fmt"
	"github.com/mxschmitt/golang-combinations"
	"log"
	"os"
	"strconv"
)

/* i is the index - the binary value to start the search
   returns updated index and combination found
   returns index of 0 if nothing found

   from https://github.com/mxschmitt/golang-combinations

For input slice {"A", "B", "C", "D"} there are 2^4 - 1 = 15 binary
combinations, so mapping each bit position to a slice index and
selecting the entry for binary 1 and discarding for binary 0 gives the
full subset as:

1	=	0001	=>	---A	=>	{"A"}
2	=	0010	=>	--B-	=>	{"B"}
3	=	0011	=>	--BA	=>	{"A", "B"}
4	=	0100	=>	-C--	=>	{"C"}
5	=	0101	=>	-C-A	=>	{"A", "C"}
6	=	0110	=>	-CB-	=>	{"B", "C"}
7	=	0111	=>	-CBA	=>	{"A", "B", "C"}
8	=	1000	=>	D---	=>	{"D"}
9	=	1001	=>	D--A	=>	{"A", "D"}
10	=	1010	=>	D-B-	=>	{"B", "D"}
11	=	1011	=>	D-BA	=>	{"A", "B", "D"}
12	=	1100	=>	DC--	=>	{"C", "D"}
13	=	1101	=>	DC-A	=>	{"A", "C", "D"}
14	=	1110	=>	DCB-	=>	{"B", "C", "D"}
15	=	1111	=>	DCBA	=>	{"A", "B", "C", "D"}

   The downside of this approach is you need to create the whole set
   before you can get any results.

*/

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
	fmt.Println("set:", n)
	fmt.Println("set size:", len(n))
	c := combinations.Combinations(n, r)
	fmt.Println("combinations size:", len(c))
	fmt.Println("combinations")
	for _, cc := range c {
		fmt.Println(cc)
	}
}
