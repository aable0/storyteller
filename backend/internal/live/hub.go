// Package live sends live updates to open browser tabs with Server-Sent
// Events (SSE).
//
// An event only says *what* changed in which story (Event has no other
// fields), never any text. The page that receives it refetches the story
// through the normal API, so blind mode is still enforced in one place.
//
// The Hub lives in memory, so it only reaches tabs connected to this
// server process. That's enough for one server (see docs/decisions.md).
package live

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"
)

// Event kinds: what happened to the story.
const (
	TurnWritten   = "turn_written"
	TurnSkipped   = "turn_skipped"
	MemberJoined  = "member_joined"
	MemberRemoved = "member_removed"
	EditRequested = "edit_requested"
	EditApplied   = "edit_applied"
	EditRejected  = "edit_rejected"
	EditWithdrawn = "edit_withdrawn"
	StoryFinished = "story_finished"
)

// Event is everything a tab is told. Keep it free of story text: the
// type itself is the guarantee that nothing hidden can leak.
type Event struct {
	StoryID int64  `json:"storyId"`
	Kind    string `json:"kind"`
}

// DefaultHeartbeat is how often an idle stream gets a comment line. It
// keeps proxies from closing a quiet connection, and it's how a closed
// tab is noticed: writing to it fails.
const DefaultHeartbeat = 25 * time.Second

// bufferSize is how many events can wait for one slow stream. Every
// event only means "refetch", so if the buffer is full a refetch is
// already on its way and dropping the event loses nothing.
const bufferSize = 16

// Hub knows which streams are open for which user and passes events to
// them. It's safe to use from many goroutines.
type Hub struct {
	// Heartbeat is the time between keep-alive comments. Set it before
	// serving any stream (tests make it short).
	Heartbeat time.Duration

	mu   sync.Mutex
	subs map[int64]map[chan Event]struct{}
}

// NewHub returns an empty hub with the default heartbeat.
func NewHub() *Hub {
	return &Hub{Heartbeat: DefaultHeartbeat, subs: map[int64]map[chan Event]struct{}{}}
}

// Subscribe opens a stream of events for one user. Call the returned
// function to close it; after that, nothing more is sent on the channel.
func (h *Hub) Subscribe(userID int64) (<-chan Event, func()) {
	ch := make(chan Event, bufferSize)
	h.mu.Lock()
	if h.subs[userID] == nil {
		h.subs[userID] = map[chan Event]struct{}{}
	}
	h.subs[userID][ch] = struct{}{}
	h.mu.Unlock()

	var once sync.Once
	return ch, func() {
		once.Do(func() {
			h.mu.Lock()
			delete(h.subs[userID], ch)
			if len(h.subs[userID]) == 0 {
				delete(h.subs, userID)
			}
			h.mu.Unlock()
		})
	}
}

// Publish sends ev to every open stream of the given users. A user listed
// twice gets it once. It never blocks: a stream whose buffer is full
// misses the event (see bufferSize).
func (h *Hub) Publish(ev Event, userIDs ...int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	seen := map[int64]bool{}
	for _, id := range userIDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		for ch := range h.subs[id] {
			select {
			case ch <- ev:
			default:
			}
		}
	}
}

// Streams returns how many streams the user has open (for tests and
// debugging).
func (h *Hub) Streams(userID int64) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.subs[userID])
}

// Serve writes one user's events to w in the SSE format until writing
// fails, which means the client went away. It's meant for fasthttp's
// SetBodyStreamWriter.
func (h *Hub) Serve(w *bufio.Writer, userID int64) {
	// fasthttp runs a stream writer in its own goroutine, after the
	// handler has returned, so Fiber's recover middleware doesn't cover
	// it: without this, a panic here would stop the whole server.
	defer func() {
		if r := recover(); r != nil {
			log.Printf("live: stream for user %d: panic: %v", userID, r)
		}
	}()

	events, unsubscribe := h.Subscribe(userID)
	defer unsubscribe()

	// Send something at once: it makes fasthttp send the headers, so the
	// browser knows the stream is open. "retry" is how long the browser
	// waits before reconnecting after a dropped connection.
	if !write(w, "retry: 5000\n: connected\n\n") {
		return
	}

	ticker := time.NewTicker(h.Heartbeat)
	defer ticker.Stop()
	for {
		select {
		case ev := <-events:
			data, err := json.Marshal(ev)
			if err != nil {
				log.Printf("live: encode event: %v", err)
				return
			}
			if !write(w, fmt.Sprintf("data: %s\n\n", data)) {
				return
			}
		case <-ticker.C:
			if !write(w, ": ping\n\n") {
				return
			}
		}
	}
}

// write sends s and flushes it, so it leaves at once instead of waiting
// in the buffer. It reports false if the client is gone.
func write(w *bufio.Writer, s string) bool {
	if _, err := w.WriteString(s); err != nil {
		return false
	}
	return w.Flush() == nil
}
