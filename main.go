package main

import (
	"fmt"
	"sync"
)

/*
1. The "Worker Pool" (Concurrency Control)
The Scenario: You have 100 URLs to fetch, but you don't want to spawn 100 goroutines at once because it will crash the server or get you rate-limited. Task: "Implement a worker pool with exactly 3 workers that process a list of 10 integers (jobs). The main function should wait until all jobs are finished."
*/

type Worker struct {
	id   int
	jobs chan int
	wg   *sync.WaitGroup
}

func (w *Worker) Do() {
	for val := range w.jobs {
		fmt.Printf("Worker:%#v, Process: %#v \n", w.id, val)
	}

	w.wg.Done()
}

func GetWorker(id int) *Worker {
	return &Worker{
		id: id,
	}
}

func main() {
	var wg sync.WaitGroup
	jobs := make(chan int, 10)
	N := 3
	workers := []*Worker{}

	for i := range N {
		workers = append(workers, GetWorker(i))
	}

	for _, worker := range workers {
		wg.Add(1)
		worker.wg = &wg
		worker.jobs = jobs
		go worker.Do()
	}

	list := getList(100)

	for i := 0; i < len(list); i++ {
		jobs <- list[i]
	}

	close(jobs)

	wg.Wait()

}

func getList(n int) []int {
	arr := []int{}
	for i := range n {
		arr = append(arr, i+1)
	}

	return arr
}
