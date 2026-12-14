//implement a worker pool using go routines and channels

package main

import (
	"fmt"
	"sync"
	"time"
)

type Result struct {
	WorkerId int
	JobId    int
	Output   int
}

func main() {
	numJobs := 10
	workers := 3
	jobs := make(chan int, numJobs)
	result := make(chan Result, numJobs)

	var wg sync.WaitGroup

	for i := 1; i <= workers; i++ {
		wg.Add(1)
		go worker(i, jobs, result, &wg)
	}

	for i := 1; i <= numJobs; i++ {
		jobs <- i
	}

	close(jobs)

	go func() {
		wg.Wait()
		close(result)
	}()

	for x := range result {
		fmt.Printf("Job processed %d by worker %d : Result is %d\n", x.JobId, x.WorkerId, x.Output)
	}

}

func worker(id int, jobs <-chan int, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()

	for job := range jobs {
		fmt.Println("Worker %d started %d job\n", id, job)
		time.Sleep(time.Second)
		fmt.Printf("Worker %d finished %d job\n", id, job)
		results <- Result{
			WorkerId: id,
			JobId:    job,
			Output:   job * 2,
		}

	}

}
