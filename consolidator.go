package main

import (
	"fmt"
)

/*
*
* The consolidator takes (partial) results from the results-queue,
* 	and accumulates the partial counts of primes found by the workers.
* When the consolidator finds out that all workers terminated,
* then it makes the final total count of the prime numbers in the datafile available to the main()
* 	and terminates.
 */

func getResults(resultQueue <-chan Result, finalResult chan<- uint64) {
	var total uint64
	var jobCount int

	for result := range resultQueue {
		total += result.PrimeCount
		jobCount++
	}

	fmt.Printf("Job Completed: %d\n", jobCount)

	finalResult <- total
	close(finalResult)
}
