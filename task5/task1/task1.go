package main

import "fmt"

func main() {
	numbers := []int{2, 4, 6, 8, 10}
	squares := make(chan int)

	for _, num := range numbers {
		go func(n int) {
			squares <- n * n
		}(num)
	}

	sum := 0
	for range numbers {
		sum += <-squares
	}
	fmt.Println(sum)
}
