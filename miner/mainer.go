package miner

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func Miner(ch chan<- int, wg *sync.WaitGroup, ctx context.Context, n, power int) {
	defer wg.Done()

	fmt.Printf("Я шахтёр %d. Я приступил к работе!\n", n)

	for {
		select {
		case <-ctx.Done():
			fmt.Printf("Я шахтёр %d. Моя смена закончилась!\n", n)
			return
		case <- time.After(1 * time.Second):
			fmt.Printf("Я шахтёр %d. Я добыл %d угля\n", n, power)
		}

		select {
		case <-ctx.Done():
			fmt.Printf("Я шахтёр %d. Моя смена закончилась!\n", n)
		case ch <- power:
			fmt.Printf("Я шахтёр %d. Я передал %d угля\n", n, power)
		}
	}
}

func MinerPool(ctx context.Context, count int) <-chan int {
	ch := make(chan int)
	wg := &sync.WaitGroup{}

	for i := 1; i <= count; i++ {
		wg.Add(1)
		go Miner(ch, wg, ctx, i, i*10)
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	return ch
}
