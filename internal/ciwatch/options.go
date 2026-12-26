package ciwatch

import (
	"context"
	"net/http"
	"time"
)

// Options are CLI and library inputs for one synchronous watch.
//
// ConfigPath points at the project config; explicit fields override config
// values. The remaining fields are seams for tests and embedders.
type Options struct {
	ConfigPath string
	Repository string
	Workflow   string
	Jobs       []string
	Event      string

	PullRequest int
	SHA         string
	ReportPath  string
	LogsDir     string
	StepLogs    []string
	Pretty      bool

	PollSeconds         int
	DiscoveryTimeoutMin int
	JobsTimeoutMin      int
	WaitForHeadSeconds  int

	APIBaseURL  string
	HTTPClient  *http.Client
	Token       string
	TokenSource func(context.Context) (string, error)

	PollInterval       time.Duration
	DiscoveryTimeout   time.Duration
	JobsTimeout        time.Duration
	WaitForHeadTimeout time.Duration
	Now                func() time.Time
	Sleep              func(context.Context, time.Duration) error
}

func (o Options) now() time.Time {
	if o.Now != nil {
		return o.Now()
	}
	return time.Now()
}

func (o Options) sleep(ctx context.Context, duration time.Duration) error {
	if o.Sleep != nil {
		return o.Sleep(ctx, duration)
	}
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
