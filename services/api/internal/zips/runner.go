package zips

import (
	"context"
	"log/slog"
)

type inProcessRunner struct {
	build func(ctx context.Context, jobID string) error
}

// NewInProcessRunner runs builds in goroutines detached from the request.
func NewInProcessRunner(build func(ctx context.Context, jobID string) error) Runner {
	return inProcessRunner{build: build}
}

func (r inProcessRunner) Run(jobID string) {
	go func() {
		if err := r.build(context.Background(), jobID); err != nil {
			slog.Error("zip build failed", "job_id", jobID, "err", err.Error())
		}
	}()
}
