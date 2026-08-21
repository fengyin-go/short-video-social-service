package app

import (
	"testing"

	"shortvideo/internal/config"
	"shortvideo/pkg/logger"
)

func TestNew(t *testing.T) {
	cfg := &config.Config{Addr: ":8080", MaxPageSize: 100}
	log := logger.NewLevel(logger.LevelError)
	application, err := New(cfg, log)
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	if application == nil {
		t.Fatalf("app not nil")
	}
	if application.Routes() == nil {
		t.Fatalf("routes not nil")
	}
}
