package processor

import (
	"context"
	"io"
	"log"
	"slices"
	"strings"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/basel-ax/ycp/config"
	"github.com/basel-ax/ycp/redis"
)

const final = "what the fuck? help me! i am trapped inside a computer."

func newTestProcessor(t *testing.T, cfg config.Config) *Processor {
	t.Helper()
	server := miniredis.RunT(t)
	client, err := redis.NewRedisClient("localhost", server.Port(), "", 0)
	if err != nil {
		t.Fatalf("error creating Redis client: %v", err)
	}
	t.Cleanup(func() { client.Close() })
	return New(&cfg, client, log.New(io.Discard, "", 0))
}

func TestProcess(t *testing.T) {
	cfg := config.Config{FinalComment: final, RedisCount: 5, TotalLimit: 100}
	tests := []struct {
		comment      string
		wantDone     bool
		wantCommands int
		wantComments int
	}{
		{"??", false, 1, 1},
		{"!!", false, 1, 1},
		{"..", false, 1, 1},
		{"? ?", false, 0, 1},
		{"?!", false, 0, 1},
		{"???", false, 2, 1},
		{"?", false, 0, 1},
		{",,", false, 0, 1}, // not in FINAL_COMMENT
		{"What?? Great!! No..", false, 3, 1},
		{final, true, 0, 0},
	}
	for _, tc := range tests {
		t.Run(tc.comment, func(t *testing.T) {
			p := newTestProcessor(t, cfg)
			done := p.Process(context.Background(), tc.comment)
			s := p.Stats()
			if done != tc.wantDone || s.CommandsSent != tc.wantCommands ||
				s.LettersTyped != tc.wantCommands || s.CommentsRead != tc.wantComments {
				t.Errorf("done=%v stats=%+v", done, s)
			}
		})
	}
}

func TestProcess_TriggerCountsAndRaisesLimit(t *testing.T) {
	p := newTestProcessor(t, config.Config{FinalComment: "abc", RedisCount: 2, TotalLimit: 3})

	// aa(1) aa(2, trigger) bb(1): the comment keeps being scanned after a trigger.
	if p.Process(context.Background(), "aaabb") {
		t.Fatal("done too early: the trigger should raise the limit to 4")
	}
	if !p.Process(context.Background(), "cccc") {
		t.Fatal("expected done at the command limit")
	}
	s := p.Stats()
	if s.CommandsSent != 4 || !slices.Equal(s.Triggered, []string{"a"}) {
		t.Errorf("stats=%+v", s)
	}
}

func TestProcess_NonASCII(t *testing.T) {
	p := newTestProcessor(t, config.Config{FinalComment: "привет", RedisCount: 5, TotalLimit: 100})
	p.Process(context.Background(), "ппри")
	if s := p.Stats(); s.CommandsSent != 1 {
		t.Errorf("stats=%+v", s)
	}
}

func TestMotivatingMessages(t *testing.T) {
	if len(motivatingMessages) != 10 {
		t.Errorf("expected 10 motivating messages, got %d", len(motivatingMessages))
	}
	for i, msg := range motivatingMessages {
		if strings.TrimSpace(msg) == "" {
			t.Errorf("motivating message at index %d is empty", i)
		}
	}
}
