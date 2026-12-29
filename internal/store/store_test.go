package store

import (
	"context"
	"sync"
	"testing"
)

// 100 customers order at the same moment: none may be lost
func TestMemManyCustomers(t *testing.T) {
	m := &Mem{}
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			m.Create(context.Background(), "book")
		}()
	}
	wg.Wait()

	orders, err := m.List(context.Background())
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if len(orders) != 100 {
		t.Errorf("got %d orders, want 100", len(orders))
	}
}
