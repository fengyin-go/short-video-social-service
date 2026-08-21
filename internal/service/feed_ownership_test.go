package service

import (
	"shortvideo/internal/store"
	"shortvideo/internal/worker"
	"testing"
)

func TestFeedBatchKeepsCacheAndAsyncExportIsolated(t *testing.T) {
	gate := make(chan struct{})
	cache := store.NewFeedCache()
	exporter := worker.NewFeedExporter(gate)
	svc := NewFeedExportService(cache, exporter)
	input := [][]byte{[]byte("clip-a")}
	response := svc.Submit("feed-1", input)
	input[0][0] = 'X'
	response.Items[0][1] = 'Y'
	close(gate)
	exporter.Wait()
	if got := string(cache.Get("feed-1").Items[0]); got != "clip-a" {
		t.Fatalf("cached first feed changed to %q", got)
	}
	if got := string(exporter.Last().Items[0]); got != "clip-a" {
		t.Fatalf("exported first feed changed to %q", got)
	}
	read := cache.Get("feed-1")
	read.Items[0][2] = 'Z'
	if got := string(cache.Get("feed-1").Items[0]); got != "clip-a" {
		t.Fatalf("cache read exposed internal bytes: %q", got)
	}
	exported := exporter.Last()
	exported.Items[0][3] = 'Q'
	if got := string(exporter.Last().Items[0]); got != "clip-a" {
		t.Fatalf("export result exposed worker bytes: %q", got)
	}
}
