package balancer

import (
	"context"
	"crypto/rand"
	"errors"
	"homework_5_2/internal"
	"math/big"
	"sync"
	"time"
)

type BackendImpl struct {
	addr        string
	mu          sync.Mutex
	failureRate float64
}

func NewBackend(addr string) *BackendImpl {
	return &BackendImpl{
		addr:        addr,
		failureRate: backendFailureRate,
	}
}

func cryptoRandIntn(n int64) (int64, error) {
	num, err := rand.Int(rand.Reader, big.NewInt(n))
	if err != nil {
		return 0, err
	}

	return num.Int64(), nil
}

func cryptoRandFloat64() (float64, error) {
	num, err := rand.Int(rand.Reader, big.NewInt(maxRandomInt))
	if err != nil {
		return 0, err
	}

	return float64(num.Int64()) / float64Divisor, nil
}

func (b *BackendImpl) Invoke(ctx context.Context, req internal.Request) (internal.Response, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	n, err := cryptoRandIntn(maxSleepMillis)
	if err != nil {
		return nil, err
	}

	time.Sleep(time.Duration(n) * time.Millisecond)

	f, err := cryptoRandFloat64()
	if err != nil {
		return nil, err
	}

	if f < b.failureRate {
		return nil, errors.New("simulated backend failure")
	}

	return "response from" + b.addr, nil
}
