package main

import (
	"fmt"
	"time"
)

func main() {
	start := time.Now()

	sum := 0
	for x := 0; x <= 100000; x++ {
		sum += x
	}

	elapsed := time.Since(start)
	
	fmt.Println(sum)
	fmt.Printf("time taken to complete: %v\n", elapsed.Nanoseconds())
}
