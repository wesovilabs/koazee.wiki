package main

import (
	"fmt"
	"github.com/wesovilabs/koazee"
)

var stream = koazee.StreamOf([]string{"Criminal", "Hunter", "BullFighter", "Murderer", "Hunter"})

func main() {
	stream = stream.RemoveDuplicates().Do()
	for _, c := range stream.Out().Val().([]string) {
		fmt.Printf("STOP %s\n", c)
	}
}
