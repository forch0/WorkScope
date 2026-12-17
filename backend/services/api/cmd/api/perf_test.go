//go:build perf

// Performance pack (spec §14.5) — measures p50/p95/p99 for the analytical
// endpoints against a seeded database in-process. Run with:
//
//	INTEGRATION_DATABASE_URL=postgres://workscope:pw@localhost:5432/postgres?sslmode=disable \
//	  go test -tags perf ./services/api/cmd/api -v
//
// Results are recorded in docs/BENCHMARKS.md against the §13 targets:
// dashboard <2s, analytics <3s, p95 <500ms.
package main

import (
	"fmt"
	"net/http"
	"sort"
	"sync"
	"testing"
	"time"
)

// §13 targets. Assertions carry 4x headroom so modest CI hardware doesn't
// flake — real numbers are printed for the benchmarks doc.
var targets = map[string]time.Duration{
	"dashboard_p95": 2 * time.Second,
	"analytics_p95": 3 * time.Second,
	"api_p95":       500 * time.Millisecond,
}

func TestPerformancePack(t *testing.T) {
	s := newTestServer(t)
	admin := s.login(t, "acme", "admin@acme.test", "workscope-dev")

	endpoints := []struct {
		name, path string
		target     time.Duration // p95 budget (with headroom)
	}{
		{"engineering_overview", "/api/v1/engineering/overview", targets["analytics_p95"]},
		{"engineering_issues", "/api/v1/engineering/issues?per_page=100", targets["analytics_p95"]},
		{"operations_overview", "/api/v1/operations/overview", targets["analytics_p95"]},
		{"operations_trends", "/api/v1/operations/trends?range=90d", targets["analytics_p95"]},
		{"integrations_list", "/api/v1/integrations", targets["api_p95"]},
		{"audit_logs", "/api/v1/admin/audit-logs?per_page=100", targets["api_p95"]},
		{"organisation", "/api/v1/admin/organisation", targets["api_p95"]},
	}

	for _, ep := range endpoints {
		t.Run(ep.name, func(t *testing.T) {
			const n = 60
			durs := make([]time.Duration, 0, n)
			for i := 0; i < n; i++ {
				start := time.Now()
				code, _ := s.req(t, http.MethodGet, ep.path, nil, admin)
				durs = append(durs, time.Since(start))
				if code != 200 {
					t.Fatalf("%s: status %d", ep.path, code)
				}
			}
			p50, p95, p99 := percentiles(durs)
			t.Logf("%-25s p50=%-10s p95=%-10s p99=%-10s budget95=%s",
				ep.name, p50, p95, p99, ep.target)
			if p95 > ep.target*4 {
				t.Fatalf("%s p95 %s exceeds 4x budget %s", ep.name, p95, ep.target)
			}
		})
	}

	t.Run("concurrent_load", func(t *testing.T) {
		// 16 concurrent clients × 10 requests across mixed endpoints.
		const workers, per = 16, 10
		var mu sync.Mutex
		var durs []time.Duration
		var errs int
		var wg sync.WaitGroup
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				path := endpoints[i%len(endpoints)].path
				for j := 0; j < per; j++ {
					start := time.Now()
					req, _ := http.NewRequest(http.MethodGet, s.ts.URL+path, nil)
					req.Header.Set("Authorization", "Bearer "+admin)
					resp, err := http.DefaultClient.Do(req)
					d := time.Since(start)
					if err != nil || resp.StatusCode != 200 {
						mu.Lock()
						errs++
						mu.Unlock()
						if resp != nil {
							resp.Body.Close()
						}
						continue
					}
					resp.Body.Close()
					mu.Lock()
					durs = append(durs, d)
					mu.Unlock()
				}
			}(i)
		}
		wg.Wait()
		if errs > 0 {
			t.Fatalf("%d failed requests under concurrent load", errs)
		}
		p50, p95, p99 := percentiles(durs)
		t.Logf("%-25s n=%d p50=%-10s p95=%-10s p99=%-10s", "concurrent_load", len(durs), p50, p95, p99)
	})

	t.Run("pagination_at_depth", func(t *testing.T) {
		// Deep page requests must stay fast and stable even when empty.
		for _, page := range []int{10, 100, 1000} {
			start := time.Now()
			code, _ := s.req(t, http.MethodGet,
				fmt.Sprintf("/api/v1/operations/requests?per_page=100&page=%d", page), nil, admin)
			d := time.Since(start)
			if code != 200 {
				t.Fatalf("page=%d: status %d", page, code)
			}
			t.Logf("requests page=%-5d %s", page, d)
		}
	})
}

func percentiles(durs []time.Duration) (p50, p95, p99 time.Duration) {
	sort.Slice(durs, func(i, j int) bool { return durs[i] < durs[j] })
	at := func(p float64) time.Duration {
		i := int(float64(len(durs)) * p)
		if i >= len(durs) {
			i = len(durs) - 1
		}
		return durs[i]
	}
	return at(0.50), at(0.95), at(0.99)
}
