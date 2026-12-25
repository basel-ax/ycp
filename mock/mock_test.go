package mock

import (
	"context"
	"testing"

	"github.com/basel-ax/ycp/config"
)

func TestOpen_FinalCommentComesLast(t *testing.T) {
	cfg, err := config.LoadConfig("../example.env")
	if err != nil {
		t.Fatal(err)
	}
	interval = 0

	var got []string
	for c := range Open(context.Background()) {
		got = append(got, c)
	}
	for i, c := range got {
		if (c == cfg.FinalComment) != (i == len(got)-1) {
			t.Errorf("final comment must be last and only last, position %d: %q", i, c)
		}
	}
}
