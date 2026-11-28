package main

import (
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"
)

/*
*
*The main function of your program should
	(a) spawn one dispatcher thread,
			M workers threads, and
			one consolidator thread, and
	(b) wait until the consolidator finishes, and then
			print the final answer (computed by the consolidator).
There should a queue of jobs for the workers to do, and a
		queue of (partial) results for the consolidator to consolidate.
*/

func checkErr(err error) {
	if err != nil {
		panic(err)
		// os.Exit(1)
	}
}

func checkDivisiblity(N int, C int) {
	if N%8 != 0 || C%8 != 0 {
		panic("N and C must be divisible by 8")
		// os.Exit(1)
	}
}

func getFileSize(file string) int64 {
	info, err := os.Stat(file)
	checkErr(err)
	return info.Size()
}

func main() {
	start := time.Now()

	M := 1
	N := 64 * 1024
	C := 1024
	var fileName string
	var err error

	if len(os.Args) != 2 && len(os.Args) != 5 {
		fmt.Println("Usage:")
		fmt.Println("		program filename (uses defaults M=1,N=64KB,C=1KB)")
		fmt.Println("		program filename M N C")
		os.Exit(1)
	}

	fileName = os.Args[1]

	if len(os.Args) == 5 {
		M, err = strconv.Atoi(os.Args[2])
		checkErr(err)

		N, err = strconv.Atoi(os.Args[3])
		checkErr(err)

		C, err = strconv.Atoi(os.Args[4])
		checkErr(err)

		fmt.Printf("Number of Workers: %d\nSize of Partitions: %d\nSize of Chunks: %d\nName of file: %s\n", M, N, C, fileName)
	}

	checkDivisiblity(N, C)

	fileSize := getFileSize(fileName)

	jobQueue := make(chan Job, M*2)
	resultQueue := make(chan Result, M*2)
	finalResult := make(chan uint64)

	var workerWG sync.WaitGroup

	// One dispatcher thread
	go createJobs(fileName, int(fileSize), N, jobQueue)

	// M Workers
	for i := 0; i < M; i++ {
		workerWG.Add(1)
		go createWorker(i, C, jobQueue, resultQueue, &workerWG)
	}

	go func() {
		workerWG.Wait()
		close(resultQueue)
	}()

	// One consolidator thread
	go getResults(resultQueue, finalResult)

	total := <-finalResult
	fmt.Printf("Number of prime numbers: %d \n", total)
	end := time.Since(start).Milliseconds()
	fmt.Printf("Elapsed Time: %d ms\n", end)
}
