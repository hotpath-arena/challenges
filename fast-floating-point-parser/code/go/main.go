package main

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"math"
	"os"
	"strconv"
)

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}
	out := bufio.NewWriterSize(os.Stdout, 64<<10)
	tokens := bytes.FieldsSeq(data)
	first := true
	const hex = "0123456789abcdef"
	var line [9]byte
	line[8] = '\n'
	for token := range tokens {
		if first {
			first = false
			continue
		}
		value, err := strconv.ParseFloat(string(token), 32)
		if err != nil && !errors.Is(err, strconv.ErrRange) {
			panic(err)
		}
		bits := math.Float32bits(float32(value))
		for digit := 7; digit >= 0; digit-- {
			line[digit] = hex[bits&15]
			bits >>= 4
		}
		if _, err := out.Write(line[:]); err != nil {
			panic(err)
		}
	}
	if err := out.Flush(); err != nil {
		panic(err)
	}
}
