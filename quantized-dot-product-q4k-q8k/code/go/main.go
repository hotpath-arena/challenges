package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os"
)

const q4Size = 144
const q8Size = 292

func half(data []byte) float64 {
	bits := binary.LittleEndian.Uint16(data)
	exponent := int(bits>>10) & 31
	fraction := int(bits & 1023)
	var value float64
	switch exponent {
	case 0:
		value = math.Ldexp(float64(fraction), -24)
	case 31:
		if fraction == 0 {
			value = math.Inf(1)
		} else {
			value = math.NaN()
		}
	default:
		value = math.Ldexp(float64(1024+fraction), exponent-25)
	}
	if bits>>15 != 0 {
		return -value
	}
	return value
}

func scaleMinimum(scales []byte, group int) (byte, byte) {
	if group < 4 {
		return scales[group] & 63, scales[group+4] & 63
	}
	scale := (scales[group+4] & 15) | (scales[group-4]>>6)<<4
	minimum := (scales[group+4] >> 4) | (scales[group]>>6)<<4
	return scale, minimum
}

func dot(q4, q8 []byte) float64 {
	d, dmin := half(q4), half(q4[2:])
	a := float64(math.Float32frombits(binary.LittleEndian.Uint32(q8)))
	var sum float64
	for group := range 8 {
		scale, minimum := scaleMinimum(q4[4:16], group)
		for i := range 32 {
			packed := q4[16+group/2*32+i]
			quant := (packed >> (4 * (group % 2))) & 15
			weight := d*float64(scale)*float64(quant) - dmin*float64(minimum)
			activation := a * float64(int8(q8[4+group*32+i]))
			sum += weight * activation
		}
	}
	return sum
}

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}
	rows := int(binary.LittleEndian.Uint32(data))
	blocks := int(binary.LittleEndian.Uint32(data[4:]))
	q8 := data[8 : 8+blocks*q8Size]
	q4 := data[8+blocks*q8Size:]
	out := bufio.NewWriter(os.Stdout)
	for row := range rows {
		var sum float64
		for block := range blocks {
			q := q4[(row*blocks+block)*q4Size:]
			a := q8[block*q8Size:]
			sum += dot(q, a)
		}
		fmt.Fprintf(out, "%.9f\n", sum)
	}
	if err := out.Flush(); err != nil {
		panic(err)
	}
}
