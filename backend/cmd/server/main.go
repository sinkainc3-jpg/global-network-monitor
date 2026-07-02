package main

import (
	"encoding/json"
	"net/http"
	"strings"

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
		results := make([]Response, 0)
		for _, u := range urls {
			result, err := checker.CheckURL(u)
			if err != nil {
				results = append(results, Response{
					URL:       u,
					Reachable: false,
					Status:    0,
					LatencyMS: 0,
				})
				continue
			}
			results = append(results, Response{
				URL:       u,
				Reachable: result.Reachable,
				Status:    result.Status,
				LatencyMS: result.LatencyMS,
			})
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(results)
	})

	http.ListenAndServe(":8080", nil)
}
