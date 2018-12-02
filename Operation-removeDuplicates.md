## stream.RemoveDuplicates

> It removes duplicated elements

### Signature

```go
func (s stream.Stream) RemoveDuplicated() (out *Output)
```
**Arguments**

N/A

**Output**

| Name  | Type  | Description  |
|:------|:------|:-------------|
| out | *stream.Output | It's a pointer to the below structure |

```golang
type Output struct {
  value reflect.Value
  error *errors.Error
}
```

### Errors

| Type  | Description  |
|:------|:-------------|
| err.items-nil | The stream doesn't have elements |

### Example

```golang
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
```
[Download](samples/duplicated.go)

### Benchmark

> Removing duplicated elements in a stream of strings

| Test Identifier  | Stream Len |  Speed  |
|:-----------------|:-----------|--------:|
|BenchmarkDuplicatedString10-4 |10|4695 ns/op|
|BenchmarkDuplicatedString10-4 |100|39628 ns/op|
|BenchmarkDuplicatedString10-4 |1000|413261 ns/op|
|BenchmarkDuplicatedString10-4 |5000|2436386 ns/op|