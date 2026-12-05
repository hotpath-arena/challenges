package main

import (
	"io"
	"os"
	"strconv"
)

type node struct {
	key   uint32
	child [2]uint32
}

// Inputs supplied by the judge are valid decimal records.
type input struct {
	data []byte
	pos  int
}

func (in *input) next() uint32 {
	for in.pos < len(in.data) && in.data[in.pos] <= ' ' {
		in.pos++
	}
	var value uint32
	for in.pos < len(in.data) && in.data[in.pos] >= '0' && in.data[in.pos] <= '9' {
		value = value*10 + uint32(in.data[in.pos]-'0')
		in.pos++
	}
	return value
}

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}
	in := input{data: data}
	n, q := in.next(), in.next()
	tree := make([]node, n+1)
	for id := uint32(1); id <= n; id++ {
		tree[id] = node{key: in.next(), child: [2]uint32{in.next(), in.next()}}
	}
	output := make([]byte, 0, 8*int(q))
	for range q {
		state := in.next()
		id := uint32(1)
		for tree[id].child[0] != 0 {
			current := tree[id]
			mixed := state*33 + current.key
			state = mixed ^ (mixed >> 16)
			id = current.child[state&1]
		}
		output = strconv.AppendUint(output, uint64(id), 10)
		output = append(output, '\n')
	}
	if _, err := os.Stdout.Write(output); err != nil {
		panic(err)
	}
}
