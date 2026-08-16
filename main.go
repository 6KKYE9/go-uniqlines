package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	keepBlank := flag.Bool("keep-blank", false, "保留空行，只对其他行去重")
	count := flag.Bool("count", false, "打印每行出现次数，不去重")
	flag.Parse()

	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	lines := SplitLines(string(data))
	// 末尾可能有个空串（最后一个 \n 切出来的），去掉它，不然尾部多一行。
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}

	switch {
	case *count:
		for k, n := range CountDups(lines) {
			fmt.Printf("%dx\t%s\n", n, k)
		}
	case *keepBlank:
		for _, l := range UniqueKeepEmpty(lines) {
			fmt.Println(l)
		}
	default:
		for _, l := range Unique(lines) {
			fmt.Println(l)
		}
	}
}
