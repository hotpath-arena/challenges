package main

import (
	"bufio"
	"container/heap"
	"errors"
	"fmt"
	"io"
	"os"
)

type order struct {
	id, qty uint64
	price   int
	time    int
	side    int
}

type priority []*order

func (p priority) Len() int { return len(p) }
func (p priority) Less(i, j int) bool {
	if p[i].price == p[j].price {
		return p[i].time < p[j].time
	}
	if p[i].side == 0 {
		return p[i].price > p[j].price
	}
	return p[i].price < p[j].price
}
func (p priority) Swap(i, j int) { p[i], p[j] = p[j], p[i] }
func (p *priority) Push(x any)   { *p = append(*p, x.(*order)) }
func (p *priority) Pop() any {
	last := len(*p) - 1
	x := (*p)[last]
	(*p)[last] = nil
	*p = (*p)[:last]
	return x
}

type fill struct{ id, qty uint64 }

var invalid = errors.New("invalid order book input")

func sideIndex(side string) int {
	switch side {
	case "B":
		return 0
	case "S":
		return 1
	default:
		return -1
	}
}

func run(input io.Reader, output io.Writer) error {
	in := bufio.NewReaderSize(input, 64<<10)
	out := bufio.NewWriterSize(output, 64<<10)
	var count int
	if _, err := fmt.Fscan(in, &count); err != nil || count < 0 || count > 1_000_000 {
		return invalid
	}
	orders := make(map[uint64]*order)
	var queues [2]priority
	var totals [2]uint64
	var fills []fill
	for time := range count {
		var event string
		if _, err := fmt.Fscan(in, &event); err != nil {
			return invalid
		}
		switch event {
		case "ADD":
			var id, qty uint64
			var side string
			var price int
			if _, err := fmt.Fscan(in, &id, &side, &price, &qty); err != nil {
				return invalid
			}
			index := sideIndex(side)
			if id == 0 || orders[id] != nil || index < 0 || price < 1 || price > 1e9 || qty < 1 || qty > 1e9 {
				return invalid
			}
			o := &order{id, qty, price, time, index}
			orders[id] = o
			heap.Push(&queues[index], o)
			totals[index] += qty
		case "CANCEL":
			var id, qty uint64
			if _, err := fmt.Fscan(in, &id, &qty); err != nil {
				return invalid
			}
			o := orders[id]
			if o == nil || qty < 1 || qty > o.qty || qty > 1e9 {
				return invalid
			}
			o.qty -= qty
			totals[o.side] -= qty
		case "EXEC":
			var side string
			var qty uint64
			if _, err := fmt.Fscan(in, &side, &qty); err != nil {
				return invalid
			}
			index := sideIndex(side)
			if index < 0 || qty < 1 || qty > 1e9 || qty > totals[index] {
				return invalid
			}
			totals[index] -= qty
			fills = fills[:0]
			queue := &queues[index]
			for qty > 0 {
				o := (*queue)[0]
				if o.qty == 0 {
					heap.Pop(queue)
					continue
				}
				take := min(qty, o.qty)
				qty -= take
				o.qty -= take
				fills = append(fills, fill{o.id, take})
			}
			fmt.Fprint(out, len(fills))
			for _, f := range fills {
				fmt.Fprint(out, " ", f.id, " ", f.qty)
			}
			fmt.Fprintln(out)
		default:
			return invalid
		}
	}
	var extra string
	if _, err := fmt.Fscan(in, &extra); err != io.EOF {
		return invalid
	}
	return out.Flush()
}

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		panic(err)
	}
}
