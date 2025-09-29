package reporter

import (
	"fmt"
	"sort"
	"strings"

	"stress-test/internal/metrics"
)

type Reporter struct {
	metrics *metrics.Metrics
}

func New(metrics *metrics.Metrics) *Reporter {
	return &Reporter{
		metrics: metrics,
	}
}

func (r *Reporter) GenerateReport() {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("RELATÓRIO DOS TESTES")
	fmt.Println(strings.Repeat("=", 60))

	r.printSummary()
	r.printStatusDistribution()
	r.printPerformanceMetrics()

	fmt.Println(strings.Repeat("=", 60))
}

func (r *Reporter) printSummary() {
	fmt.Println("\nRESUMO GERAL:")
	fmt.Printf("   Tempo total de execução: %v\n", r.metrics.GetTotalDuration())
	fmt.Printf("   Total de requests enviados: %d\n", r.metrics.TotalRequests)
	fmt.Printf("   Requests completados: %d\n", r.metrics.GetCompletedRequests())
	fmt.Printf("   Requests por segundo: %.2f\n", r.calculateRPS())
}

func (r *Reporter) printStatusDistribution() {
	fmt.Println("\nDISTRIBUIÇÃO DE STATUS HTTP:")

	statusCodes := r.metrics.GetStatusCodes()

	var codes []int
	for code := range statusCodes {
		codes = append(codes, code)
	}
	sort.Ints(codes)

	for _, code := range codes {
		count := statusCodes[code]
		percentage := float64(count) / float64(r.metrics.GetCompletedRequests()) * 100

		fmt.Printf("   Status %d: %d requests (%.1f%%)\n",
			code, count, percentage)
	}

	if count, exists := statusCodes[200]; exists {
		fmt.Printf("\nRequests bem-sucedidos (200): %d\n", count)
	}
}

func (r *Reporter) printPerformanceMetrics() {
	fmt.Println("\nMÉTRICAS DE PERFORMANCE:")
	fmt.Printf("   Tempo médio de resposta: %v\n", r.metrics.GetAverageResponseTime())

	if r.metrics.GetCompletedRequests() > 0 {
		successRate := r.calculateSuccessRate()
		fmt.Printf("   Taxa de sucesso: %.1f%%\n", successRate)
	}
}

func (r *Reporter) calculateRPS() float64 {
	duration := r.metrics.GetTotalDuration()
	if duration.Seconds() == 0 {
		return 0
	}
	return float64(r.metrics.GetCompletedRequests()) / duration.Seconds()
}

func (r *Reporter) calculateSuccessRate() float64 {
	statusCodes := r.metrics.GetStatusCodes()
	successCount := 0

	for code, count := range statusCodes {
		if code >= 200 && code < 300 {
			successCount += count
		}
	}

	return float64(successCount) / float64(r.metrics.GetCompletedRequests()) * 100
}
