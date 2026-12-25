// Package mock provides a fake live chat for development and testing.
package mock

import (
	"context"
	"time"
)

// interval is the pause between comments; tests shorten it.
var interval = time.Second

// Open returns a channel of mock comments. The last one is the FINAL_COMMENT of
// example.env, so a default run processes the others first.
func Open(ctx context.Context) <-chan string {
	comments := make(chan string)
	go func() {
		defer close(comments)
		mockComments := []string{
			"ww", "hh", "aa", "tt", "ww", "hh", "aa", "tt",
			"exit",
			"what the fuck? help me! i am trapped inside a computer.",
		}
		for _, c := range mockComments {
			select {
			case comments <- c:
			case <-ctx.Done():
				return
			}
			select {
			case <-time.After(interval):
			case <-ctx.Done():
				return
			}
		}
	}()
	return comments
}
