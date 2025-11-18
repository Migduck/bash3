package main

import (
	"fmt"
)

func main() {
	numbers := []int{14, 88, 228, 1337, 52, 69, 2004, 777}

	ch1 := make(chan int)
	ch2 := make(chan int)

	go func() {
		for _, n := range numbers {
			ch1 <- n
		}
		close(ch1)
	}()

	go func() {
		for n := range ch1 {
			ch2 <- n * 2
		}
		close(ch2)
	}()

	for out := range ch2 {
		fmt.Println(out)
	}
}
