package main

type Job struct {
	Path   string
	Offset int64
	Length int64
}

type Result struct {
	Job        Job
	PrimeCount uint64
}

/*
* The dispatcher creates jobs and places them in the queue of jobs.
* Jobs correspond to the elements in the partition of the input file into segments of N bytes each (except for the last segment which may have less than N bytes).
* The descriptor for a job consists of the pathname to the datafile together with the start and length of its segment.
 */

func createJobs(pathName string, fileSize int, N int, jobQueue chan<- Job) {
	for offset := 0; offset < fileSize; offset += N {
		length := N
		if offset+length > fileSize {
			length = fileSize - offset
		}

		jobQueue <- Job{
			Path:   pathName,
			Offset: int64(offset),
			Length: int64(length),
		}

	}
	close(jobQueue)
}
