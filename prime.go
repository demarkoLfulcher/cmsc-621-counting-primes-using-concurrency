package main

import (
	"encoding/binary"
	"math/big"
)

func CountPrimes(data []byte) uint64 {
	var count uint64
	var b big.Int

	for i := 0; i+8 <= len(data); i += 8 {
		val := binary.LittleEndian.Uint64(data[i : i+8])
		b.SetUint64(val)
		if b.ProbablyPrime(10) {
			// println("Count: ", i, "Prime: ", val)
			count++
		}
	}
	return count
}
