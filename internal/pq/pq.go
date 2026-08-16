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
	n := len(*q)
	item := x.(*Item)
	item.Index = n
	*q = append(*q, item)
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
	for i := range q {
		q[i].Index = i
	}
	heap.Init(&q)
	return &q
}

// RemoveAt removes the item at heap index i.
func RemoveAt(q *Queue, i int) *Item {
	return heap.Remove(q, i).(*Item)
}
