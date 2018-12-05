package main

import (
	"fmt"
	"github.com/wesovilabs/koazee"
)

var stream = koazee.StreamOf([]string{"Dog", "Cat", "Monkey", "Rabbit", "Turtle"})

func main() {
	out, sOut := stream.Pop()
	fmt.Println(out.String())
	fmt.Printf("Len %d\n", len(sOut.Out().Val().([]string)))
}
