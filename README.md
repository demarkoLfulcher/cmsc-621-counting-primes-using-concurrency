# Counting Primes using Concurrency

A Go program that counts how many 64-bit unsigned integers in a binary file are prime, using a concurrent pipeline of goroutines and channels. It processes a 1 GB file in about 44 seconds and supports up to 100 million concurrent workers.

Built for CMSC 621 (Advanced Operating Systems) at the University of Maryland, Baltimore County (UMBC), supervised by Prof. Konstantinos Kalpakis.

## Overview

The program treats a binary file as a sequence of 8-byte little-endian unsigned integers and counts how many of them are prime. To spread the work across threads, it uses a **dispatcher → workers → consolidator** pipeline:

```
               ┌──────────┐
               │ Worker 0 │
┌────────────┐ ├──────────┤ ┌──────────────┐
│ Dispatcher │→│ Worker 1 │→│ Consolidator │→ main() prints total
└────────────┘ ├──────────┤ └──────────────┘
   job queue   │   ...    │  result queue
               │ Worker M │
               └──────────┘
```

- **Dispatcher** splits the file into segments of `N` bytes (the last segment may be shorter) and places a job for each segment on the job queue.
- **Workers** take jobs from the queue, read their segment in chunks of `C` bytes, count the primes, and send the result to the result queue. A worker exits when the job queue is closed and empty.
- **Consolidator** adds up the partial counts and, once every worker has finished, hands the final total to `main()`.

## Design Choices

- **Independent workers.** Each worker opens the file itself for every job instead of sharing one file handle. This avoids contention over a shared read position and makes the design easier to extend to multiple files or a distributed file system.
- **Channels as queues.** The job and result queues are buffered Go channels. A `sync.WaitGroup` tracks the workers, and the result queue is closed once all of them finish, which tells the consolidator it has every result.
- **Primality testing.** Integers are decoded with `encoding/binary` and tested with `math/big`'s `ProbablyPrime`, which runs Miller–Rabin rounds plus a Baillie–PSW test and is exact for all 64-bit values.
- **Logging.** Each worker logs every finished job with `log/slog`, including its offset, length, and prime count.

## Performance Results

All timings are wall-clock time for the full run, measured on randomly generated data files.

### Largest number of workers

The program ran successfully with up to **100,000,000 workers** on a small test file. At 1,000,000,000 workers it hangs. Results with `N = 1 KB`, `C = 64 B`:

| Workers (M) | Runtime |
| --- | --- |
| 100,000 | 0.8 s |
| 1,000,000 | 2.0 s |
| 10,000,000 | 8.7 s |
| 100,000,000 | 76.6 s |
| 1,000,000,000 | hangs |

Other `N` and `C` settings gave nearly the same results, so the runtime here comes almost entirely from the cost of creating and scheduling goroutines.

### 1 GB file

Over 10 runs with `M = 4096`, `N = 64 KB`, `C = 4 KB`:

| Min | Max | Average | Median |
| --- | --- | --- | --- |
| 43.2 s | 46.5 s | 44.0 s | 43.8 s |

### Largest file within 3 minutes

With the same settings, the largest file processed in under 3 minutes was **4 GB**. Runtime grows linearly with file size, at roughly 44 seconds per GB:

| File size | Runtime |
| --- | --- |
| 1 GB | 44.2 s |
| 2 GB | 88.8 s |
| 3 GB | 136.7 s |
| 4 GB | 174.7 s |

### Scaling with the number of workers

On a 1 GB file with `N = 64 KB` and `C = 4 KB`, M was varied from 1 to 8,192 (powers of 2). Adding workers cut the runtime sharply at first, from about 299 seconds at its slowest to about 49 seconds at its fastest. After that point, extra workers gave diminishing returns, and scheduling and synchronization overhead began to outweigh the extra parallelism.

## Project Structure

```
├── main.go           # Parses arguments, starts all goroutines, prints the result
├── dispatcher.go     # Job and Result types; splits the file into jobs
├── worker.go         # Workers that pull jobs and send back prime counts
├── processor.go      # Reads a job's segment from the file in chunks
├── prime.go          # Counts primes in a byte slice of 64-bit integers
├── consolidator.go   # Adds up partial counts into the final total
└── go.mod
```

## Requirements

- Go 1.25 or later

## Usage

Run directly:

```bash
go run . <filename> [M N C]
```

Or build first:

```bash
go build
./proj1 <filename> [M N C]
```

| Argument | Description | Default |
| --- | --- | --- |
| `filename` | Path to the binary data file | required |
| `M` | Number of worker goroutines | `1` |
| `N` | Partition (job) size in bytes | `65536` (64 KB) |
| `C` | Chunk size in bytes for each read | `1024` (1 KB) |

`N` and `C` must both be multiples of 8, since the file is read as 8-byte integers. Pass either only the filename or all four arguments.

To reproduce the fastest 1 GB result:

```bash
openssl rand -out random1GB.dat 1073741824
go run . random1GB.dat 4096 65536 4096
```

## Example

A small run on an 8,000-byte file:

```
$ openssl rand -out random.dat 8000
$ go run . random.dat 4 1024 64
Number of Workers: 4
Size of Partitions: 1024
Size of Chunks: 64
Name of file: random.dat
2026/03/10 23:13:01 INFO Job Finished Worker=0 Offset=0 Length=1024 Primes=1
2026/03/10 23:13:01 INFO Job Finished Worker=0 Offset=1024 Length=1024 Primes=4
2026/03/10 23:13:01 INFO Job Finished Worker=0 Offset=2048 Length=1024 Primes=6
2026/03/10 23:13:01 INFO Job Finished Worker=0 Offset=3072 Length=1024 Primes=3
2026/03/10 23:13:01 INFO Job Finished Worker=0 Offset=4096 Length=1024 Primes=3
2026/03/10 23:13:01 INFO Job Finished Worker=0 Offset=5120 Length=1024 Primes=2
2026/03/10 23:13:01 INFO Job Finished Worker=0 Offset=6144 Length=1024 Primes=4
2026/03/10 23:13:01 INFO Job Finished Worker=0 Offset=7168 Length=832 Primes=4
Job Completed: 8
Number of prime numbers: 27
Elapsed Time: 584 ms
```

The file splits into seven 1,024-byte jobs and one 832-byte job. The total of 27 primes matches a single-worker run on the same file, which confirms that splitting the work doesn't change the answer.

## Author

DeMarko Fulcher

> This was a course project. If you are currently taking this course, please follow your instructor's academic integrity policy.
