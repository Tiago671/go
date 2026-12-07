package conceitos

import (
	"fmt"
	"sync"
)
func num(n int, wg *sync.WaitGroup) {
	for i := 0; i < n; i++ {
		fmt.Println(i)
	}
	wg.Done()
}

func Goroutines() {
	fmt.Println("Goroutines are lightweight threads managed by the Go runtime")
	fmt.Println("You can create a goroutine by using the 'go' keyword before a function call")
	fmt.Println("Goroutines run concurrently with other goroutines")

	var wg sync.WaitGroup
	wg.Add(1)
	go num(5, &wg)
	wg.Wait()
}