package main

import (
	"bufio"
	"encoding/binary"
	"errors"
	"io"
	"os"
)

var invalid = errors.New("invalid LZ4 input")

func extendedLength(input []byte, at *int, length int) (int, error) {
	if length != 15 {
		return length, nil
	}
	for *at < len(input) {
		b := int(input[*at])
		*at += 1
		length += b
		if b != 255 {
			return length, nil
		}
	}
	return 0, invalid
}

func decode(input []byte, size int) ([]byte, error) {
	if size == 0 && (len(input) != 1 || input[0] != 0) {
		return nil, invalid
	}
	output := make([]byte, 0, size)
	lastMatch := -1
	for at := 0; at < len(input); {
		token := input[at]
		at++
		literals, err := extendedLength(input, &at, int(token>>4))
		if err != nil || literals > len(input)-at || literals > size-len(output) {
			return nil, invalid
		}
		output = append(output, input[at:at+literals]...)
		at += literals
		if at == len(input) {
			if len(output) != size || (lastMatch >= 0 && (literals < 5 || size-lastMatch < 12)) {
				return nil, invalid
			}
			return output, nil
		}
		if len(input)-at < 2 {
			return nil, invalid
		}
		offset := int(binary.LittleEndian.Uint16(input[at:]))
		at += 2
		match, err := extendedLength(input, &at, int(token&15))
		match += 4
		if err != nil || offset == 0 || offset > len(output) || match > size-len(output) {
			return nil, invalid
		}
		lastMatch = len(output)
		for range match {
			output = append(output, output[len(output)-offset])
		}
	}
	return nil, invalid
}

func run(input []byte, out io.Writer) error {
	if len(input) < 4 || len(input) > 64<<20 {
		return invalid
	}
	blocks := binary.LittleEndian.Uint32(input)
	if blocks > 65536 {
		return invalid
	}
	input = input[4:]
	total := 0
	for range blocks {
		if len(input) < 8 {
			return invalid
		}
		compressed := int(binary.LittleEndian.Uint32(input))
		size := int(binary.LittleEndian.Uint32(input[4:]))
		input = input[8:]
		total += size
		if compressed > len(input) || size > 1<<20 || total > 32<<20 {
			return invalid
		}
		decoded, err := decode(input[:compressed], size)
		if err != nil {
			return err
		}
		if _, err := out.Write(decoded); err != nil {
			return err
		}
		input = input[compressed:]
	}
	if len(input) != 0 {
		return invalid
	}
	return nil
}

func main() {
	input, err := io.ReadAll(io.LimitReader(os.Stdin, (64<<20)+1))
	if err != nil {
		panic(err)
	}
	out := bufio.NewWriterSize(os.Stdout, 64<<10)
	if err := run(input, out); err != nil {
		panic(err)
	}
	if err := out.Flush(); err != nil {
		panic(err)
	}
}
