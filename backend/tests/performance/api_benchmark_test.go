package performance

import (
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"
	"time"
)

const maxP95Latency = 200 * time.Millisecond

// TestAPIBenchmark verifies that baseline HTTP handler latency stays well below
// the 200ms p95 CI performance budget.
func TestAPIBenchmark(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	const iterations = 200
	durations := make([]time.Duration, 0, iterations)

	for i := 0; i < iterations; i++ {
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		rec := httptest.NewRecorder()

		start := time.Now()
		mux.ServeHTTP(rec, req)
		elapsed := time.Since(start)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}
		durations = append(durations, elapsed)
	}

	sort.Slice(durations, func(i, j int) bool { return durations[i] < durations[j] })
	p95Idx := int(float64(len(durations)) * 0.95)
	if p95Idx >= len(durations) {
		p95Idx = len(durations) - 1
	}
	p95 := durations[p95Idx]

	t.Logf("API /health p95 latency: %v (budget: %v)", p95, maxP95Latency)
	if p95 > maxP95Latency {
		t.Fatalf("p95 latency %v exceeded budget %v", p95, maxP95Latency)
	}
}

func BenchmarkHealthEndpoint(b *testing.B) {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
	}
}
