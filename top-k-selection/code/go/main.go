package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
)

func main() {
	input := bufio.NewScanner(os.Stdin)
	input.Split(bufio.ScanWords)
	size := int(readInteger(input))
	k := int(readInteger(input))
	values := make([]int64, size)
	for index := range values {
		values[index] = readInteger(input)
	}

	slices.Sort(values)
	slices.Reverse(values)

	output := bufio.NewWriter(os.Stdout)
	for index, value := range values[:k] {
		if index > 0 {
			fmt.Fprint(output, " ")
		}
		fmt.Fprint(output, value)
	}
	fmt.Fprintln(output)
	if err := output.Flush(); err != nil {
		os.Exit(1)
	}
}

func readInteger(input *bufio.Scanner) int64 {
	if !input.Scan() {
		os.Exit(1)
	}
	value, err := strconv.ParseInt(input.Text(), 10, 64)
	if err != nil {
		os.Exit(1)
	}
	return value
}
