package postman

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func Postman(ch chan<- string, wg *sync.WaitGroup, ctx context.Context, n int, mail string) {
	defer wg.Done()

	fmt.Printf("Я почтальон %d. Я взял письмо!\n", n)

	for {
		select {
		case <-ctx.Done():
			fmt.Printf("Я почтальон %d. Моя смена закончилась\n", n)
			return
		case <- time.After(1 * time.Second):
			fmt.Printf("Я почтальон %d. Я донёс письмо \"%s\" до почты\n", n, mail)
		}

		select {
		case <-ctx.Done():
			fmt.Printf("Я почтальон %d. Моя смена закончилась\n", n)
			return
		case ch <- mail:
			fmt.Printf("Я почтальон %d. Я передал письмо: \"%s\"\n", n, mail)
		}
	}
}

func PostmanPool(ctx context.Context, count int) <-chan string {
	ch := make(chan string)
	wg := &sync.WaitGroup{}

	for i := 1; i <= count; i++ {
		wg.Add(1)
		go Postman(ch, wg, ctx, i, mailForPostman(i))
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	return ch
}

func mailForPostman(n int) string {
	mails := map[int]string{
		1: "Семейный привет",
		2: "Приглашение от друга",
		3: "Информация от автосервиса",
	}

	mail, ok := mails[n]
	if !ok {
		return "Лотерея"
	}

	return mail
}
