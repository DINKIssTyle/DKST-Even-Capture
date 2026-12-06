package simulator

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestBridgeRelaysCallsAndEvents(t *testing.T) {
	b, err := NewBridge()
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()

	client := &http.Client{Timeout: 4 * time.Second}
	request := func(method, route, body string) (int, []byte, error) {
		r, err := http.NewRequest(method, b.URL+route, strings.NewReader(body))
		if err != nil {
			return 0, nil, err
		}
		res, err := client.Do(r)
		if err != nil {
			return 0, nil, err
		}
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		return res.StatusCode, data, err
	}
	type result struct {
		status int
		body   []byte
		err    error
	}
	reply := make(chan result, 1)
	go func() {
		status, body, err := request(http.MethodPost, "call", `["evenAppMessage","test"]`)
		reply <- result{status, body, err}
	}()

	status, body, err := request(http.MethodGet, "next", "")
	if err != nil || status != http.StatusOK {
		t.Fatalf("next: %d, %s, %v", status, body, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := b.Wait(ctx); err != nil {
		t.Fatal(err)
	}
	var call bridgeCall
	if err := json.Unmarshal(body, &call); err != nil || string(call.Args) != `["evenAppMessage","test"]` || call.ID == "" {
		t.Fatalf("unexpected simulator command: %s, %v", body, err)
	}
	replyBody, err := json.Marshal(bridgeReply{ID: call.ID, Value: json.RawMessage(`{"ok":true}`)})
	if err != nil {
		t.Fatal(err)
	}
	if status, _, err := request(http.MethodPost, "reply", string(replyBody)); err != nil || status != http.StatusNoContent {
		t.Fatalf("reply: %d, %v", status, err)
	}
	got := <-reply
	if got.err != nil || got.status != http.StatusOK || string(got.body) != "{\"value\":{\"ok\":true}}\n" {
		t.Fatalf("unexpected phone response: %d, %s, %v", got.status, got.body, got.err)
	}
	if status, _, err := request(http.MethodPost, "event", `[{"type":"input"}]`); err != nil || status != http.StatusNoContent {
		t.Fatalf("event: %d, %v", status, err)
	}
	status, body, err = request(http.MethodGet, "events", "")
	if err != nil || status != http.StatusOK || string(body) != "[[{\"type\":\"input\"}]]\n" {
		t.Fatalf("unexpected phone events: %d, %s, %v", status, body, err)
	}
}
