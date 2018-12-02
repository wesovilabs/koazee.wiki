## stream.At

> It returns the element in the stream in the given position.

### Signature

```go
func At(index int) (out *Output)
```
**Arguments**

| Name  | Type  | Description  |
|:------|:------|:-------------|
| index | int | Index in the stream, from 0-len(stream)-1 |

**Output**

| Name  | Type  | Description  |
|:------|:------|:-------------|
| out | *stream.Output | It contains both value and error |

```golang
type Output struct {
  value reflect.Value
  error *errors.Error
}
```

### Errors

| Type  | Description  |
|:------|:-------------|
| err.invalid-index | The provided index is not valid, it must be between 0 and len(stream)-1 |

### Example

```golang
package main

import (
  "fmt"
  "github.com/wesovilabs/koazee"
)

var numbers = []int{1, 3, 5, 7, 9}

func main() {
  out := koazee.Stream().
    With(numbers).
    At(2)
  fmt.Printf("%d\n", out.Val())
}
```

### Benchmark

Adding a new element in a stream of strings

| Test Identifier  | Stream Len |  ns/op  |
|:----|:----|:--------|
|BenchmarkAtString10-4 |10|160|
|BenchmarkAtString100-4|100|229|
|BenchmarkAtString1000-4|1000|211|
|BenchmarkAtString5000-4|5000|156|