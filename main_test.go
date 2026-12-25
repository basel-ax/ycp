package main

import (
	"context"
	"io"
	"log"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/basel-ax/ycp/config"
	"github.com/basel-ax/ycp/processor"
	"github.com/basel-ax/ycp/redis"
)

func TestOpenComments_FallsBackToMock(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cfg := &config.Config{StreamURL: "https://example.com/nope", YouTubeAPIKey: "key"}

	select {
	case comment := <-openComments(ctx, cfg):
		if comment == "" {
			t.Error("empty comment")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no comments received")
	}
}

func TestRun_StopsOnCancelAndClosedStream(t *testing.T) {
	server := miniredis.RunT(t)
	client, err := redis.NewRedisClient("localhost", server.Port(), "", 0)
	if err != nil {
		t.Fatalf("error creating Redis client: %v", err)
	}
	defer client.Close()
	cfg := &config.Config{FinalComment: "abc", RedisCount: 5, TotalLimit: 100}
	proc := processor.New(cfg, client, log.New(io.Discard, "", 0))

	comments := make(chan string, 1)
	comments <- "aa"
	close(comments)
	run(context.Background(), proc, comments)
	if got := proc.Stats().CommandsSent; got != 1 {
		t.Errorf("CommandsSent = %d, want 1", got)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	run(ctx, proc, make(chan string)) // must return
}
