package pq

import "container/heap"

type Item struct {
	Value    string
	Priority int
	Index    int
}

type Queue []*Item

func (q Queue) Len() int           { return len(q) }
func (q Queue) Less(i, j int) bool { return q[i].Priority < q[j].Priority }
func (q Queue) Swap(i, j int) {
	q[i], q[j] = q[j], q[i]
	q[i].Index = i
	q[j].Index = j
}

func (q *Queue) Push(x any) {
	item := x.(*Item)
	*q = append(*q, item)
	// heap.Push appends then sifts up via Swap. When the new item is already
	// ordered relative to its parent, up() never calls Swap, so the item's
	// Index would otherwise be left unset. Seed it here; later Swaps (up/down)
	// keep it correct via Swap's index bookkeeping.
	item.Index = len(*q) - 1
}

func (q *Queue) Pop() any {
	old := *q
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.Index = -1
	*q = old[:n-1]
	return item
}

// New returns an initialized priority queue.
func New(items ...*Item) *Queue {
	q := Queue(items)
	heap.Init(&q)
	return &q
}

// RemoveAt removes the item at heap index i.
func RemoveAt(q *Queue, i int) *Item {
	return heap.Remove(q, i).(*Item)
}
