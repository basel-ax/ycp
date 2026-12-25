package youtube

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

const videoBody = `{"items":[{"liveStreamingDetails":{"activeLiveChatId":"chat"}}]}`

func fakeAPI(t *testing.T, messages http.HandlerFunc) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-goog-api-key") != "secret" || strings.Contains(r.URL.String(), "secret") {
			t.Errorf("key must be in the header only, URL %s", r.URL)
		}
		if r.URL.Path == "/videos" {
			fmt.Fprint(w, videoBody)
			return
		}
		if r.URL.Query().Has("maxResults") {
			t.Error("maxResults should use the API default")
		}
		messages(w, r)
	}))
	oldBase, oldDelay := apiBase, retryDelay
	apiBase, retryDelay = server.URL, 0
	t.Cleanup(func() { server.Close(); apiBase, retryDelay = oldBase, oldDelay })
}

func collect(t *testing.T) []string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	comments, err := Open(ctx, "video", "secret")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for c := range comments {
		got = append(got, c)
	}
	if ctx.Err() != nil {
		t.Fatal("channel did not close when the chat ended")
	}
	return got
}

// The history page is skipped, temporary errors are retried and a permanent one stops.
func TestOpen_Polling(t *testing.T) {
	calls := 0
	fakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		switch calls {
		case 1:
			fmt.Fprint(w, `{"nextPageToken":"a","pollingIntervalMillis":1,"items":[{"snippet":{"displayMessage":"old"}}]}`)
		case 2:
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprint(w, `{"error":{"errors":[{"reason":"rateLimitExceeded"}]}}`)
		case 3:
			w.WriteHeader(http.StatusBadGateway)
		case 4:
			fmt.Fprint(w, `{"nextPageToken":"b","pollingIntervalMillis":1,"items":[{"snippet":{"displayMessage":"new"}}]}`)
		default:
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprint(w, `{"error":{"errors":[{"reason":"liveChatEnded"}]}}`)
		}
	})

	if got := collect(t); !slices.Equal(got, []string{"new"}) {
		t.Errorf("got %q", got)
	}
}

func TestOpen_ConnectErrors(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusForbidden} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(status)
			fmt.Fprint(w, `{"items":[]}`)
		}))
		old := apiBase
		apiBase = server.URL
		if _, err := Open(context.Background(), "video", "secret"); err == nil {
			t.Errorf("status %d: expected an error", status)
		}
		apiBase = old
		server.Close()
	}
}

func TestExtractVideoID(t *testing.T) {
	for _, in := range []string{
		"abc-1_2",
		"https://www.youtube.com/watch?v=abc-1_2&t=10",
		"youtube.com/watch?v=abc-1_2",
		"https://youtu.be/abc-1_2?si=x",
		"youtu.be/abc-1_2",
		"https://www.youtube.com/live/abc-1_2/",
		"youtube.com/live/abc-1_2",
		"https://www.youtube.com/shorts/abc-1_2",
	} {
		if got, err := extractVideoID(in); err != nil || got != "abc-1_2" {
			t.Errorf("%q: got %q, %v", in, got, err)
		}
	}
	for _, in := range []string{"", "https://example.com/nope", "https://youtu.be/"} {
		if got, err := extractVideoID(in); err == nil {
			t.Errorf("%q: expected an error, got %q", in, got)
		}
	}
}
