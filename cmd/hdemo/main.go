package main

import (
	"container/heap"
	"fmt"
	"example.com/heappush/internal/pq"
)

func main() {
	q := pq.New()
	heap.Push(q, &pq.Item{Value: "x", Priority: 1})
	fmt.Println(heap.Pop(q).(*pq.Item).Value)
}
