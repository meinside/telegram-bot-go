// methods_test.go
//
// pure (offline) unit tests for request parameters of methods

package telegrambot

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// roundTripFunc is a stub http.RoundTripper.
type roundTripFunc func(req *http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

// newCapturingClient returns a client which captures form values of requests
// into `captured` instead of sending them, and responds with a message.
func newCapturingClient(t *testing.T, captured *url.Values) *Bot {
	t.Helper()

	return newStubbedClient(t, captured, `{"ok":true,"result":{"message_id":1,"date":0,"chat":{"id":1,"type":"private"}}}`)
}

// newStubbedClient returns a client which captures form values of requests
// into `captured` instead of sending them, and responds with `response`.
func newStubbedClient(t *testing.T, captured *url.Values, response string) *Bot {
	t.Helper()

	client := NewClient("0123456:test-token")
	client.httpClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			body, err := io.ReadAll(req.Body)
			if err != nil {
				return nil, err
			}
			if *captured, err = url.ParseQuery(string(body)); err != nil {
				return nil, err
			}

			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(response)),
				Request:    req,
			}, nil
		}),
	}

	return client
}

// `chat_id` is sent when `chatID` is given, and omitted when it is nil.
func TestSendMethodsOptionalChatID(t *testing.T) {
	var captured url.Values
	client := newCapturingClient(t, &captured)

	// with a chat id
	if sent, err := client.SendMessage(
		context.TODO(),
		int64(-123456789),
		"with chat id",
		OptionsSendMessage{},
	); err != nil || !sent.OK {
		t.Fatalf("failed to send message with chat id: %v", err)
	}
	if chatID := captured.Get("chat_id"); chatID != "-123456789" {
		t.Errorf("expected `chat_id` to be %q, got %q", "-123456789", chatID)
	}

	// without a chat id (ephemeral reply to a callback query)
	if sent, err := client.SendMessage(
		context.TODO(),
		nil,
		"without chat id",
		OptionsSendMessage{}.
			SetEphemeralMessageParameters(EphemeralMessageParameters{
				CallbackQueryID: new("callback-query-id"),
			}),
	); err != nil || !sent.OK {
		t.Fatalf("failed to send message without chat id: %v", err)
	}
	if captured.Has("chat_id") {
		t.Errorf("expected `chat_id` to be omitted, got %q", captured.Get("chat_id"))
	}
	if params := captured.Get("ephemeral_message_parameters"); params != `{"callback_query_id":"callback-query-id"}` {
		t.Errorf("unexpected `ephemeral_message_parameters`: %s", params)
	}
	if text := captured.Get("text"); text != "without chat id" {
		t.Errorf("expected `text` to be %q, got %q", "without chat id", text)
	}
}

// `menu_button` is sent as a bare typed object, and received as a concrete type.
func TestChatMenuButton(t *testing.T) {
	var captured url.Values

	// set
	client := newStubbedClient(t, &captured, `{"ok":true,"result":true}`)
	if res, err := client.SetChatMenuButton(
		context.TODO(),
		OptionsSetChatMenuButton{}.
			SetMenuButton(NewMenuButtonWebApp("open", WebAppInfo{URL: "https://example.com/app"})),
	); err != nil || !res.OK {
		t.Fatalf("failed to set chat menu button: %v", err)
	}
	if menuButton := captured.Get("menu_button"); menuButton != `{"type":"web_app","text":"open","web_app":{"url":"https://example.com/app"}}` {
		t.Errorf("unexpected `menu_button`: %s", menuButton)
	}

	// get
	client = newStubbedClient(t, &captured, `{"ok":true,"result":{"type":"web_app","text":"open","web_app":{"url":"https://example.com/app"}}}`)
	res, err := client.GetChatMenuButton(context.TODO(), OptionsGetChatMenuButton{})
	if err != nil || !res.OK || res.Result == nil {
		t.Fatalf("failed to get chat menu button: %v", err)
	}
	if webApp, ok := res.Result.Value.(*MenuButtonWebApp); !ok {
		t.Fatalf("expected MenuButton.Value to be *MenuButtonWebApp, got %T", res.Result.Value)
	} else if webApp.Text != "open" || webApp.WebApp.URL != "https://example.com/app" {
		t.Errorf("unexpected MenuButtonWebApp: %+v", webApp)
	}
}
