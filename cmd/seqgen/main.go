package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/Bz-Lxt/seqgen"
)

func main() {
	n := 3
	if len(os.Args) > 1 {
		v, err := strconv.Atoi(os.Args[1])
		if err != nil || v < 0 {
			fmt.Fprintln(os.Stderr, "usage: seqgen [count]")
			os.Exit(1)
		}
		n = v
	}
	g := seqgen.New(1)
	for i := 0; i < n; i++ {
		fmt.Println(g.Next())
	}
}
