## stream.Add

> It add a new element in the stream (the element will be added in the last position)

### Signature

```go
func (s stream.Stream) Add(element interface{}) (out stream)
```
**Arguments**

| Name  | Type  | Description  |
|:------|:------|:-------------|
| element | interface{} | New value to be added into the stream |

**Output**

| Name  | Type  | Description  |
|:------|:------|:-------------|
| out | stream.Stream | It returns the stream |

```golang
type Output struct {
  value reflect.Value
  error *errors.Error
}
```

### Errors

| Type  | Description  |
|:------|:-------------|
| err.items-nil | The stream is nil|
| err.invalid-argument | A nil value can not be added in a stream of non-pointers values |
| err.invalid-argument | Element provide has different type than the elements in the stream |

### Example

```golang
package main

import (
  "fmt"
  "github.com/wesovilabs/koazee"
)

var stream = koazee.StreamOf([]string{"Dog","Cat","Monkey","Rabbit","Turtle"})

func main() {
  out:=stream.At(1)
  fmt.Println(out.String())
}
```
[Download](samples/last.go)

### Benchmark

> Asking for element in a random position

| Test Identifier  | Stream Len |  Speed  |
|:----|:----|:--------|
|BenchmarkAtString10-4 |10|160 ns/op|
|BenchmarkAtString100-4|100|229 ns/op|
|BenchmarkAtString1000-4|1000|211 ns/op|
|BenchmarkAtString5000-4|5000|156 ns/op|