package cmd

import (
	"fmt"
	"net/http"
	"time"

	"github.com/jonilsonds9/goexpert-desafio-stress-test/internal/loadtest"
)

func runLoadTest(url string, total, concurrency int) (loadtest.Result, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	engine := loadtest.Engine{Client: client}
	return engine.Run(url, total, concurrency)
}

func printReport(r loadtest.Result, duration time.Duration) {
	fmt.Printf("\n===== Relatório do Stress Test =====\n")
	fmt.Printf("Tempo total: %s\n", duration)
	fmt.Printf("Total de requests: %d\n", r.Total)
	fmt.Printf("HTTP 200: %d\n", r.Status2xx)
	fmt.Printf("Outros status:\n")
	for code, count := range r.StatusCodesDist {
		if code >= 200 && code < 300 {
			continue
		}
		fmt.Printf("  %d: %d\n", code, count)
	}
}
