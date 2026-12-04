package main

import (
	"fmt"
	"io"
	"os"
)

type pair struct {
	index int32
	value int32
}

// The judge supplies valid input. Read directly from the byte slice to keep
// parsing overhead small on large Test cases.
func nextInt(input []byte, pos *int) int32 {
	i := *pos
	for input[i] <= ' ' {
		i++
	}
	sign := int32(1)
	if input[i] == '-' || input[i] == '+' {
		if input[i] == '-' {
			sign = -1
		}
		i++
	}
	var value int32
	for i < len(input) && input[i] >= '0' && input[i] <= '9' {
		value = 10*value + int32(input[i]-'0')
		i++
	}
	*pos = i
	return sign * value
}

func readVector(input []byte, pos *int, count int32) []pair {
	vector := make([]pair, count)
	for i := range vector {
		vector[i] = pair{nextInt(input, pos), nextInt(input, pos)}
	}
	return vector
}

func dot(a, b []pair) int64 {
	var sum int64
	for i, j := 0, 0; i < len(a) && j < len(b); {
		// If one index is smaller, every remaining index in the other
		// vector is larger. The smaller index cannot match.
		switch {
		case a[i].index < b[j].index:
			i++
		case a[i].index > b[j].index:
			j++
		default:
			sum += int64(a[i].value) * int64(b[j].value)
			i++
			j++
		}
	}
	return sum
}

func main() {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	pos := 0
	n, m := nextInt(input, &pos), nextInt(input, &pos)
	a, b := readVector(input, &pos, n), readVector(input, &pos, m)
	fmt.Println(dot(a, b))
}
