package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"
)

func worker(ctx context.Context, id int, ch <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			fmt.Printf("Worker %d завершил работу\n", id)
			return
		case job, ok := <-ch:
			if !ok {
				fmt.Printf("Worker %d: канал закрыт, выхожу\n", id)
				return
			}
			fmt.Printf("Worker %d получил: %d\n", id, job)
		}
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Используйте: go run main.go <количество_воркеров>")
		return
	}

	workers, err := strconv.Atoi(os.Args[1])
	if err != nil || workers <= 0 {
		fmt.Println("Количество воркеров должно быть положительным числом")
		return
	}

	ctx, cancel := context.WithCancel(context.Background())

	ch := make(chan int)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT)

	var wg sync.WaitGroup
	wg.Add(workers)

	for i := 1; i <= workers; i++ {
		go worker(ctx, i, ch, &wg)
	}

	go func() {
		<-sigChan
		fmt.Println("\nCtrl+C получено, завершение...")
		cancel()
		close(ch)
	}()

	data := 1
	for {
		select {
		case <-ctx.Done():
			wg.Wait()
			fmt.Println("Все воркеры завершены. Выход.")
			return
		default:
			ch <- data
			data++
			time.Sleep(500 * time.Millisecond)
		}
	}
}
