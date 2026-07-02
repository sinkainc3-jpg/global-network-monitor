package checker

import (
	"net/http"
	"time"
)
type Result struct {
	Reachable bool
	Status int
	LatencyMS int64
}

func CheckURL(url string) (Result, error) {
	start := time.Now()
	resp, err := http.Get(url)
	if err != nil {
		return Result{
			Reachable: false, 
			Status: 0,
			LatencyMS: time.Since(start).Milliseconds(),
		}, err
	}
	defer resp.Body.Close()

	return Result{
		Reachable: true,
		Status:	resp.StatusCode,
		LatencyMS: time.Since(start).Milliseconds(),
	}, nil  
}