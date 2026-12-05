package main

import (
	"bufio"
	"io"
	"os"
	"strconv"
)

func decode(in io.Reader, report func(uint64)) error {
	var value, total uint64
	var shift uint
	var buffer [64 * 1024]byte
	for {
		n, err := in.Read(buffer[:])
		for _, b := range buffer[:n] {
			value |= uint64(b&0x7f) << shift
			if b&0x80 != 0 {
				shift += 7
				continue
			}
			total += value
			report(total)
			value, shift = 0, 0
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

func main() {
	out := bufio.NewWriterSize(os.Stdout, 64*1024)
	var digits [21]byte
	if err := decode(os.Stdin, func(value uint64) {
		line := strconv.AppendUint(digits[:0], value, 10)
		out.Write(append(line, '\n'))
	}); err != nil {
		panic(err)
	}
	if err := out.Flush(); err != nil {
		panic(err)
	}
}
