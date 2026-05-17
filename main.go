package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	jobs := make(chan Job, 10) // buffered channel — holds up to 10 jobs
	var wg sync.WaitGroup

	// Start worker pool — 3 workers
	StartWorkerPool(3, jobs, &wg)

	// Send jobs into channel
	for i := 1; i <= 8; i++ {
		jobs <- Job{
			ID:       i,
			Name:     fmt.Sprintf("Job-%d", i),
			Duration: time.Duration(i) * time.Second,
		}
		fmt.Printf("Dispatched job %d\n", i)
	}

	close(jobs) // no more jobs — workers will stop after finishing current ones
	wg.Wait()   // wait for all workers to finish

	fmt.Println("All jobs done!")
}
