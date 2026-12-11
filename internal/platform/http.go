package platform

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"
)

type metricsState struct {
	mu       sync.Mutex
	requests int
	duration time.Duration
	statuses map[int]int
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (recorder *statusRecorder) WriteHeader(status int) {
	recorder.status = status
	recorder.ResponseWriter.WriteHeader(status)
}

func (recorder *statusRecorder) Write(value []byte) (int, error) {
	if recorder.status == 0 {
		recorder.status = http.StatusOK
	}
	return recorder.ResponseWriter.Write(value)
}

func Wrap(inner http.Handler, serviceName string) http.Handler {
	metrics := &metricsState{statuses: make(map[int]int)}
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		requestID := request.Header.Get("X-Request-ID")
		if requestID == "" {
			requestID = randomID()
		}
		response.Header().Set("X-Request-ID", requestID)
		path := request.URL.Path
		apiKey := os.Getenv("ECO_API_KEY")

		if path == "/ready" {
			writeJSON(response, http.StatusOK, map[string]string{"status": "ready", "service": serviceName})
			return
		}
		if apiKey != "" && path != "/health" && request.Header.Get("Authorization") != "Bearer "+apiKey {
			writeJSON(response, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		if path == "/metrics" {
			writeMetrics(response, serviceName, metrics)
			return
		}

		started := time.Now()
		recorder := &statusRecorder{ResponseWriter: response}
		inner.ServeHTTP(recorder, request)
		duration := time.Since(started)
		status := recorder.status
		if status == 0 {
			status = http.StatusOK
		}
		metrics.mu.Lock()
		metrics.requests++
		metrics.duration += duration
		metrics.statuses[status]++
		metrics.mu.Unlock()
		_ = json.NewEncoder(os.Stdout).Encode(map[string]any{
			"timestamp":   time.Now().UTC().Format(time.RFC3339Nano),
			"level":       "info",
			"service":     serviceName,
			"message":     "request_completed",
			"request_id":  requestID,
			"method":      request.Method,
			"path":        path,
			"status":      status,
			"duration_ms": duration.Milliseconds(),
		})
	})
}

func writeJSON(response http.ResponseWriter, status int, value any) {
	response.Header().Set("Content-Type", "application/json; charset=utf-8")
	response.Header().Set("Cache-Control", "no-store")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(value)
}

func writeMetrics(response http.ResponseWriter, serviceName string, metrics *metricsState) {
	metrics.mu.Lock()
	defer metrics.mu.Unlock()
	response.Header().Set("Content-Type", "text/plain; version=0.0.4")
	_, _ = response.Write([]byte("# HELP eco_requests_total ECO request count\n# TYPE eco_requests_total counter\n"))
	for status, count := range metrics.statuses {
		_, _ = response.Write([]byte("eco_requests_total{service=\"" + serviceName + "\",status=\"" + http.StatusText(status) + "\"} " + strconv.Itoa(count) + "\n"))
	}
	_, _ = response.Write([]byte("eco_request_duration_ms_sum{service=\"" + serviceName + "\"} " + strconv.FormatInt(metrics.duration.Milliseconds(), 10) + "\n"))
	_, _ = response.Write([]byte("eco_requests_active{service=\"" + serviceName + "\"} " + strconv.Itoa(metrics.requests) + "\n"))
}

func randomID() string {
	value := make([]byte, 16)
	if _, err := rand.Read(value); err != nil {
		return "eco-request"
	}
	return hex.EncodeToString(value)
}
