package ciwatch

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

type apiRequest struct {
	Method string
	Path   string
	Query  string
	Auth   string
}

type apiRecorder struct {
	mu       sync.Mutex
	requests []apiRequest
}

func (r *apiRecorder) record(req *http.Request) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.requests = append(r.requests, apiRequest{
		Method: req.Method,
		Path:   req.URL.Path,
		Query:  req.URL.RawQuery,
		Auth:   req.Header.Get("Authorization"),
	})
}

func (r *apiRecorder) snapshot() []apiRequest {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]apiRequest, len(r.requests))
	copy(out, r.requests)
	return out
}

func (r *apiRecorder) count() int {
	return len(r.snapshot())
}

func (r *apiRecorder) countPath(path string) int {
	total := 0
	for _, req := range r.snapshot() {
		if req.Path == path {
			total++
		}
	}
	return total
}

func newFakeAPI(t *testing.T, handler http.Handler) (*httptest.Server, *apiRecorder) {
	t.Helper()
	recorder := &apiRecorder{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		recorder.record(req)
		handler.ServeHTTP(w, req)
	}))
	t.Cleanup(server.Close)
	return server, recorder
}

func writeJSONResponse(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeConfigFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "ci-watch.json")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}

func writeFixtureFile(t *testing.T, path, content string) error {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

func writeConfigMap(t *testing.T, values map[string]any) string {
	t.Helper()
	if _, ok := values["schema_version"]; !ok {
		values["schema_version"] = ConfigSchemaVersion
	}
	data, err := json.MarshalIndent(values, "", "  ")
	if err != nil {
		t.Fatalf("marshal config: %v", err)
	}
	return writeConfigFile(t, string(data)+"\n")
}

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{now: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Sleep(ctx context.Context, duration time.Duration) error {
	c.mu.Lock()
	c.now = c.now.Add(duration)
	c.mu.Unlock()
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}

func testOptions(configPath, apiURL string, clock *fakeClock) Options {
	return Options{
		ConfigPath:       configPath,
		APIBaseURL:       apiURL,
		Token:            "test-token-value",
		PollInterval:     time.Second,
		DiscoveryTimeout: 3 * time.Second,
		JobsTimeout:      3 * time.Second,
		Now:              clock.Now,
		Sleep:            clock.Sleep,
	}
}

func runJSON(id int64, name, sha, event, status string, conclusion any, createdAt time.Time, branch string) map[string]any {
	return map[string]any{
		"id":          id,
		"name":        name,
		"head_sha":    sha,
		"event":       event,
		"status":      status,
		"conclusion":  conclusion,
		"html_url":    "https://github.example/runs/" + itoa(id),
		"head_branch": branch,
		"created_at":  createdAt.UTC().Format(time.RFC3339),
	}
}

func jobJSON(id int64, name, status string, conclusion any) map[string]any {
	return map[string]any{
		"id":         id,
		"name":       name,
		"status":     status,
		"conclusion": conclusion,
		"html_url":   "https://github.example/jobs/" + itoa(id),
	}
}

func runsResponse(runs ...map[string]any) map[string]any {
	if runs == nil {
		runs = []map[string]any{}
	}
	return map[string]any{"total_count": len(runs), "workflow_runs": runs}
}

func jobsResponse(jobs ...map[string]any) map[string]any {
	if jobs == nil {
		jobs = []map[string]any{}
	}
	return map[string]any{"total_count": len(jobs), "jobs": jobs}
}

func itoa(value int64) string {
	if value == 0 {
		return "0"
	}
	negative := value < 0
	if negative {
		value = -value
	}
	var digits [20]byte
	index := len(digits)
	for value > 0 {
		index--
		digits[index] = byte('0' + value%10)
		value /= 10
	}
	if negative {
		index--
		digits[index] = '-'
	}
	return string(digits[index:])
}

func mustEncodeReport(t *testing.T, report Report) []byte {
	t.Helper()
	data, err := EncodeReport(report, false)
	if err != nil {
		t.Fatalf("encode report: %v", err)
	}
	return data
}

func derefString(value *string) string {
	if value == nil {
		return "<nil>"
	}
	return *value
}

func derefInt64(value *int64) int64 {
	if value == nil {
		return -1
	}
	return *value
}
