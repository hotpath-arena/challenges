package main

import (
	"bufio"
	"encoding/binary"
	"io"
	"math"
	"os"
	"strconv"
)

func main() {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}
	rows := int(binary.LittleEndian.Uint32(input))
	width := int(binary.LittleEndian.Uint32(input[4:]))
	values := make([]float64, (rows+1)*width)
	for i := range values {
		values[i] = float64(math.Float32frombits(binary.LittleEndian.Uint32(input[8+4*i:])))
	}
	weights := values[:width]
	out := bufio.NewWriterSize(os.Stdout, 64<<10)
	line := make([]byte, 0, 15*width)
	for i := range rows {
		row := values[(i+1)*width : (i+2)*width]
		var sum float64
		for _, x := range row {
			sum += x * x
		}
		denominator := math.Sqrt(sum/float64(width) + 1e-5)
		line = line[:0]
		for j, x := range row {
			if j != 0 {
				line = append(line, ' ')
			}
			line = strconv.AppendFloat(line, x*weights[j]/denominator, 'f', 9, 64)
		}
		line = append(line, '\n')
		if _, err := out.Write(line); err != nil {
			panic(err)
		}
	}
	if err := out.Flush(); err != nil {
		panic(err)
	}
}
