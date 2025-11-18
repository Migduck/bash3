package main

import (
	"fmt"
	"sync"
)

func main() {
	var mutex sync.Mutex
	mapa := make(map[int]string)

	var wg sync.WaitGroup
	wg.Add(5)

	names := []string{"German", "Leonid", "Semyon", "Ignat", "Vova"}

	for i := 0; i < 5; i++ {
		go func(n int) {
			defer wg.Done()
			mutex.Lock()
			mapa[n] = names[n]
			mutex.Unlock()
		}(i)
	}

	wg.Wait()
	fmt.Println("Мапа:", mapa)
}
