package main

/*
   unit square
   go run distance.go 0 0 1 1
   the examiner's triangle:
   go run distance.go 0 0 3 4
*/

import (
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 5 {
		log.Fatal("require exactly 4 arguments: x0 y0 x1 y1")
	}
	x0, err := strconv.Atoi(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	y0, err := strconv.Atoi(os.Args[2])
	if err != nil {
		log.Fatal(err)
	}
	x1, err := strconv.Atoi(os.Args[3])
	if err != nil {
		log.Fatal(err)
	}
	y1, err := strconv.Atoi(os.Args[4])
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(x0, y0, x1, y1)
	x_dist := math.Abs(float64(x0 - x1))
	y_dist := math.Abs(float64(y0 - y1))
	fmt.Println(x_dist, y_dist)
	fmt.Println(math.Hypot(x_dist, y_dist))
}
