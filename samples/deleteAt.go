package main

import (
	"fmt"
	"github.com/wesovilabs/koazee"
)

var stream = koazee.StreamOf([]string{"Dog","Cat","Monkey","Rabbit","Turtle"})

func main() {
	out:=stream.DeleteAt(1).Do()
	fmt.Println(out.Out().Val().([]string))
}