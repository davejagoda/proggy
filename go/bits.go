package main

import "math/bits"
import "fmt"

func main() {
	var i uint
	// 2^4 is bitwise XOR: 010 ^ 100 = 110 (6 in decimal)
	// 1 << 4 is 2 to 4th power
	for i = 0; i < (1 << 4); i++ {
		fmt.Printf("%2d %2d\n", i, bits.Len(i))
	}
}
