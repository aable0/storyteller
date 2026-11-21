package live

import (
	"bufio"
	"io"
	"strings"
	"testing"
	"time"
)

// receive waits briefly for one event.
func receive(t *testing.T, ch <-chan Event) Event {
	t.Helper()
	select {
	case ev := <-ch:
		return ev
	case <-time.After(time.Second):
		t.Fatal("no event arrived")
		return Event{}
	}
}

// nothing checks that no event is waiting.
func nothing(t *testing.T, ch <-chan Event) {
	t.Helper()
	select {
	case ev := <-ch:
		t.Fatalf("unexpected event %+v", ev)
	default:
	}
}

func TestPublishReachesOnlyTheGivenUsers(t *testing.T) {
	h := NewHub()
	alice, closeAlice := h.Subscribe(1)
	defer closeAlice()
	aliceTab2, closeAliceTab2 := h.Subscribe(1)
	defer closeAliceTab2()
	bob, closeBob := h.Subscribe(2)
	defer closeBob()
	cem, closeCem := h.Subscribe(3)
	defer closeCem()

	ev := Event{StoryID: 7, Kind: TurnWritten}
	// Alice twice: she still gets it once per tab.
	h.Publish(ev, 1, 2, 1)

	if got := receive(t, alice); got != ev {
		t.Errorf("alice got %+v", got)
	}
	if got := receive(t, aliceTab2); got != ev {
		t.Errorf("alice's second tab got %+v", got)
	}
	if got := receive(t, bob); got != ev {
		t.Errorf("bob got %+v", got)
	}
	nothing(t, alice)
	nothing(t, cem)
}

func TestUnsubscribeStopsEvents(t *testing.T) {
	h := NewHub()
	ch, unsubscribe := h.Subscribe(1)
	unsubscribe()
	unsubscribe() // a second call is harmless
	h.Publish(Event{StoryID: 1, Kind: TurnSkipped}, 1)
	nothing(t, ch)
	if n := h.streams(1); n != 0 {
		t.Errorf("streams = %d, want 0", n)
	}
}

func TestPublishNeverBlocks(t *testing.T) {
	h := NewHub()
	ch, unsubscribe := h.Subscribe(1)
	defer unsubscribe()

	done := make(chan struct{})
	go func() {
		// Far more than the buffer holds, with nobody reading.
		for i := 0; i < bufferSize*4; i++ {
			h.Publish(Event{StoryID: int64(i), Kind: TurnWritten}, 1)
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Publish blocked on a full stream")
	}
	if len(ch) != bufferSize {
		t.Errorf("buffered %d events, want %d", len(ch), bufferSize)
	}
}

// serve runs Serve on a pipe and returns a reader for what it writes,
// plus a function that closes the reading end (the client going away)
// and waits for Serve to return. The heartbeat is made short, so Serve
// soon writes again and notices the closed pipe.
func serve(t *testing.T, h *Hub, userID int64) (*bufio.Reader, func()) {
	t.Helper()
	h.Heartbeat = 10 * time.Millisecond
	pr, pw := io.Pipe()
	done := make(chan struct{})
	go func() {
		h.Serve(bufio.NewWriter(pw), userID)
		close(done)
	}()
	return bufio.NewReader(pr), func() {
		t.Helper()
		if err := pr.Close(); err != nil {
			t.Fatalf("close pipe: %v", err)
		}
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("Serve didn't return after the client went away")
		}
	}
}

// readBlock reads one SSE block (lines up to the empty line), skipping
// heartbeats.
func readBlock(t *testing.T, r *bufio.Reader) string {
	t.Helper()
	for {
		if block := readAny(t, r); block != ": ping\n" {
			return block
		}
	}
}

// readAny reads one SSE block, heartbeats included.
func readAny(t *testing.T, r *bufio.Reader) string {
	t.Helper()
	var b strings.Builder
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			t.Fatalf("read stream: %v", err)
		}
		if line == "\n" {
			return b.String()
		}
		b.WriteString(line)
	}
}

func TestServeWritesEvents(t *testing.T) {
	h := NewHub()
	r, stop := serve(t, h, 5)

	if got, want := readBlock(t, r), "retry: 5000\n: connected\n"; got != want {
		t.Errorf("first block = %q, want %q", got, want)
	}
	h.Publish(Event{StoryID: 42, Kind: EditApplied}, 5)
	if got, want := readBlock(t, r), `data: {"storyId":42,"kind":"edit_applied"}`+"\n"; got != want {
		t.Errorf("event block = %q, want %q", got, want)
	}

	stop()
	if n := h.streams(5); n != 0 {
		t.Errorf("streams = %d after the client left, want 0", n)
	}
}

func TestServeSendsHeartbeats(t *testing.T) {
	h := NewHub()
	r, stop := serve(t, h, 5)
	defer stop()

	readBlock(t, r) // connected
	if got, want := readAny(t, r), ": ping\n"; got != want {
		t.Errorf("heartbeat = %q, want %q", got, want)
	}
}

func TestServeNoticesAClosedClientWithoutEvents(t *testing.T) {
	h := NewHub()
	r, stop := serve(t, h, 5)
	readBlock(t, r)
	// No events: the heartbeat's failed write is what ends Serve.
	stop()
	if n := h.streams(5); n != 0 {
		t.Errorf("streams = %d after the client left, want 0", n)
	}
}
