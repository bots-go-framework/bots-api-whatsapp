package wabotapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

var _ func(*Client, context.Context, Sendable) (json.RawMessage, error) = (*Client).Send
var _ func(*Client, context.Context, string, string, any) (json.RawMessage, error) = (*Client).MakeRequest

func TestMakeRequestPreservesLegacyJSON(t *testing.T) {
	value := struct {
		Items  []string          `json:"items"`
		Labels map[string]string `json:"labels"`
		Text   TextBody          `json:"text"`
		Raw    json.RawMessage   `json:"raw"`
	}{Text: TextBody{Body: "<hello>&"}, Raw: json.RawMessage(`{"value":1}`)}
	want, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("body = %s, want %s", got, want)
		}
		_, _ = io.WriteString(w, `{"success":true}`)
	}))
	defer server.Close()
	result, err := newTestClient(server).MakeRequest(context.Background(), http.MethodPost, "messages", value)
	if err != nil {
		t.Fatal(err)
	}
	if string(result) != `{"success":true}` {
		t.Fatalf("result = %s", result)
	}
}
