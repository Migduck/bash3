package main

import "fmt"

func main() {
	var x int
	fmt.Print("Введите число: ")
	fmt.Scan(&x)
	for x < 12307 {
		{
			if x >= 0 && x%7 != 0 && x%9 != 0 {
				x = (x + 2) * 3
			}
			if x < 0 {
				x *= -1
			}
			if x%7 == 0 {
				x *= 39
			}
			if x%9 == 0 {
				x *= 13
				x += 1

			}

		}

		{
			if x%13 == 0 && x%9 == 0 {
				fmt.Println("service error")
				break
			} else {
				x += 1
			}

		}
	}
	fmt.Println(x)
}
