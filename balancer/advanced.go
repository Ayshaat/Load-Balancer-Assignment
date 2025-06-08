package balancer

import (
	"container/heap"
	"context"
	"errors"
	"homework_5_2/internal"
	"sync"
	"time"
)

type backendWrapperLoad struct {
	backend    *BackendImpl
	addr       string
	failures   int
	lastFailed time.Time
	load       int
	index      int
}

type loadHeap []*backendWrapperLoad

func (h loadHeap) Len() int           { return len(h) }
func (h loadHeap) Less(i, j int) bool { return h[i].load < h[j].load }
func (h loadHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].index = i
	h[j].index = j
}

func (h *loadHeap) Push(x any) {
	n := len(*h)

	item, ok := x.(*backendWrapperLoad)
	if !ok {
		panic("type assertion failed")
	}
	item.index = n
	*h = append(*h, item)
}

func (h *loadHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	item.index = -1
	*h = old[:n-1]

	return item
}

type AdvancedBalancer struct {
	mu       sync.Mutex
	heap     loadHeap
	failures map[string]*backendWrapperLoad

	failureLimit  int
	recoveryAfter time.Duration
}

func NewAdvancedBalancer(addrs []string) *AdvancedBalancer {
	b := &AdvancedBalancer{
		failures:      make(map[string]*backendWrapperLoad),
		failureLimit:  failureLimitDefault,
		recoveryAfter: recoveryAfterDefault,
	}

	for _, addr := range addrs {
		w := &backendWrapperLoad{
			backend: NewBackend(addr),
			addr:    addr,
		}
		b.heap = append(b.heap, w)
	}

	heap.Init(&b.heap)

	go b.failureRecoveryLoop()

	return b
}

func (b *AdvancedBalancer) failureRecoveryLoop() {
	ticker := time.NewTicker(tickerInterval)
	defer ticker.Stop()

	for range ticker.C {
		b.mu.Lock()

		now := time.Now()
		for addr, backend := range b.failures {
			if now.Sub(backend.lastFailed) > b.recoveryAfter {
				delete(b.failures, addr)
				heap.Push(&b.heap, backend)
			}
		}
		b.mu.Unlock()
	}
}

func (b *AdvancedBalancer) Invoke(ctx context.Context, req internal.Request) (internal.Response, error) {
	b.mu.Lock()
	if b.heap.Len() == 0 {
		b.mu.Unlock()
		return nil, errors.New("no healthy backends")
	}

	backend, ok := heap.Pop(&b.heap).(*backendWrapperLoad)
	if !ok {
		panic("type assertion failed")
	}

	backend.load++
	heap.Push(&b.heap, backend)
	b.mu.Unlock()

	resp, err := backend.backend.Invoke(ctx, req)

	b.mu.Lock()

	backend.load--
	if err != nil {
		backend.failures++

		backend.lastFailed = time.Now()
		if backend.failures >= b.failureLimit {
			deleteFromHeap(&b.heap, backend)
			b.failures[backend.addr] = backend
		}
	} else {
		backend.failures = 0
	}

	heap.Fix(&b.heap, backend.index)
	b.mu.Unlock()

	return resp, err
}

func deleteFromHeap(h *loadHeap, target *backendWrapperLoad) {
	for i, b := range *h {
		if b == target {
			heap.Remove(h, i)
			return
		}
	}
}

var _ internal.Backend = &AdvancedBalancer{}
