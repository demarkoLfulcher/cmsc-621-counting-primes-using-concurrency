# cmsc-621-counting-primes-using-concurrency
A Go program that counts how many 64-bit unsigned integers in a binary file are prime, using a concurrent pipeline of goroutines and channels. It processes a 1 GB file in about 44 seconds and supports up to 100 million concurrent workers.
