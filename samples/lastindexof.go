package main

import (
	"fmt"
	"github.com/wesovilabs/koazee"
)

var stream = koazee.StreamOf([]string{"Dog","Cat","Monkey","Rabbit","Turtle","Monkey"})

func main() {
	index,_:=stream.LastIndexOf("Monkey")
	fmt.Println(index)
}