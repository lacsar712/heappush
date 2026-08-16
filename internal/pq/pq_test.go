package pq_test

import (
	"container/heap"
	"testing"

	"example.com/heappush/internal/pq"
)

func TestRemoveAfterPush(t *testing.T) {
	q := pq.New()
	b := &pq.Item{Value: "b", Priority: 1}
	c := &pq.Item{Value: "c", Priority: 2}
	a := &pq.Item{Value: "a", Priority: 3}
	// Push already-ordered so the last item may never Swap; Push must set Index.
	heap.Push(q, b)
	heap.Push(q, c)
	heap.Push(q, a)
	got := pq.RemoveAt(q, a.Index)
	if got.Value != "a" {
		t.Fatalf("removed %q", got.Value)
	}
	if q.Len() != 2 {
		t.Fatalf("len=%d", q.Len())
	}
	x := heap.Pop(q).(*pq.Item)
	if x.Value != "b" {
		t.Fatalf("pop=%q", x.Value)
	}
}
