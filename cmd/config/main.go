package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"

	"github.com/MichaelJ43/cloud-maintenance/internal/run"
)

func main() {
	lambda.Start(handler)
}

func handler(ctx context.Context, _ events.CloudWatchEvent) error {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	return run.AccountChecker(ctx)
}
