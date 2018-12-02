package main

import (
	"fmt"
	"github.com/wesovilabs/koazee"
)

var stream = koazee.StreamOf([]string{"hello","bye bye","see you later"})

func main() {
	out:=stream.At(1)
	fmt.Println(out.String())
}