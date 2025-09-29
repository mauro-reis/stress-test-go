package metrics

import (
	"sync"
	"time"
)

type Metrics struct {
	mu                sync.RWMutex
	TotalRequests     int
	CompletedRequests int
	StatusCodes       map[int]int
	StartTime         time.Time
	EndTime           time.Time
	ResponseTimes     []time.Duration
}

func New() *Metrics {
	return &Metrics{
		StatusCodes:   make(map[int]int),
		ResponseTimes: make([]time.Duration, 0),
		StartTime:     time.Now(),
	}
}

func (m *Metrics) RecordRequest(statusCode int, responseTime time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.CompletedRequests++
	m.StatusCodes[statusCode]++
	m.ResponseTimes = append(m.ResponseTimes, responseTime)
}

func (m *Metrics) SetTotalRequests(total int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.TotalRequests = total
}

func (m *Metrics) Finish() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.EndTime = time.Now()
}

func (m *Metrics) GetTotalDuration() time.Duration {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.EndTime.Sub(m.StartTime)
}

func (m *Metrics) GetStatusCodes() map[int]int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[int]int)
	for k, v := range m.StatusCodes {
		result[k] = v
	}
	return result
}

func (m *Metrics) GetCompletedRequests() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.CompletedRequests
}

func (m *Metrics) GetAverageResponseTime() time.Duration {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if len(m.ResponseTimes) == 0 {
		return 0
	}

	var total time.Duration
	for _, rt := range m.ResponseTimes {
		total += rt
	}

	return total / time.Duration(len(m.ResponseTimes))
}
