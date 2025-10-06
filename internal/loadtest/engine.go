package loadtest

import (
	"net/http"
	"sync"
)

type Engine struct {
	Client *http.Client
}

type Result struct {
	Total           int
	Status2xx       int
	StatusCodesDist map[int]int
}

func (e Engine) Run(url string, totalRequests, concurrency int) (Result, error) {
	if e.Client == nil {
		e.Client = http.DefaultClient
	}

	statusCodeResults := make(chan int, totalRequests)

	var wg sync.WaitGroup
	wg.Add(concurrency)

	requestsPerWorker := totalRequests / concurrency
	remainderRequests := totalRequests % concurrency

	for i := 0; i < concurrency; i++ {
		jobs := requestsPerWorker
		if i < remainderRequests {
			jobs++
		}

		go func(numJobs int) {
			defer wg.Done()
			for requestIndex := 0; requestIndex < numJobs; requestIndex++ {
				code := makeRequest(e.Client, url)
				statusCodeResults <- code
			}
		}(jobs)
	}

	go func() {
		wg.Wait()
		close(statusCodeResults)
	}()

	aggregated := Result{Total: totalRequests, StatusCodesDist: make(map[int]int)}
	for statusCode := range statusCodeResults {
		aggregated.StatusCodesDist[statusCode]++
		if statusCode >= 200 && statusCode < 300 {
			aggregated.Status2xx++
		}
	}

	return aggregated, nil
}

func makeRequest(client *http.Client, url string) int {
	resp, err := client.Get(url)
	if err != nil {
		// usa 0 para erro de transporte/timeout
		return 0
	}
	defer resp.Body.Close()
	return resp.StatusCode
}
