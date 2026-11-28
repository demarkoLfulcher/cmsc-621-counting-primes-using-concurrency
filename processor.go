package main

import (
	"io"
	"os"
)

func processJob(job Job, chunkSize int) uint64 {
	file, err := os.Open(job.Path)
	checkErr(err)
	defer file.Close()

	_, err = file.Seek(job.Offset, io.SeekStart)
	checkErr(err)

	var total uint64
	remaining := job.Length

	buffer := make([]byte, chunkSize)

	for remaining > 0 {

		readSize := int64(chunkSize)
		if remaining < readSize {
			readSize = remaining
		}

		n, err := io.ReadFull(file, buffer[:readSize])
		checkErr(err)

		total += CountPrimes(buffer[:n])

		remaining -= int64(n)
	}

	return total
}
