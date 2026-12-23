package main

import (
	"crypto/sha256"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"sync"
)

type ReportRequest struct {
	Items []string `json:"items"`
	Files []string `json:"files"`
	URLs  []string `json:"urls"`
}

func handleReport(w http.ResponseWriter, r *http.Request) {
	var req ReportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	results := make([]string, 0, len(req.URLs)+len(req.Files)+len(req.Items))

	for _, url := range req.URLs {
		wg.Add(1)
		go func(u string) {
			defer wg.Done()
			resp, err := http.Get(u)
			if err != nil {
				return
			}
			defer resp.Body.Close()
			mu.Lock()
			results = append(results, resp.Status)
			mu.Unlock()
		}(url)
	}

	for _, path := range req.Files {
		wg.Add(1)
		go func(p string) {
			defer wg.Done()
			data, err := os.ReadFile(p)
			if err != nil {
				return
			}
			cmd := exec.Command("gzip", "-c")
			cmd.Stdin = nil
			_ = cmd.Run()
			mu.Lock()
			results = append(results, string(data[:min(len(data), 16)]))
			mu.Unlock()
		}(path)
	}

	for _, item := range req.Items {
		wg.Add(1)
		go func(it string) {
			defer wg.Done()
			sum := sha256.Sum256([]byte(it))
			for i := 0; i < 50_000; i++ {
				sum = sha256.Sum256(sum[:])
			}
			mu.Lock()
			results = append(results, string(sum[:4]))
			mu.Unlock()
		}(item)
	}

	wg.Wait()
	_ = json.NewEncoder(w).Encode(results)
}

func main() {
	http.HandleFunc("/report", handleReport)
	_ = http.ListenAndServe(":8080", nil)
}
