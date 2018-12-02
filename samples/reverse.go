package main

import (
	"fmt"
	"github.com/wesovilabs/koazee"
)

var stream = koazee.StreamOf([]int{1, 2, 3, 4, 5})

func main() {
	out := stream.Reverse().Do()
	fmt.Println(out.Out().Val().([]int))
}
