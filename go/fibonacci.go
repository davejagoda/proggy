package main

/*
for i in $(echo {0..50}); do go run fibonacci.go $i; done
*/

import "fmt"
import "log"
import "os"
import "strconv"

func fib(n int) int {
	if 0 == n {
		return 1
	}
	if 1 == n {
		return 1
	}
	return fib(n-1) + fib(n-2)
}

func main() {
	if len(os.Args) != 2 {
		log.Fatal("need exactly one argument: which fibonacci #")
	}
	n, err := strconv.Atoi(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%2d%12d\n", n, fib(n))
}
