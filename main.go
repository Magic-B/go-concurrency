package main

import (
	"concurrency/miner"
	"concurrency/postman"
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	const minersCount = 100
	const postmenCount = 100

	coal := atomic.Int64{}
	mails := make([]string, 0)

	minerCtx, minerCtxCancel := context.WithCancel(context.Background())
	postmanCtx, postmanCtxCancel := context.WithCancel(context.Background())

	go func() {
		time.Sleep(3 * time.Second)
		minerCtxCancel()
	}()
	
	go func() {
		time.Sleep(6 * time.Second)
		postmanCtxCancel()
	}()

	coalTransferPoint := miner.MinerPool(minerCtx, minersCount)
	mailTransferPoint := postman.PostmanPool(postmanCtx, postmenCount)

	wg := &sync.WaitGroup{}

	wg.Add(1)
	go func() {
		defer wg.Done()

		for v := range coalTransferPoint {
			coal.Add(int64(v))
		}
	}()

	mu := sync.Mutex{}
	
	wg.Add(1)
	go func() {
		defer wg.Done()

		for v := range mailTransferPoint {
			mu.Lock()
			mails = append(mails, v)
			mu.Unlock()
		}
	}()

	wg.Wait()

	fmt.Printf("Добыто %d угля\n", coal.Load())

	mu.Lock()
	fmt.Printf("Доставлено %d писем\n", len(mails))
	mu.Unlock()
}
