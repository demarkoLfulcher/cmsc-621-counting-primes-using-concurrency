package main

import (
	"log/slog"
	//"math/rand"
	"sync"
	//"time"
)

/*
*
*Upon starting, a worker sleeps for some random number of milliseconds (chosen uniformly in the range 400-600 msecs) before attempting to fetch its first job from the jobqueue.
Then, the worker repeats the following steps: take a job from the jobqueue (blocking until one becomes available), read the job's segment from the datafile in chucks of C bytes (or less) at a time,
find the number of 64-bit unsigned integers in the segment that are prime numbers, and place a descriptor of its finding/result to the results-queue.
The descriptor of a result consists of the job descriptor together with the number of primes found.
A worker terminates when it finds out that there will be no more jobs in the jobqueue.
*
*/

func createWorker(id int, C int, jobQueue <-chan Job, resultQueue chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()

	// time.Sleep(time.Duration(400+rand.Intn(201)) * time.Millisecond)

	// file, err := os.Open(fileName)
	// checkErr(err)
	// defer file.Close()

	for job := range jobQueue {
		// time.Sleep(time.Duration(400+rand.Intn(201)) * time.Millisecond)
		count := processJob(job, C)

		slog.Info("Job Finished",
			"Worker", id,
			"Offset", job.Offset,
			"Length", job.Length,
			"Primes", count,
		)

		resultQueue <- Result{
			Job:        job,
			PrimeCount: count,
		}
	}
}
