// methods_test.go
//
// pure (offline) unit tests for request parameters of methods

package telegrambot

import (
	"context"
	"errors"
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

// getMe returns BotFullInfo, with non-optional booleans.
func TestGetMe(t *testing.T) {
	var captured url.Values
	client := newStubbedClient(t, &captured, `{"ok":true,"result":{"id":1,"is_bot":true,"first_name":"bot","username":"test_bot","active_usernames":["test_bot","test2_bot"],"can_join_groups":true,"can_read_all_group_messages":false,"supports_guest_queries":false,"supports_inline_queries":true,"inline_query_placeholder":"search...","needs_inline_query_location":false,"can_connect_to_business":false,"has_main_web_app":false,"has_topics_enabled":true,"allows_users_to_create_topics":false,"has_topic_sidebar":true,"can_manage_bots":false,"supports_join_request_queries":false}}`)

	res, err := client.GetMe(context.TODO())
	if err != nil || !res.OK || res.Result == nil {
		t.Fatalf("failed to get me: %v", err)
	}
	me := res.Result
	if me.ID != 1 || !me.IsBot || me.FirstName != "bot" || me.Username == nil || *me.Username != "test_bot" {
		t.Errorf("unexpected bot info: %+v", me)
	}
	if len(me.ActiveUsernames) != 2 || me.ActiveUsernames[1] != "test2_bot" {
		t.Errorf("unexpected `active_usernames`: %v", me.ActiveUsernames)
	}
	if me.InlineQueryPlaceholder == nil || *me.InlineQueryPlaceholder != "search..." {
		t.Errorf("unexpected `inline_query_placeholder`: %v", me.InlineQueryPlaceholder)
	}
	if !me.CanJoinGroups || me.CanReadAllGroupMessages || !me.SupportsInlineQueries || !me.HasTopicsEnabled || !me.HasTopicSidebar || me.NeedsInlineQueryLocation {
		t.Errorf("unexpected boolean fields: %+v", me)
	}
}

// setMySettings sends only the specified settings.
func TestSetMySettings(t *testing.T) {
	var captured url.Values
	client := newStubbedClient(t, &captured, `{"ok":true,"result":true}`)

	if res, err := client.SetMySettings(
		context.TODO(),
		OptionsSetMySettings{}.
			SetSupportsInlineQueries(false).
			SetInlineQueryPlaceholder("").
			SetInlineFeedbackShareDenominator(0).
			SetHasTopicSidebar(true).
			SetCallbackQueryMode(CallbackQueryModeInline),
	); err != nil || !res.OK {
		t.Fatalf("failed to set my settings: %v", err)
	}
	for key, expected := range map[string]string{
		"supports_inline_queries":           "false",
		"inline_query_placeholder":          "",
		"inline_feedback_share_denominator": "0",
		"has_topic_sidebar":                 "true",
		"callback_query_mode":               "inline",
	} {
		if !captured.Has(key) {
			t.Errorf("expected `%s` to be sent", key)
		} else if value := captured.Get(key); value != expected {
			t.Errorf("expected `%s` to be %q, got %q", key, expected, value)
		}
	}
	if captured.Has("can_join_groups") {
		t.Errorf("expected unspecified `can_join_groups` to be omitted, got %q", captured.Get("can_join_groups"))
	}
}

// getMyDefaultAdministratorRights returns ChatAdministratorRights, not a boolean.
func TestGetMyDefaultAdministratorRights(t *testing.T) {
	var captured url.Values
	client := newStubbedClient(t, &captured, `{"ok":true,"result":{"is_anonymous":false,"can_manage_chat":true,"can_delete_messages":true,"can_manage_video_chats":false,"can_restrict_members":false,"can_promote_members":false,"can_change_info":false,"can_invite_users":true,"can_post_stories":false,"can_edit_stories":false,"can_delete_stories":false}}`)

	res, err := client.GetMyDefaultAdministratorRights(
		context.TODO(),
		OptionsGetMyDefaultAdministratorRights{}.
			SetForChannels(false),
	)
	if err != nil || !res.OK || res.Result == nil {
		t.Fatalf("failed to get my default administrator rights: %v", err)
	}
	if rights := res.Result; !rights.CanManageChat || !rights.CanDeleteMessages || !rights.CanInviteUsers || rights.IsAnonymous {
		t.Errorf("unexpected administrator rights: %+v", rights)
	}
}

// named string types are sent as bare strings, not as JSON-encoded strings.
func TestNamedStringParams(t *testing.T) {
	var captured url.Values
	client := newStubbedClient(t, &captured, `{"ok":true,"result":true}`)

	// StickerType
	if res, err := client.CreateNewStickerSet(
		context.TODO(),
		1,
		"name_by_bot",
		"title",
		[]InputSticker{NewInputSticker("file-id", StickerFormatStatic, []string{"🙂"})},
		OptionsCreateNewStickerSet{}.
			SetStickerType(StickerTypeRegular),
	); err != nil || !res.OK {
		t.Fatalf("failed to create new sticker set: %v", err)
	}
	if stickerType := captured.Get("sticker_type"); stickerType != "regular" {
		t.Errorf("expected `sticker_type` to be %q, got %q", "regular", stickerType)
	}

	// CallbackQueryMode
	if res, err := client.SetMySettings(
		context.TODO(),
		OptionsSetMySettings{}.
			SetCallbackQueryMode(CallbackQueryModeAuto),
	); err != nil || !res.OK {
		t.Fatalf("failed to set my settings: %v", err)
	}
	if mode := captured.Get("callback_query_mode"); mode != "auto" {
		t.Errorf("expected `callback_query_mode` to be %q, got %q", "auto", mode)
	}
}

// errors are classified regardless of the case of their descriptions,
// and `retry_after` of a 429 response is available for retrying.
func TestTooManyRequests(t *testing.T) {
	var captured url.Values
	client := newStubbedClient(t, &captured, `{"ok":false,"error_code":429,"description":"Too Many Requests: retry after 3","parameters":{"retry_after":3}}`)

	res, err := client.UnpinAllForumTopicMessages(context.TODO(), int64(-123456789), 1)
	if res.OK {
		t.Fatalf("expected a failure")
	}
	if _, ok := errors.AsType[ErrTooManyRequests](err); !ok {
		t.Errorf("expected ErrTooManyRequests, got %T: %v", err, err)
	}
	if res.Parameters == nil || res.Parameters.RetryAfter == nil || *res.Parameters.RetryAfter != 3 {
		t.Errorf("expected `retry_after` to be 3, got %+v", res.Parameters)
	}
}
