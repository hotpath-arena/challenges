package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math/bits"
	"os"
)

type container struct {
	key   uint16
	count int
	data  []byte
}

var invalid = errors.New("invalid Roaring input")

func parse(data []byte) ([]container, error) {
	if len(data) < 8 || binary.LittleEndian.Uint32(data) != 12346 {
		return nil, invalid
	}
	n := int(binary.LittleEndian.Uint32(data[4:]))
	at := 8 + 8*n
	if n > 65536 || at > len(data) {
		return nil, invalid
	}
	containers := make([]container, n)
	for i := range containers {
		key := binary.LittleEndian.Uint16(data[8+4*i:])
		count := int(binary.LittleEndian.Uint16(data[10+4*i:])) + 1
		offset := int(binary.LittleEndian.Uint32(data[8+4*(n+i):]))
		if offset != at || i > 0 && key <= containers[i-1].key {
			return nil, invalid
		}
		length := 2 * count
		if count > 4096 {
			length = 8192
		}
		if length > len(data)-at {
			return nil, invalid
		}
		payload := data[at : at+length]
		if count <= 4096 {
			for j := 1; j < count; j++ {
				if low(payload, j-1) >= low(payload, j) {
					return nil, invalid
				}
			}
		} else {
			cardinality := 0
			for _, b := range payload {
				cardinality += bits.OnesCount8(b)
			}
			if cardinality != count {
				return nil, invalid
			}
		}
		containers[i] = container{key, count, payload}
		at += length
	}
	if at != len(data) {
		return nil, invalid
	}
	return containers, nil
}

func read(data []byte) ([]container, []container, error) {
	if len(data) < 8 || len(data) > 64<<20 {
		return nil, nil, invalid
	}
	a := int(binary.LittleEndian.Uint32(data))
	b := int(binary.LittleEndian.Uint32(data[4:]))
	if a+b != len(data)-8 {
		return nil, nil, invalid
	}
	left, err := parse(data[8 : 8+a])
	if err != nil {
		return nil, nil, err
	}
	right, err := parse(data[8+a:])
	return left, right, err
}

func low(data []byte, i int) uint16 {
	return binary.LittleEndian.Uint16(data[2*i:])
}

func overlap(a, b container) uint64 {
	var count uint64
	if a.count > 4096 && b.count > 4096 {
		for i, value := range a.data {
			count += uint64(bits.OnesCount8(value & b.data[i]))
		}
	} else if a.count <= 4096 && b.count <= 4096 {
		for i, j := 0, 0; i < a.count && j < b.count; {
			x, y := low(a.data, i), low(b.data, j)
			if x == y {
				count++
			}
			if x <= y {
				i++
			}
			if y <= x {
				j++
			}
		}
	} else {
		if a.count > 4096 {
			a, b = b, a
		}
		for i := range a.count {
			x := low(a.data, i)
			if b.data[x/8]&(1<<(x%8)) != 0 {
				count++
			}
		}
	}
	return count
}

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}
	a, b, err := read(data)
	if err != nil {
		panic(err)
	}
	var total uint64
	for i, j := 0, 0; i < len(a) && j < len(b); {
		if a[i].key < b[j].key {
			i++
		} else if a[i].key > b[j].key {
			j++
		} else {
			total += overlap(a[i], b[j])
			i++
			j++
		}
	}
	fmt.Println(total)
}
