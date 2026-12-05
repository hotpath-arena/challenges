package main

import (
	"fmt"
	"io"
	"os"
)

func countUTF8(data []byte) int {
	count := 0
	for i := 0; i < len(data); count++ {
		lead := data[i]
		var width int
		low, high := byte(0x80), byte(0xbf)
		switch {
		case lead < 0x80:
			i++
			continue
		case lead >= 0xc2 && lead <= 0xdf:
			width = 2
		case lead >= 0xe0 && lead <= 0xef:
			width = 3
			if lead == 0xe0 {
				low = 0xa0
			}
			if lead == 0xed {
				high = 0x9f
			}
		case lead >= 0xf0 && lead <= 0xf4:
			width = 4
			if lead == 0xf0 {
				low = 0x90
			}
			if lead == 0xf4 {
				high = 0x8f
			}
		default:
			return -1
		}
		if len(data)-i < width || data[i+1] < low || data[i+1] > high {
			return -1
		}
		for _, b := range data[i+2 : i+width] {
			if b < 0x80 || b > 0xbf {
				return -1
			}
		}
		i += width
	}
	return count
}

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}
	count := countUTF8(data)
	if count < 0 {
		fmt.Println("INVALID")
		return
	}
	fmt.Println(count)
}
