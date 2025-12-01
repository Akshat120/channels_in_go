package main

import (
	"fmt"
	"time"
)

func doSomething(ch chan any) {
	// started doSomething
	fmt.Println("Start doSomething")
	time.Sleep(1 * time.Second)
	fmt.Println("End doSomething")

	// pushing data to channel
	ch <- []int{1, 3}
}

func doAnything(ch chan any) {
	time.Sleep(1 * time.Second)
	fmt.Println("Pushing 1 to buffered channel")
	ch <- 1
	time.Sleep(1 * time.Second)
	fmt.Println("Pushing 2 to buffered channel")
	ch <- 2
	time.Sleep(1 * time.Second)
	fmt.Println("Pushing 3 to buffered channel")
	ch <- 3
}

func main() {
	// This is the start of main goroutine
	fmt.Println("Start main()")
	// creating unbuffered channel
	ch := make(chan any)
	// creating buffered channel of size 3
	bufCh := make(chan any, 3)

	// start of doSomething goroutines
	go doSomething(ch)
	go doAnything(bufCh)

	// waiting on ch to get/receive some data
	ran1 := 0
	ran2 := 0
	for {
		select {
		case unbufChResponse := <-ch:
			ran1++
			fmt.Println("got unbuffered channel response: ", unbufChResponse)
		case bufChResponse := <-bufCh:
			ran2++
			fmt.Println("got buffered channel response: ", bufChResponse)
		}

		if ran1 == 1 && ran2 == 3 {
			break
		}
	}

	fmt.Println("End main()")
}
