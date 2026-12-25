---
title: "Live chat mode skips history and treats finding the chat as connected, not the first message"
author: Mpak59rus
date: 2026-12-25
branch: main
cost: { minutes: 10, tokens: 176934 }
id: l-e83d6b4b
scope: repo
status: active
src: agent
touches:
  - youtube/youtube.go
  - youtube/youtube_test.go
  - main.go
  - main_test.go
  - processor/processor.go
  - processor/processor_test.go
  - redis/redis.go
  - mock/mock.go
---

## Decided
- `youtube.Open` in `youtube/youtube.go` counts as connected once the live chat ID is found. Waiting for a first message sent quiet chats to mock comments, and the old handoff cancelled the stream right after that message.
- The first page from `liveChat/messages` is dropped, because it is chat history and a restart would count it into Redis again.
- The API key goes in the `X-goog-api-key` header, because network errors print the URL into logs.
## Watch out
- Live mode was tested only against a local fake server, never a real stream.
