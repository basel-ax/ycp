# AGENTS.md

A simple, open format for guiding coding agents on the YouTube Stream Comments Processor project.

## Project Overview
The YouTube Stream Comments Processor is a Go 1.25 console application that reads comments from a YouTube stream (mock or real via YouTube Data API v3), processes them based on a configuration file, and interacts with Redis to track letter counts. The application checks for double letters/symbols in comments, compares them with a FINAL_COMMENT string, and updates counts in Redis. When a count exceeds REDIS_COUNT, it resets the count, increases the total limit, and prints the triggering letter.

## Build and Test Commands
- Install Go dependencies: `go mod tidy`
- Format code: `go fmt ./...`
- Run all tests: `go test -v ./...`
- Run tests for specific package: `go test -v ./package`
- Build application: `go build -o ycp`
- Run in development mode (prints to console): `./ycp -dev`
- Run in normal mode (logs to file): `./ycp`

## Code Style Guidelines
- Go 1.25 idioms required (use `CutPrefix`, `SplitSeq` etc. over older patterns)
- Use `go fmt` for formatting (run `go fmt ./...` before committing)
- Group imports: standard library, then third-party, then local packages
- Prefer explicit error handling: check errors, don't use `_` when action is needed
- Use meaningful, descriptive names for variables and functions
- Functions should do one thing well and be reasonably sized (<50 lines ideal)
- Comment only when necessary (complex logic, non-obvious behavior)
- Follow Go naming conventions: MixedCaps, no underscores for exported names
- Handle errors close to where they occur when possible
- **Use `context.Context` for cancellation** — all goroutines and Redis operations must respect context cancellation
- **Never use bare `http.Client{}`** — always set a `Timeout` field
- **Atomic Redis operations** — prefer returning values from INCR/SET over separate GET calls
- **No goroutine leaks** — all goroutines must have a cleanup path via ctx.Done()

## Concurrency Patterns
- Main consumes the comment stream itself (`run`); the processor is single-threaded and owns stats and the command limit
- ESC, SIGINT/SIGTERM and the time limit all cancel one context chain
- `youtube.Open` connects synchronously (3-second timeout) and then polls in a goroutine until ctx ends
- Mock comment goroutine checks ctx.Done() before sending to channel
- `ui.WatchQuit` returns a restore func that stops its goroutine and restores the terminal

## Testing Instructions
- Test files named *_test.go and colocated with source code
- Redis integration tests use alicebob/miniredis/v2 for mock server
- Aim for table-driven tests when testing multiple test cases
- Mock external dependencies (Redis, HTTP clients) in unit tests
- Clean up test artifacts (test log files) in test cleanup

## Project Structure
- main.go: Application entry point — wiring, source selection with mock fallback, run loop
- processor/: Comment processing, run statistics, command limit
- youtube/: YouTube live chat source (`Open`)
- mock/: Mock comment source (`Open`)
- config/: Configuration loading and validation (custom .env parser, not godotenv)
- redis/: Redis client wrapper with 5s timeout on all operations
- ui/: Console display functions (home screen, final screen, clear console) and the ESC key watcher (`quit_*.go`, per platform)

## YouTube Integration Notes
- When STREAM_URL is empty: Uses built-in mock comment stream for testing
- When STREAM_URL is set and YOUTUBE_API_KEY provided: Uses YouTube Data API v3 for real stream
- Supported URL formats:
  - `https://www.youtube.com/watch?v=VIDEO_ID`
  - `https://youtu.be/VIDEO_ID`
  - `https://www.youtube.com/live/VIDEO_ID`
  - Just the `VIDEO_ID`
- Fallback to mock on any API error, timeout, or configuration issue
- Video ID extraction uses `url.Parse` and handles various URL formats
- The API key is sent in the `X-goog-api-key` header, never in the URL
- The first chat page (history) is skipped; permanent API errors end the stream
- HTTP client has 30s timeout for YouTube API calls

## Configuration
- Loaded from `.env` file using a custom parser in `config/config.go` (not joho/godotenv)
- All configuration variables have sensible defaults
- Config validation: TotalLimit, TimeLimit, RedisCount > 0; RedisDB >= 0; numbers must parse; FinalComment required
- StreamURL: YouTube stream URL or video ID (empty = mock mode)
- YouTubeAPIKey: YouTube Data API v3 key (required for real stream integration)

## Security
- `.env` is gitignored — real API keys and secrets go there
- `example.env` is a public template — **NEVER** put real secrets (API keys, passwords) in it
- Before committing, verify no secrets leaked into staged files with `git diff --cached`