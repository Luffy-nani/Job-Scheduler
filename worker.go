package main

import (
	"fmt"
	"sync"
	"time"
)

func worker(id int, jobs <-chan Job, wg *sync.WaitGroup) {
	defer wg.Done()

	for job := range jobs {
		fmt.Printf("Worker %d starting job %d: %s\n", id, job.ID, job.Name)
		time.Sleep(job.Duration)
		fmt.Printf("Worker %d finished job %d: %s\n", id, job.ID, job.Name)
	}
}

func StartWorkerPool(numWorkers int, jobs <-chan Job, wg *sync.WaitGroup) {
	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go worker(i, jobs, wg)
	}
}
