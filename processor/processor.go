// Package processor turns chat comments into letter hits and tracks the run.
package processor

import (
	"context"
	"fmt"
	"log"
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/basel-ax/ycp/config"
	"github.com/basel-ax/ycp/redis"
)

var motivatingMessages = []string{
	"Almost there!",
	"keep it up!",
	"So close!",
	"You are doing great!",
	"Do not stop!",
	"Just a little more!",
	"Nice work, keep going!",
	"You are getting closer!",
	"Hang in there!",
	"Great job, do not give up!",
}

// Stats is what happened during a run.
type Stats struct {
	CommentsRead int
	LettersTyped int
	CommandsSent int
	Triggered    []string
}

// Processor handles comments and owns the run's statistics and command limit.
type Processor struct {
	finalComment string
	threshold    int
	limit        int
	counter      *redis.RedisClient
	comments     *log.Logger
	stats        Stats
}

// New creates a Processor that records every comment to comments.
func New(cfg *config.Config, counter *redis.RedisClient, comments *log.Logger) *Processor {
	return &Processor{
		finalComment: cfg.FinalComment,
		threshold:    cfg.RedisCount,
		limit:        cfg.TotalLimit,
		counter:      counter,
		comments:     comments,
	}
}

// Stats returns a copy of the statistics so far.
func (p *Processor) Stats() Stats {
	stats := p.stats
	stats.Triggered = slices.Clone(stats.Triggered)
	return stats
}

// Process handles one comment. done is true once the final comment has been
// seen or the command limit has been reached.
func (p *Processor) Process(ctx context.Context, comment string) (done bool) {
	p.comments.Println(comment)

	if p.finalComment != "" && strings.Contains(comment, p.finalComment) {
		log.Println("[EVENT] FINAL_COMMENT detected")
		return true
	}
	p.stats.CommentsRead++

	previous := rune(-1)
	for _, r := range comment {
		if r == previous && strings.ContainsRune(p.finalComment, r) {
			p.hit(ctx, string(r))
			if p.stats.CommandsSent >= p.limit {
				return true
			}
		}
		previous = r
	}
	return false
}

// hit counts one doubled letter. A triggered letter raises the command limit.
func (p *Processor) hit(ctx context.Context, letter string) {
	count, triggered, err := p.counter.Hit(ctx, letter, p.threshold)
	if err != nil {
		if ctx.Err() == nil { // not just the run stopping
			log.Printf("Error counting %s: %v", letter, err)
			fmt.Printf("Redis error, %q was not counted\n", letter)
		}
		return
	}
	p.stats.LettersTyped++
	p.stats.CommandsSent++

	if triggered {
		p.limit++
		p.stats.Triggered = append(p.stats.Triggered, letter)
		fmt.Println(letter)
		return
	}
	msg := motivatingMessages[rand.IntN(len(motivatingMessages))]
	fmt.Printf("%s (%d/%d)\n", msg, count, p.threshold)
}
