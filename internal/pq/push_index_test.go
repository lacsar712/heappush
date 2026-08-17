package pq_test

import (
	"container/heap"
	"testing"

	"example.com/heappush/internal/pq"
)

// TestPushMaintainsIndexNoSwap covers the bug where heap.Push -> up() performs
// no Swap because items arrive already heap-ordered. In that path the only
// chance to set Item.Index is Push itself.
func TestPushMaintainsIndexNoSwap(t *testing.T) {
	q := pq.New()
	// Ascending priority in a min-heap: each appended item is >= its parent,
	// so up() never calls Swap and Index must be seeded by Push.
	items := []*pq.Item{
		{Value: "b", Priority: 1},
		{Value: "c", Priority: 2},
		{Value: "a", Priority: 3},
		{Value: "d", Priority: 4},
	}
	for _, it := range items {
		heap.Push(q, it)
	}

	// Every Item.Index must match its real position in the backing slice.
	for i, it := range *q {
		if it.Index != i {
			t.Fatalf("index drift: item %q has Index=%d, want %d", it.Value, it.Index, i)
		}
	}

	// Remove the last item by its own Index — this is the case that broke.
	got := pq.RemoveAt(q, items[3].Index)
	if got.Value != "d" {
		t.Fatalf("removed %q, want %q", got.Value, "d")
	}
	if q.Len() != 3 {
		t.Fatalf("len=%d, want 3", q.Len())
	}
}

// TestPushMaintainsIndexWithSwap covers the path where up() *does* Swap.
// Indices must still end up correct after the sift-up.
func TestPushMaintainsIndexWithSwap(t *testing.T) {
	q := pq.New()
	heap.Push(q, &pq.Item{Value: "x", Priority: 5})
	heap.Push(q, &pq.Item{Value: "y", Priority: 6})
	// Lower priority than the root -> up() swaps, moving this item to index 0.
	top := &pq.Item{Value: "root", Priority: 1}
	heap.Push(q, top)

	if top.Index != 0 {
		t.Fatalf("top.Index=%d, want 0 after sift-up", top.Index)
	}
	for i, it := range *q {
		if it.Index != i {
			t.Fatalf("index drift after swap: item %q Index=%d, want %d", it.Value, it.Index, i)
		}
	}
	if heap.Pop(q).(*pq.Item).Value != "root" {
		t.Fatal("min-heap root not the lowest priority item")
	}
}

// TestRemoveEachByIndex pushes several items and removes them one by one using
// each item's own Index, verifying the right item comes out every time.
func TestRemoveEachByIndex(t *testing.T) {
	q := pq.New()
	items := []*pq.Item{
		{Value: "a", Priority: 10},
		{Value: "b", Priority: 20},
		{Value: "c", Priority: 30},
		{Value: "d", Priority: 40},
	}
	for _, it := range items {
		heap.Push(q, it)
	}

	want := map[string]bool{"a": true, "b": true, "c": true, "d": true}
	for _, target := range items {
		got := pq.RemoveAt(q, target.Index)
		if !want[got.Value] {
			t.Fatalf("removed unexpected %q", got.Value)
		}
		delete(want, got.Value)
		if got != target {
			t.Fatalf("removed %q, want pointer to same %q", got.Value, target.Value)
		}
	}
	if q.Len() != 0 {
		t.Fatalf("len=%d, want 0", q.Len())
	}
}
