package main

import (
	"bufio"
	"io"
	"os"
	"strconv"
)

func scan(data []byte, report func(int)) {
	inString, escaped := false, false
	for offset, b := range data {
		if inString {
			switch {
			case escaped:
				escaped = false
			case b == '\\':
				escaped = true
			case b == '"':
				inString = false
			}
			continue
		}
		switch b {
		case '"':
			inString = true
		case '{', '}', '[', ']', ':', ',':
			report(offset)
		}
	}
}

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}
	out := bufio.NewWriterSize(os.Stdout, 64*1024)
	first := true
	var digits [32]byte
	scan(data, func(offset int) {
		if !first {
			out.WriteByte(' ')
		}
		first = false
		out.Write(strconv.AppendInt(digits[:0], int64(offset), 10))
	})
	out.WriteByte('\n')
	if err := out.Flush(); err != nil {
		panic(err)
	}
}
