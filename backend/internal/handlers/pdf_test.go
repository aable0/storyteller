package handlers_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"storyteller/internal/testdb"

	"github.com/gofiber/fiber/v2"
)

// download is a GET that keeps the response headers, which send doesn't.
type download struct {
	status int
	header http.Header
	body   []byte
}

func get(t *testing.T, app *fiber.App, path, cookie string) download {
	t.Helper()
	req := httptest.NewRequest("GET", path, nil)
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: "jwt", Value: cookie})
	}
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return download{resp.StatusCode, resp.Header, body}
}

// wantPDF checks that d is a PDF download.
func wantPDF(t *testing.T, what string, d download) {
	t.Helper()
	if d.status != fiber.StatusOK {
		t.Fatalf("%s: got %d %s, want 200", what, d.status, d.body)
	}
	if ct := d.header.Get("Content-Type"); ct != "application/pdf" {
		t.Errorf("%s: Content-Type %q, want application/pdf", what, ct)
	}
	if cd := d.header.Get("Content-Disposition"); !strings.HasPrefix(cd, "attachment;") {
		t.Errorf("%s: Content-Disposition %q, want an attachment", what, cd)
	}
	if !bytes.HasPrefix(d.body, []byte("%PDF-")) {
		t.Errorf("%s: body doesn't start with %%PDF-", what)
	}
}

func wantDownloadError(t *testing.T, what string, d download, status int, code string) {
	t.Helper()
	if d.status != status || !strings.Contains(string(d.body), `"code":"`+code+`"`) {
		t.Errorf("%s: got %d %s, want %d %s", what, d.status, d.body, status, code)
	}
}

func endStory(t *testing.T, app *fiber.App, host player, id int64) {
	t.Helper()
	if r := send(t, app, "POST", storyPath(id, "/end"), "", host.cookie); r.status != fiber.StatusOK {
		t.Fatalf("end: %d %s", r.status, r.body)
	}
}

func TestStoryPDF(t *testing.T) {
	testdb.Setup(t)
	app := newTestApp()
	host, friend, removed, stranger := newPlayer(t), newPlayer(t), newPlayer(t), newPlayer(t)
	story := createStory(t, app, host, `"limitType":"sentence"`)
	send(t, app, "POST", "/api/invites/"+story.InviteToken+"/join", "", friend.cookie)
	send(t, app, "POST", "/api/invites/"+story.InviteToken+"/join", "", removed.cookie)
	writeTurn(t, app, host, story.ID, 1, "Ejderha çay demledi.")
	pdfPath := storyPath(story.ID, "/pdf")

	// Not yet: an active story has no PDF.
	wantDownloadError(t, "active story", get(t, app, pdfPath, host.cookie), fiber.StatusConflict, "story_not_finished")

	r := send(t, app, "POST", storyPath(story.ID, fmt.Sprintf("/members/%d/remove", removed.ID)), `{"block":false}`, host.cookie)
	if r.status != fiber.StatusOK {
		t.Fatalf("remove: %d %s", r.status, r.body)
	}
	endStory(t, app, host, story.ID)

	for _, p := range []player{host, friend} {
		d := get(t, app, pdfPath, p.cookie)
		wantPDF(t, "member "+p.Username, d)
		if cc := d.header.Get("Cache-Control"); cc != "private, no-store" {
			t.Errorf("Cache-Control %q, want private, no-store", cc)
		}
	}
	wantDownloadError(t, "removed member", get(t, app, pdfPath, removed.cookie), fiber.StatusNotFound, "story_not_found")
	wantDownloadError(t, "stranger", get(t, app, pdfPath, stranger.cookie), fiber.StatusNotFound, "story_not_found")
	wantDownloadError(t, "no such story", get(t, app, "/api/stories/999999999/pdf", host.cookie), fiber.StatusNotFound, "story_not_found")
	wantDownloadError(t, "bad id", get(t, app, "/api/stories/abc/pdf", host.cookie), fiber.StatusNotFound, "story_not_found")
	wantDownloadError(t, "logged out", get(t, app, pdfPath, ""), fiber.StatusUnauthorized, "unauthenticated")
}

// An active blind story never becomes a PDF, for anyone: the PDF has the
// whole text, and most of it is hidden until the end.
func TestActiveBlindStoryHasNoPDF(t *testing.T) {
	testdb.Setup(t)
	app := newTestApp()
	host, bob := newPlayer(t), newPlayer(t)
	story := createStory(t, app, host, `"limitType":"chars","limitChars":100,"visibility":"blind","blindWindow":1`)
	send(t, app, "POST", "/api/invites/"+story.InviteToken+"/join", "", bob.cookie)
	writeTurn(t, app, host, story.ID, 1, "Hidden first part.")
	writeTurn(t, app, bob, story.ID, 2, "Visible second part.")
	for _, p := range []player{host, bob} {
		d := get(t, app, storyPath(story.ID, "/pdf"), p.cookie)
		wantDownloadError(t, "blind, as "+p.Username, d, fiber.StatusConflict, "story_not_finished")
		if bytes.Contains(d.body, []byte("Hidden")) {
			t.Errorf("as %s: the answer contains hidden text: %s", p.Username, d.body)
		}
	}
	// Once it's finished, the whole story is in the book.
	endStory(t, app, host, story.ID)
	wantPDF(t, "finished blind story", get(t, app, storyPath(story.ID, "/pdf"), bob.cookie))
}

func TestSharedStoryPDF(t *testing.T) {
	testdb.Setup(t)
	app := newTestApp()
	host := newPlayer(t)
	r := send(t, app, "POST", "/api/stories",
		`{"title":"Çay/Şöleni 🐉","limitType":"word"}`, host.cookie)
	if r.status != fiber.StatusCreated {
		t.Fatalf("create: %d %s", r.status, r.body)
	}
	story := decodeStory(t, r.body)
	writeTurn(t, app, host, story.ID, 1, "Merhaba")
	endStory(t, app, host, story.ID)
	r = send(t, app, "POST", storyPath(story.ID, "/share"), "", host.cookie)
	var shared struct {
		ShareToken string `json:"shareToken"`
	}
	if err := json.Unmarshal([]byte(r.body), &shared); err != nil || shared.ShareToken == "" {
		t.Fatalf("share: %d %s", r.status, r.body)
	}

	// No login needed.
	d := get(t, app, "/api/shared/"+shared.ShareToken+"/pdf", "")
	wantPDF(t, "shared", d)
	// The file name: the title in UTF-8 for browsers, a plain ASCII
	// spelling for old clients, and no slash in either.
	want := `attachment; filename="Cay-Soleni.pdf"; filename*=UTF-8''%C3%87ay-%C5%9E%C3%B6leni%20%F0%9F%90%89.pdf`
	if got := d.header.Get("Content-Disposition"); got != want {
		t.Errorf("Content-Disposition:\n got %s\nwant %s", got, want)
	}

	wantDownloadError(t, "unknown token", get(t, app, "/api/shared/nope/pdf", ""), fiber.StatusNotFound, "share_not_found")
}
