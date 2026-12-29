package mooted

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

const pollJSON = `{
	"messageId": 210,
	"channelId": 100,
	"question": "Which map next?",
	"answers": [
		{"id": 0, "text": "Harbour", "emoji": "⚓", "votes": 0, "voterIds": []},
		{"id": 1, "text": "Canyon", "emoji": "", "votes": 0, "voterIds": []}
	],
	"allowMultiple": false,
	"anonymous": false,
	"totalVoters": 0,
	"expiresAt": "2026-12-28T12:00:00.000Z",
	"ended": false
}`

func TestPollAnswerJSON(t *testing.T) {
	raw, err := json.Marshal(PollAnswer{Text: "Harbour", Emoji: "⚓"})
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, "answer with emoji", raw, `{"text":"Harbour","emoji":"⚓"}`)

	raw, err = json.Marshal(PollAnswer{Text: "Canyon"})
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, "plain string answer", raw, `"Canyon"`)

	raw, err = json.Marshal([]PollAnswer{{Text: "Harbour", Emoji: "⚓"}, {Text: "Canyon"}})
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, "mixed answers", raw, `[{"text":"Harbour","emoji":"⚓"},"Canyon"]`)

	var textAnswer PollAnswer
	if err := json.Unmarshal([]byte(`"Canyon"`), &textAnswer); err != nil {
		t.Fatalf("unmarshal string answer: %v", err)
	}
	if textAnswer.Text != "Canyon" || textAnswer.Emoji != "" {
		t.Errorf("text answer = %+v", textAnswer)
	}

	var objectAnswer PollAnswer
	if err := json.Unmarshal([]byte(`{"id":0,"text":"Harbour","emoji":"⚓","votes":2,"voterIds":[1,2]}`), &objectAnswer); err != nil {
		t.Fatalf("unmarshal object answer: %v", err)
	}
	if objectAnswer.ID != 0 || objectAnswer.Text != "Harbour" || objectAnswer.Emoji != "⚓" || objectAnswer.Votes != 2 || len(objectAnswer.VoterIDs) != 2 || objectAnswer.VoterIDs[1] != 2 {
		t.Errorf("object answer = %+v", objectAnswer)
	}

	var poll Poll
	if err := json.Unmarshal([]byte(`{"answers":[{"id":0,"text":"Secret","emoji":"","votes":1,"voterIds":null}]}`), &poll); err != nil {
		t.Fatalf("unmarshal anonymous poll: %v", err)
	}
	if len(poll.Answers) != 1 || poll.Answers[0].VoterIDs != nil {
		t.Errorf("anonymous answer = %+v", poll.Answers)
	}
}

func TestCreatePollOptionsJSON(t *testing.T) {
	raw, err := json.Marshal(CreatePollOptions{
		Question:      "Which map next?",
		Answers:       []PollAnswer{{Text: "Harbour", Emoji: "⚓"}, {Text: "Canyon"}},
		DurationHours: 24,
	})
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, "create poll options", raw, `{
		"question": "Which map next?",
		"answers": [{"text": "Harbour", "emoji": "⚓"}, "Canyon"],
		"durationHours": 24
	}`)

	raw, err = json.Marshal(CreatePollOptions{
		Question:      "Quick poll",
		Answers:       []PollAnswer{{Text: "Yes"}, {Text: "No"}},
		AllowMultiple: true,
		Anonymous:     true,
	})
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, "create poll flags", raw, `{
		"question": "Quick poll",
		"answers": ["Yes", "No"],
		"allowMultiple": true,
		"anonymous": true
	}`)
}

func TestPollEndpoints(t *testing.T) {
	endedJSON := `{"messageId":210,"channelId":100,"question":"Which map next?","answers":[{"id":0,"text":"Harbour","emoji":"⚓","votes":0,"voterIds":[]},{"id":1,"text":"Canyon","emoji":"","votes":0,"voterIds":[]}],"allowMultiple":false,"anonymous":false,"totalVoters":0,"expiresAt":"2026-12-28T12:00:00.000Z","ended":true}`
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		switch req.Method + " " + req.Path {
		case "POST /channels/100/polls":
			writeJSON(w, http.StatusCreated, pollJSON)
		case "GET /channels/100/polls/210":
			writeJSON(w, http.StatusOK, pollJSON)
		default:
			writeJSON(w, http.StatusOK, endedJSON)
		}
	})
	ctx := context.Background()

	poll, err := c.CreatePoll(ctx, 100, CreatePollOptions{
		Question:      "Which map next?",
		Answers:       []PollAnswer{{Text: "Harbour", Emoji: "⚓"}, {Text: "Canyon"}},
		DurationHours: 24,
	})
	if err != nil {
		t.Fatalf("CreatePoll: %v", err)
	}
	if poll.MessageID != 210 || poll.ChannelID != 100 || poll.Question != "Which map next?" || len(poll.Answers) != 2 || poll.AllowMultiple || poll.Anonymous || poll.TotalVoters != 0 || poll.ExpiresAt != "2026-12-28T12:00:00.000Z" || poll.Ended {
		t.Errorf("poll = %+v", poll)
	}
	if poll.Answers[0].ID != 0 || poll.Answers[0].Text != "Harbour" || poll.Answers[0].Emoji != "⚓" || poll.Answers[0].Votes != 0 || len(poll.Answers[0].VoterIDs) != 0 {
		t.Errorf("answer 0 = %+v", poll.Answers[0])
	}
	if poll.Answers[1].ID != 1 || poll.Answers[1].Text != "Canyon" || poll.Answers[1].Emoji != "" {
		t.Errorf("answer 1 = %+v", poll.Answers[1])
	}

	got, err := c.GetPoll(ctx, 100, 210)
	if err != nil {
		t.Fatalf("GetPoll: %v", err)
	}
	if got.MessageID != 210 || got.Question != "Which map next?" || len(got.Answers) != 2 {
		t.Errorf("got poll = %+v", got)
	}

	ended, err := c.EndPoll(ctx, 100, 210)
	if err != nil {
		t.Fatalf("EndPoll: %v", err)
	}
	if !ended.Ended || ended.MessageID != 210 {
		t.Errorf("ended poll = %+v", ended)
	}

	reqs := ts.Requests()
	if len(reqs) != 3 {
		t.Fatalf("requests = %d, want 3", len(reqs))
	}
	want := []string{
		"POST /channels/100/polls",
		"GET /channels/100/polls/210",
		"POST /channels/100/polls/210/end",
	}
	for i, req := range reqs {
		if got := req.Method + " " + req.Path; got != want[i] {
			t.Errorf("request %d = %s, want %s", i, got, want[i])
		}
		assertBotAuth(t, req)
	}
	assertJSONEqual(t, "create poll body", reqs[0].Body, `{
		"question": "Which map next?",
		"answers": [{"text": "Harbour", "emoji": "⚓"}, "Canyon"],
		"durationHours": 24
	}`)
}
