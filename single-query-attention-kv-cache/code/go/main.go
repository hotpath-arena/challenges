package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os"
)

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}
	g := int(binary.LittleEndian.Uint32(data))
	t := int(binary.LittleEndian.Uint32(data[4:]))
	d := int(binary.LittleEndian.Uint32(data[8:]))
	values := make([]float64, 4*g*d+2*g*t*d)
	for i := range values {
		values[i] = float64(math.Float32frombits(binary.LittleEndian.Uint32(data[12+4*i:])))
	}
	q := values[:4*g*d]
	k := values[4*g*d : 4*g*d+g*t*d]
	v := values[4*g*d+g*t*d:]
	out := bufio.NewWriter(os.Stdout)
	scores := make([]float64, t)
	row := make([]float64, d)
	scale := 1 / math.Sqrt(float64(d))
	for h := range 4 * g {
		start := h / 4 * t * d
		query := q[h*d : (h+1)*d]
		maximum := math.Inf(-1)
		for position := range t {
			key := k[start+position*d : start+(position+1)*d]
			var score float64
			for i, value := range query {
				score += value * key[i]
			}
			scores[position] = score * scale
			maximum = max(maximum, scores[position])
		}
		clear(row)
		var total float64
		for position, score := range scores {
			weight := math.Exp(score - maximum)
			total += weight
			for i := range row {
				row[i] += weight * v[start+position*d+i]
			}
		}
		for i, value := range row {
			if i != 0 {
				fmt.Fprint(out, " ")
			}
			fmt.Fprintf(out, "%.9f", value/total)
		}
		fmt.Fprintln(out)
	}
	if err := out.Flush(); err != nil {
		panic(err)
	}
}
