package main

import (
	"fmt"
	"github.com/wesovilabs/koazee"
)

func main() {
	out:=koazee.StreamOf([]string{"hello","bye bye","see you later"}).First()
	fmt.Println(out.String())
}
