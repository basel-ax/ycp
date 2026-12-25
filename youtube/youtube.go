// Package youtube reads the live chat of a YouTube stream.
package youtube

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const connectTimeout = 3 * time.Second

// Variables so tests can use a local server and short waits.
var (
	apiBase    = "https://www.googleapis.com/youtube/v3"
	retryDelay = 10 * time.Second
)

type client struct {
	http   *http.Client
	apiKey string
}

// apiError is a non-200 answer from the API.
type apiError struct {
	status int
	reason string
}

func (e apiError) Error() string {
	return fmt.Sprintf("YouTube API status %d %s", e.status, e.reason)
}

// permanent reports whether repeating the request cannot help.
func (e apiError) permanent() bool {
	return e.status >= 400 && e.status < 500 &&
		e.status != http.StatusTooManyRequests && e.reason != "rateLimitExceeded"
}

// Open connects to the live chat of streamURL (a URL or video ID) and returns
// the messages posted from now on. It fails if the chat cannot be found within
// 3 seconds. The channel closes when ctx is cancelled or the chat is over.
func Open(ctx context.Context, streamURL, apiKey string) (<-chan string, error) {
	videoID, err := extractVideoID(streamURL)
	if err != nil {
		return nil, err
	}
	c := &client{http: &http.Client{Timeout: 30 * time.Second}, apiKey: apiKey}

	connectCtx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	chatID, err := c.liveChatID(connectCtx, videoID)
	if err != nil {
		return nil, err
	}

	comments := make(chan string)
	go c.poll(ctx, chatID, comments)
	return comments, nil
}

func extractVideoID(streamURL string) (string, error) {
	raw := streamURL
	// A bare video ID has none of these; anything else is a link without a scheme.
	if !strings.Contains(raw, "://") && strings.ContainsAny(raw, "./?") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("failed to parse URL: %w", err)
	}

	var id string
	switch {
	case u.Scheme == "" && u.Host == "":
		id = u.Path
	case u.Host == "youtu.be":
		id = strings.Trim(u.Path, "/")
	case u.Query().Get("v") != "":
		id = u.Query().Get("v")
	default:
		for _, prefix := range []string{"/live/", "/shorts/"} {
			if after, ok := strings.CutPrefix(u.Path, prefix); ok {
				id = strings.Trim(after, "/")
			}
		}
	}
	if id == "" {
		return "", fmt.Errorf("unable to extract video ID from URL: %s", streamURL)
	}
	return id, nil
}

func (c *client) liveChatID(ctx context.Context, videoID string) (string, error) {
	var result struct {
		Items []struct {
			LiveStreamingDetails struct {
				ActiveLiveChatID string `json:"activeLiveChatId"`
			} `json:"liveStreamingDetails"`
		} `json:"items"`
	}
	query := url.Values{"part": {"liveStreamingDetails"}, "id": {videoID}}
	if err := c.getJSON(ctx, "/videos", query, &result); err != nil {
		return "", fmt.Errorf("get video details: %w", err)
	}
	if len(result.Items) == 0 || result.Items[0].LiveStreamingDetails.ActiveLiveChatID == "" {
		return "", fmt.Errorf("no active live chat for video %s", videoID)
	}
	return result.Items[0].LiveStreamingDetails.ActiveLiveChatID, nil
}

type chatPage struct {
	Items []struct {
		Snippet struct {
			DisplayMessage string `json:"displayMessage"`
		} `json:"snippet"`
	} `json:"items"`
	NextPageToken         string `json:"nextPageToken"`
	PollingIntervalMillis int64  `json:"pollingIntervalMillis"`
	OfflineAt             string `json:"offlineAt"`
}

func (c *client) poll(ctx context.Context, chatID string, comments chan<- string) {
	defer close(comments)

	query := url.Values{"part": {"snippet"}, "liveChatId": {chatID}}
	// The first page is chat history, already counted if the app was restarted.
	history := true
	for ctx.Err() == nil {
		var page chatPage
		if err := c.getJSON(ctx, "/liveChat/messages", query, &page); err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("YouTube API: error fetching messages: %v", err)
			var apiErr apiError
			if errors.As(err, &apiErr) && apiErr.permanent() {
				fmt.Println("YouTube chat stopped:", apiErr)
				return
			}
			if !wait(ctx, retryDelay) {
				return
			}
			continue
		}

		if !history && !send(ctx, page, comments) {
			return
		}
		history = false

		if page.OfflineAt != "" {
			fmt.Println("YouTube stream went offline.")
			return
		}
		query.Set("pageToken", page.NextPageToken)

		interval := 2 * time.Second
		if page.PollingIntervalMillis > 0 {
			interval = time.Duration(page.PollingIntervalMillis) * time.Millisecond
		}
		if !wait(ctx, interval+500*time.Millisecond) {
			return
		}
	}
}

// send forwards the page's messages. It returns false if ctx was cancelled.
func send(ctx context.Context, page chatPage, comments chan<- string) bool {
	for _, item := range page.Items {
		if item.Snippet.DisplayMessage == "" {
			continue
		}
		select {
		case comments <- item.Snippet.DisplayMessage:
		case <-ctx.Done():
			return false
		}
	}
	return true
}

// wait pauses for d. It returns false if ctx was cancelled first.
func wait(ctx context.Context, d time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}

// getJSON sends the key in a header so it never appears in URLs or error messages.
func (c *client) getJSON(ctx context.Context, path string, query url.Values, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiBase+path+"?"+query.Encode(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("X-goog-api-key", c.apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode != http.StatusOK {
		var failure struct {
			Error struct {
				Errors []struct {
					Reason string `json:"reason"`
				} `json:"errors"`
			} `json:"error"`
		}
		apiErr := apiError{status: resp.StatusCode}
		// The body may not be JSON (proxy error pages); the status is enough then.
		if json.Unmarshal(body, &failure) == nil && len(failure.Error.Errors) > 0 {
			apiErr.reason = failure.Error.Errors[0].Reason
		}
		return apiErr
	}
	return json.Unmarshal(body, out)
}
