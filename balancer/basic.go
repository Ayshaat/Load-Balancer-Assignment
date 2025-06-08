package balancer

import (
	"context"
	"errors"
	"homework_5_2/internal"
	"sync"
)

type BasicBalancer struct {
	backends []*BackendImpl
	mu       sync.Mutex
	next     int
}

func NewBasicBalancer(addrs []string) *BasicBalancer {
	b := &BasicBalancer{}
	for _, addr := range addrs {
		b.backends = append(b.backends, NewBackend(addr))
	}

	return b
}

func (b *BasicBalancer) Invoke(ctx context.Context, req internal.Request) (internal.Response, error) {
	b.mu.Lock()
	if len(b.backends) == 0 {
		b.mu.Unlock()
		return nil, errors.New("no backends available")
	}

	backend := b.backends[b.next]
	b.next = (b.next + 1) % len(b.backends)
	b.mu.Unlock()

	resp, err := backend.Invoke(ctx, req)

	return resp, err
}

var _ internal.Backend = &BasicBalancer{}
