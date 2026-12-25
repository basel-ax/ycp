package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/basel-ax/ycp/config"
	"github.com/basel-ax/ycp/mock"
	"github.com/basel-ax/ycp/processor"
	"github.com/basel-ax/ycp/redis"
	"github.com/basel-ax/ycp/ui"
	"github.com/basel-ax/ycp/youtube"
)

var errESC = errors.New("ESC pressed")

// openComments returns the live chat stream, or the mock stream when no stream
// is configured or YouTube cannot be reached.
func openComments(ctx context.Context, cfg *config.Config) <-chan string {
	if cfg.StreamURL != "" {
		comments, err := openYouTube(ctx, cfg)
		if err == nil {
			return comments
		}
		if ctx.Err() == nil {
			log.Printf("YouTube unavailable, falling back to mock comments: %v", err)
			fmt.Printf("WARNING: YouTube chat unavailable (%v).\nUsing MOCK comments. They are still counted in Redis.\n", err)
		}
	}
	return mock.Open(ctx)
}

func openYouTube(ctx context.Context, cfg *config.Config) (<-chan string, error) {
	if cfg.YouTubeAPIKey == "" {
		return nil, errors.New("YOUTUBE_API_KEY is empty")
	}
	return youtube.Open(ctx, cfg.StreamURL, cfg.YouTubeAPIKey)
}

// run feeds comments to proc until it is done, the stream ends or ctx is cancelled.
func run(ctx context.Context, proc *processor.Processor, comments <-chan string) {
	for {
		select {
		case <-ctx.Done():
			return
		case comment, ok := <-comments:
			if !ok || proc.Process(ctx, comment) {
				return
			}
		}
	}
}

func main() {
	devMode := flag.Bool("dev", false, "Enable development mode (print comments to console)")
	flag.Parse()

	cfg, err := config.LoadConfig(".env")
	if err != nil {
		log.Fatalf("Error loading configuration: %v", err)
	}

	redisClient, err := redis.NewRedisClient(cfg.RedisHost, cfg.RedisPort, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		log.Fatalf("Error initializing Redis client: %v", err)
	}
	defer redisClient.Close()

	comments := log.New(os.Stdout, "Comment: ", 0)
	if !*devMode {
		file, err := os.Create(fmt.Sprintf("comments_%s.log", time.Now().Format("2006-01-02_15-04-05")))
		if err != nil {
			log.Fatalf("Error initializing log file: %v", err)
		}
		defer file.Close()
		comments = log.New(file, "", 0)
		log.SetOutput(file)
	}

	proc := processor.New(cfg, redisClient, comments)

	ui.DisplayHomeScreen(cfg.TotalLimit, cfg.TimeLimit, cfg.RedisCount, cfg.FinalComment)
	fmt.Scanln()
	ui.ClearConsole()

	sigCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithCancelCause(sigCtx)
	defer cancel(nil)

	source := openComments(ctx, cfg)

	ctx, cancelTimeout := context.WithTimeout(ctx, time.Duration(cfg.TimeLimit)*time.Second)
	defer cancelTimeout()

	restoreTerminal := ui.WatchQuit(func() { cancel(errESC) })
	run(ctx, proc, source)
	restoreTerminal()

	switch {
	case errors.Is(context.Cause(ctx), errESC):
		fmt.Println("\nESC pressed. Stopping...")
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		fmt.Println("\nTime limit reached. Shutting down...")
	case ctx.Err() != nil:
		fmt.Println("\nReceived interrupt signal. Shutting down...")
	default:
		fmt.Println("\nProcessing completed.")
	}

	stats := proc.Stats()
	ui.DisplayFinalScreen(stats.CommentsRead, stats.LettersTyped, stats.CommandsSent, stats.Triggered)
}
