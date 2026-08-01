package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/sbwise01/dockerhub-image-retention/internal/config"
	"github.com/sbwise01/dockerhub-image-retention/internal/dockerhub"
	jsonlog "github.com/sbwise01/dockerhub-image-retention/internal/log"
	"github.com/sbwise01/dockerhub-image-retention/internal/runner"
	"github.com/sbwise01/dockerhub-image-retention/internal/ssmparams"
)

var version = "dev"

func main() {
	ctx := context.Background()
	cfgPath := envOrDefault("CONFIG_PATH", "/config/config.yaml")
	region := envOrDefault("AWS_REGION", "us-east-2")
	usernameParam := envOrDefault("SSM_USERNAME_PARAM", "/dockerhub/api/username")
	tokenParam := envOrDefault("SSM_TOKEN_PARAM", "/dockerhub/api/token")

	cfg, err := config.Load(cfgPath)
	if err != nil {
		fail(err)
	}
	logger := jsonlog.New(cfg.DryRun)
	logger.Info("starting dockerhub-image-retention", map[string]any{
		"version": version,
		"config":  cfgPath,
	})

	creds, err := ssmparams.LoadDockerHubCredentials(ctx, region, usernameParam, tokenParam)
	if err != nil {
		fail(err)
	}
	hub, err := dockerhub.NewClient(creds.Username, creds.Token)
	if err != nil {
		fail(err)
	}

	runCtx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()

	r := runner.Runner{
		Config: cfg,
		Hub:    hub,
		Logger: logger,
	}
	if err := r.Run(runCtx); err != nil {
		logger.Error("run failed", err)
		os.Exit(1)
	}
	logger.Info("completed successfully", nil)
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func fail(err error) {
	logger := jsonlog.New(true)
	logger.Error("startup failed", err)
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
