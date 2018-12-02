package main

import (
	"fmt"
	"github.com/wesovilabs/koazee"
)

func main() {
	out:=koazee.StreamOf([]string{"hello","bye bye","see you later"}).At(1)
	fmt.Println(out.String())
}
