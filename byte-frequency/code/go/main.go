package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	var counts [256]uint64
	var buffer [32 * 1024]byte
	for {
		size, err := os.Stdin.Read(buffer[:])
		for _, value := range buffer[:size] {
			counts[value]++
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	for value, count := range counts {
		if value > 0 {
			fmt.Print(" ")
		}
		fmt.Print(count)
	}
	fmt.Println()
}
