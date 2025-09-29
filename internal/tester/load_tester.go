package tester

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"stress-test/internal/cli"
	"stress-test/internal/metrics"
	"stress-test/internal/reporter"
)

type LoadTester struct {
	config  *cli.Config
	client  *http.Client
	metrics *metrics.Metrics
}

func New(config *cli.Config) *LoadTester {
	return &LoadTester{
		config: config,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		metrics: metrics.New(),
	}
}

func (lt *LoadTester) Run() error {
	lt.metrics.SetTotalRequests(lt.config.Requests)

	semaphore := make(chan struct{}, lt.config.Concurrency)

	var wg sync.WaitGroup

	requestChan := make(chan int, lt.config.Requests)

	for i := 0; i < lt.config.Requests; i++ {
		requestChan <- i + 1
	}
	close(requestChan)

	for i := 0; i < lt.config.Concurrency; i++ {
		wg.Add(1)
		go lt.worker(&wg, semaphore, requestChan)
	}

	wg.Wait()

	lt.metrics.Finish()

	reporter := reporter.New(lt.metrics)
	reporter.GenerateReport()

	return nil
}

func (lt *LoadTester) worker(wg *sync.WaitGroup, semaphore chan struct{}, requestChan <-chan int) {
	defer wg.Done()

	for requestNum := range requestChan {
		semaphore <- struct{}{}

		lt.executeRequest(requestNum)

		<-semaphore
	}
}

func (lt *LoadTester) executeRequest(requestNum int) {
	startTime := time.Now()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", lt.config.URL, nil)
	if err != nil {
		lt.metrics.RecordRequest(0, time.Since(startTime))
		return
	}

	req.Header.Set("User-Agent", "Load-Tester/1.0")

	resp, err := lt.client.Do(req)
	responseTime := time.Since(startTime)

	if err != nil {
		lt.metrics.RecordRequest(0, responseTime)
		return
	}
	defer resp.Body.Close()

	lt.metrics.RecordRequest(resp.StatusCode, responseTime)

	if requestNum%100 == 0 {
		fmt.Printf("Progresso: %d requests completados\n", requestNum)
	}
}
