package handlers_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"storyteller/internal/testdb"

	"github.com/gofiber/fiber/v2"
)

func TestShareStory(t *testing.T) {
	testdb.Setup(t)
	app := newTestApp()
	host, friend, stranger := newPlayer(t), newPlayer(t), newPlayer(t)
	story := createStory(t, app, host, `"limitType":"word"`)
	send(t, app, "POST", "/api/invites/"+story.InviteToken+"/join", "", friend.cookie)
	writeTurn(t, app, host, story.ID, 1, "Dragons")
	sharePath := storyPath(story.ID, "/share")

	wantError(t, send(t, app, "POST", sharePath, "", host.cookie), fiber.StatusConflict, "story_not_finished")
	if r := send(t, app, "POST", storyPath(story.ID, "/end"), "", host.cookie); r.status != fiber.StatusOK {
		t.Fatalf("end: %d %s", r.status, r.body)
	}
	wantError(t, send(t, app, "POST", sharePath, "", stranger.cookie), fiber.StatusNotFound, "story_not_found")

	// Any member can share; the host sharing afterwards gets the same link.
	shareToken := func(p player) string {
		t.Helper()
		r := send(t, app, "POST", sharePath, "", p.cookie)
		var v struct {
			ShareToken string `json:"shareToken"`
		}
		if r.status != fiber.StatusOK || json.Unmarshal([]byte(r.body), &v) != nil || len(v.ShareToken) != 22 {
			t.Fatalf("share: got %d %s, want a 22-character shareToken", r.status, r.body)
		}
		return v.ShareToken
	}
	token := shareToken(friend)
	if again := shareToken(host); again != token {
		t.Errorf("host shares after the friend: got %q, want the same token %q", again, token)
	}
	if token == story.InviteToken {
		t.Error("the share token must not be the invite token")
	}

	// Members see the link on the story.
	r := send(t, app, "GET", storyPath(story.ID, ""), "", friend.cookie)
	if !strings.Contains(r.body, `"shareToken":"`+token+`"`) {
		t.Errorf("member's story: want shareToken %q in %s", token, r.body)
	}

	// The public endpoint needs no login, and shows only what's needed
	// to read the story.
	r = send(t, app, "GET", "/api/shared/"+token, "", "")
	if r.status != fiber.StatusOK {
		t.Fatalf("public read: got %d %s", r.status, r.body)
	}
	var v struct {
		Story struct {
			Title         string                      `json:"title"`
			Members       []struct{ Username string } `json:"members"`
			Contributions []struct {
				Author struct{ Username string } `json:"author"`
				Text   string                    `json:"text"`
			} `json:"contributions"`
		} `json:"story"`
	}
	if err := json.Unmarshal([]byte(r.body), &v); err != nil {
		t.Fatal(err)
	}
	if v.Story.Title != "Dragons" || len(v.Story.Members) != 2 || len(v.Story.Contributions) != 1 ||
		v.Story.Contributions[0].Text != "Dragons" || v.Story.Contributions[0].Author.Username != host.Username {
		t.Errorf("public story: %s", r.body)
	}
	for _, leak := range []string{`"id"`, "inviteToken", "shareToken", "email", "currentTurn"} {
		if strings.Contains(r.body, leak) {
			t.Errorf("public story contains %s: %s", leak, r.body)
		}
	}

	wantError(t, send(t, app, "GET", "/api/shared/"+testdb.UniqueName("nope"), "", ""),
		fiber.StatusNotFound, "share_not_found")
	// The invite token is not a read link.
	wantError(t, send(t, app, "GET", "/api/shared/"+story.InviteToken, "", ""),
		fiber.StatusNotFound, "share_not_found")
}

// A removed member's turns keep their name on the public page, byline
// included.
func TestSharedStoryNamesRemovedAuthors(t *testing.T) {
	testdb.Setup(t)
	app := newTestApp()
	host, friend := newPlayer(t), newPlayer(t)
	story := createStory(t, app, host, `"limitType":"word"`)
	send(t, app, "POST", "/api/invites/"+story.InviteToken+"/join", "", friend.cookie)
	writeTurn(t, app, host, story.ID, 1, "Once")
	writeTurn(t, app, friend, story.ID, 2, "upon")
	send(t, app, "POST", storyPath(story.ID, fmt.Sprintf("/members/%d/remove", friend.ID)), `{"block":false}`, host.cookie)
	send(t, app, "POST", storyPath(story.ID, "/end"), "", host.cookie)
	r := send(t, app, "POST", storyPath(story.ID, "/share"), "", host.cookie)
	var shared struct {
		ShareToken string `json:"shareToken"`
	}
	if err := json.Unmarshal([]byte(r.body), &shared); err != nil {
		t.Fatal(err)
	}

	r = send(t, app, "GET", "/api/shared/"+shared.ShareToken, "", "")
	var v struct {
		Story struct {
			Members       []struct{ Username string } `json:"members"`
			Authors       []struct{ Username string } `json:"authors"`
			Contributions []struct {
				Author struct{ Username string } `json:"author"`
			} `json:"contributions"`
		} `json:"story"`
	}
	if err := json.Unmarshal([]byte(r.body), &v); err != nil {
		t.Fatal(err)
	}
	if len(v.Story.Members) != 1 || len(v.Story.Authors) != 2 ||
		v.Story.Authors[0].Username != host.Username || v.Story.Authors[1].Username != friend.Username ||
		len(v.Story.Contributions) != 2 || v.Story.Contributions[1].Author.Username != friend.Username {
		t.Errorf("public story: %s", r.body)
	}
}
