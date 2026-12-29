package store

import (
	"context"
	"sync"
)

type Order struct {
	ID     int    `json:"id"`
	Item   string `json:"item"`
	Status string `json:"status"`
}

type Store interface {
	Create(ctx context.Context, item string) (Order, error)
	List(ctx context.Context) ([]Order, error)
	Ping(ctx context.Context) error
}

type Mem struct {
	mu     sync.Mutex
	orders []Order
}

func (m *Mem) Create(_ context.Context, item string) (Order, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	o := Order{ID: len(m.orders) + 1, Item: item, Status: "NEW"}
	m.orders = append(m.orders, o)
	return o, nil
}

func (m *Mem) List(_ context.Context) ([]Order, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	list := make([]Order, len(m.orders))
	copy(list, m.orders)
	return list, nil
}

func (m *Mem) Ping(_ context.Context) error { return nil }
