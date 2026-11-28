Project One: Counting Primes using Concurrency

unzip proj1.zip 

//Either using go run . or go build

go run . 

Usage:
		program filename (uses defaults M=1,N=64KB,C=1KB)
		program filename M N C

./proj1

Usage:
		program filename (uses defaults M=1,N=64KB,C=1KB)
		program filename M N C

//Either using the provided .dat file or making your own

openssl rand -out random.dat 8000

go run. random.dat
2026/03/10 23:17:24 INFO Job Finished Worker=0 Offset=0 Length=8000 Primes=27
Job Completed: 1
Number of prime numbers: 27 
Elapsed Time: 570 ms


./proj1 random.dat
2026/03/10 23:17:24 INFO Job Finished Worker=0 Offset=0 Length=8000 Primes=27
Job Completed: 1
Number of prime numbers: 27 
Elapsed Time: 570 ms

//Using the same file, we can modify the parameters from the defaults

go run . random.dat 4 1024 64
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


./proj1 random.dat 4 1024 64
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
