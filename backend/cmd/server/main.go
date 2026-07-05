package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"

	"github.com/sinkainc3-jpg/global-network-monitor/backend/internal/checker"
)

type Response struct {
	Reachable bool  `json:"reachable"`
	Status    int   `json:"status"`
	LatencyMS int64 `json:"latency_ms"`
}

func main() {

	http.HandleFunc("/check", func(w http.ResponseWriter, r *http.Request) {

		url := r.URL.Query().Get("url")

		if url == "" {
			http.Error(w, "missing url parameter", http.StatusBadRequest)
			return
		}

		result, err := checker.CheckURL(url)
		resp := Response(result)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(resp)
	})
	http.HandleFunc("/batch", func(w http.ResponseWriter, r *http.Request) {
		urlsParam := r.URL.Query().Get("urls")
		if urlsParam == "" {
			http.Error(w, "missing urls parameter", http.StatusBadRequest)
			return
		}

		urls := strings.Split(urlsParam, ",")
		type Response struct {
			URL       string `json:"url"`
			Reachable bool   `json:"reachable"`
			Status    int    `json:"status"`
			LatencyMS int64  `json:"latency_ms"`
		}
		ch := make(chan Response)
		var wg sync.WaitGroup
		wg.Add(len(urls))
		for _, u := range urls {
			go func(url string) {
				defer wg.Done()
				result, err := checker.CheckURL(url)
				if err != nil {
					ch <- Response{URL: url, Reachable: false, Status: 0, LatencyMS: result.LatencyMS}
					return
				}
				ch <- Response{
					URL:       url,
					Reachable: result.Reachable,
					Status:    result.Status,
					LatencyMS: result.LatencyMS,
				}
			}(u)
		}
		go func() {
			wg.Wait()
			close(ch)
		}()
		var results []Response
		for res := range ch {
			results = append(results, res)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(results)

	})
	fs := http.FileServer(http.Dir("./web"))
	http.Handle("/", fs)
	http.ListenAndServe(":8080", nil)
}
