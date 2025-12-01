package main

import (
	"fmt"
	"math/rand"
	"time"
)

type Producer struct {
	N   int
	ch  chan int
	wch chan int
}

type Consumer struct {
	N   int
	ch  chan int
	wch chan int
}

func (p *Producer) produce() {
	for range p.N {
		time.Sleep(400 * time.Millisecond)
		data := rand.Intn(100)
		fmt.Printf("Produced %v\n", data)
		p.ch <- data
	}

	p.wch <- 1
}

func (c *Consumer) consume(factor int) {
	for range c.N * factor {
		data := <-c.ch

		fmt.Printf("Consumed %v\n", data)
	}

	c.wch <- 1
}

func main() {
	ch := make(chan int)
	waitCh := make(chan int)
	var N int
	fmt.Printf("Enter rotation for each Producer/consumer: ")
	fmt.Scanf("%d", &N)
	var P, C int
	fmt.Printf("Enter No of Producer: ")
	fmt.Scanf("%d", &P)
	fmt.Printf("Enter No of Consumer: ")
	fmt.Scanf("%d", &C)

	if P < C {
		fmt.Println("Not possible config")
	}
	factor := P / C
	p := Producer{N: N, ch: ch, wch: waitCh}
	c := Consumer{N: N, ch: ch, wch: waitCh}

	for range P {
		go p.produce()
	}

	for i := range C {
		if i < P%C {
			go c.consume(factor + 1)
		} else {
			go c.consume(factor)
		}
	}

	count := 0
	for {
		count += <-waitCh
		if count == P+C {
			break
		}
	}

}
