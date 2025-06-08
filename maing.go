package main

import (
	"context"
	"fmt"
	"time"

	"homework_5_2/balancer"
	"homework_5_2/internal"
)

const mainSleepDuration = 200 * time.Millisecond

func testBalancer(b internal.Backend) {
	ctx := context.Background()
	for i := 0; i < 20; i++ {
		resp, err := b.Invoke(ctx, fmt.Sprintf("request-%d", i))
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		} else {
			fmt.Printf("Response: %v\n", resp)
		}

		time.Sleep(mainSleepDuration)
	}
}

func main() {
	addrs := []string{"127.0.0.1:8080", "127.0.0.1:8081", "127.0.0.1:8082"}

	fmt.Println("Testing Basic Balancer")
	basic := balancer.NewBasicBalancer(addrs)
	testBalancer(basic)

	fmt.Println("\nTesting Intermediate Balancer")
	intermediate := balancer.NewIntermediateBalancer(addrs)
	testBalancer(intermediate)

	fmt.Println("\nTesting Advanced Balancer")
	advanced := balancer.NewAdvancedBalancer(addrs)
	testBalancer(advanced)
}
