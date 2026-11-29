## Overview

This project contains the source code for a generic queue implementation in Go. The queue is designed to be type-safe and can hold elements of any type that support comparison operations (e.g., primitive types, structs with comparable fields).

Built mainly for personal use. Feel free to use it if it works for you.

## Usage

You can use this library in your Go applications by importing it. Below is an example of how to use the Queue:

```go
package main

import (
	"fmt"
	"github.com/Clovicorn/queue"
)

func main() {
	q := queue.New[int]()

	q = q.Push(1)
	q = q.Push(2)
	q = q.Push(3)

	fmt.Println("Front of queue:", q.Peek())

	element := q.Pull()
	fmt.Println("Pulled:", element)

	fmt.Println("Is queue empty?", q.IsEmpty())
}
```

## License

See [LICSENSE.md](LICSENSE.md)

## Etc

I wrote the code. AI wrote the docs and README.md