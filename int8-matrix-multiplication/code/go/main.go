package main

import (
	"bufio"
	"encoding/binary"
	"io"
	"os"
	"strconv"
)

func main() {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}
	m := int(binary.LittleEndian.Uint32(input[0:4]))
	n := int(binary.LittleEndian.Uint32(input[4:8]))
	k := int(binary.LittleEndian.Uint32(input[8:12]))
	a := input[12 : 12+m*k]
	b := input[12+m*k:]
	out := bufio.NewWriterSize(os.Stdout, 64<<10)
	row := make([]byte, 0, 10*n)
	for i := range m {
		row = row[:0]
		for j := range n {
			var sum int32
			for p := range k {
				sum += int32(int8(a[i*k+p])) * int32(int8(b[p*n+j]))
			}
			if j > 0 {
				row = append(row, ' ')
			}
			row = strconv.AppendInt(row, int64(sum), 10)
		}
		row = append(row, '\n')
		if _, err := out.Write(row); err != nil {
			panic(err)
		}
	}
	if err := out.Flush(); err != nil {
		panic(err)
	}
}
