package main

import (
	"fmt"
	"github.com/wesovilabs/koazee"
)

var stream = koazee.StreamOf([]string{"Dog","Cat","Monkey"})

func main() {
	out:=stream.First()
	fmt.Println(out.String())
}