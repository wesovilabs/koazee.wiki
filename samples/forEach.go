package main

import (
	"fmt"
	"github.com/wesovilabs/koazee"
)

var stream = koazee.StreamOf([]int{1, 2, 3, 4, 5})

func main() {
	stream.ForEach(func(val int) {fmt.Printf("Double of %d is %d\n",val,2*val) }).Do()

}
