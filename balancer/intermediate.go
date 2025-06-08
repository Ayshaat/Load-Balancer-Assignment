package balancer

import (
	"context"
	"errors"
	"homework_5_2/internal"
	"sync"
	"time"
)

type backendWrapper struct {
	backend    *BackendImpl
	failures   int
	lastFailed time.Time
	addr       string
}

type IntermediateBalancer struct {
	backends      []*backendWrapper
	mu            sync.Mutex
	next          int
	failureLimit  int
	recoveryAfter time.Duration
}

func NewIntermediateBalancer(addrs []string) *IntermediateBalancer {
	b := &IntermediateBalancer{
		failureLimit:  failureLimitDefault,
		recoveryAfter: recoveryAfterDefault,
	}
	for _, addr := range addrs {
		b.backends = append(b.backends, &backendWrapper{
			backend: NewBackend(addr),
			addr:    addr,
		})
	}

	go b.recoveryLoop()

	return b
}

func (b *IntermediateBalancer) recoveryLoop() {
	ticker := time.NewTicker(tickerInterval)
	defer ticker.Stop()

	for range ticker.C {
		b.mu.Lock()

		now := time.Now()
		for _, backend := range b.backends {
			if backend.failures >= b.failureLimit && now.Sub(backend.lastFailed) > b.recoveryAfter {
				backend.failures = 0
			}
		}
		b.mu.Unlock()
	}
}

func (b *IntermediateBalancer) Invoke(ctx context.Context, req internal.Request) (internal.Response, error) {
	b.mu.Lock()

	n := len(b.backends)
	if n == 0 {
		b.mu.Unlock()
		return nil, errors.New("no backends available")
	}

	start := b.next
	var backend *backendWrapper
	found := false

	for {
		b.next = (b.next + 1) % n
		candidate := b.backends[b.next]

		if candidate.failures < b.failureLimit {
			backend = candidate
			found = true

			break
		}

		if b.next == start {
			break
		}
	}
	b.mu.Unlock()

	if !found {
		return nil, errors.New("no healthy backends available")
	}

	resp, err := backend.backend.Invoke(ctx, req)

	b.mu.Lock()
	defer b.mu.Unlock()

	if err != nil {
		backend.failures++
		backend.lastFailed = time.Now()
	} else {
		backend.failures = 0
	}

	return resp, err
}

var _ internal.Backend = &IntermediateBalancer{}
