package balancer

import "time"

const (
	failureLimitDefault  = 3
	recoveryAfterDefault = 10 * time.Second
	tickerInterval       = 5 * time.Second
	backendFailureRate   = 0.1
	maxRandomInt         = 1_000_000_000
	float64Divisor       = 1e9
	maxSleepMillis       = 100
)
