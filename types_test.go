// types_test.go
//
// pure (offline) unit tests for un/marshalling of types

package telegrambot

import (
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

// RichText can be a plain string.
func TestRichTextUnmarshalString(t *testing.T) {
	slog.Info("testing unmarshalling of plain-text RichText...")

	var rt RichText
	if err := json.Unmarshal([]byte(`"hello"`), &rt); err != nil {
		t.Fatalf("failed to unmarshal plain-text RichText: %s", err)
	}

	s, ok := rt.Value.(string)
	if !ok {
		t.Fatalf("expected RichText.Value to be string, got %T", rt.Value)
	}
	if s != "hello" {
		t.Errorf("expected %q, got %q", "hello", s)
	}
}

// RichText can be an array of RichText.
func TestRichTextUnmarshalArray(t *testing.T) {
	slog.Info("testing unmarshalling of array RichText...")

	var rt RichText
	if err := json.Unmarshal([]byte(`["a", "b"]`), &rt); err != nil {
		t.Fatalf("failed to unmarshal array RichText: %s", err)
	}

	arr, ok := rt.Value.([]RichText)
	if !ok {
		t.Fatalf("expected RichText.Value to be []RichText, got %T", rt.Value)
	}
	if len(arr) != 2 {
		t.Fatalf("expected 2 elements, got %d", len(arr))
	}
	if s, ok := arr[0].Value.(string); !ok || s != "a" {
		t.Errorf("expected first element %q, got %v", "a", arr[0].Value)
	}
}

// RichText can be a typed object discriminated by `type`, with a nested RichText.
func TestRichTextUnmarshalObject(t *testing.T) {
	slog.Info("testing unmarshalling of typed-object RichText...")

	var rt RichText
	if err := json.Unmarshal([]byte(`{"type":"bold","text":"hi"}`), &rt); err != nil {
		t.Fatalf("failed to unmarshal object RichText: %s", err)
	}

	bold, ok := rt.Value.(*RichTextBold)
	if !ok {
		t.Fatalf("expected RichText.Value to be *RichTextBold, got %T", rt.Value)
	}
	if bold.Type != "bold" {
		t.Errorf("expected type %q, got %q", "bold", bold.Type)
	}
	if s, ok := bold.Text.Value.(string); !ok || s != "hi" {
		t.Errorf("expected nested text %q, got %v", "hi", bold.Text.Value)
	}
}

// An unknown RichText object type should decode to a generic map without error.
func TestRichTextUnmarshalUnknownObject(t *testing.T) {
	slog.Info("testing unmarshalling of unknown-type RichText...")

	var rt RichText
	if err := json.Unmarshal([]byte(`{"type":"future_type","text":"x"}`), &rt); err != nil {
		t.Fatalf("failed to unmarshal unknown-type RichText: %s", err)
	}
	if rt.Value == nil {
		t.Errorf("expected a non-nil fallback value for unknown type")
	}
}

// RichBlock is a flat union struct discriminated by `type`.
func TestRichBlockUnmarshalParagraph(t *testing.T) {
	slog.Info("testing unmarshalling of paragraph RichBlock...")

	var rb RichBlock
	if err := json.Unmarshal([]byte(`{"type":"paragraph","text":"hi"}`), &rb); err != nil {
		t.Fatalf("failed to unmarshal paragraph RichBlock: %s", err)
	}
	if rb.Type != "paragraph" {
		t.Errorf("expected type %q, got %q", "paragraph", rb.Type)
	}
	if s, ok := rb.Text.Value.(string); !ok || s != "hi" {
		t.Errorf("expected text %q, got %v", "hi", rb.Text.Value)
	}
}

// A media RichBlock's caption is an object decoded into RichBlockCaption.
func TestRichBlockUnmarshalMediaCaption(t *testing.T) {
	slog.Info("testing unmarshalling of media RichBlock caption...")

	var rb RichBlock
	if err := json.Unmarshal([]byte(`{"type":"photo","caption":{"text":"hi","credit":"me"}}`), &rb); err != nil {
		t.Fatalf("failed to unmarshal photo RichBlock: %s", err)
	}
	if rb.Caption == nil {
		t.Fatalf("expected a non-nil caption")
	}
	if s, ok := rb.Caption.Text.Value.(string); !ok || s != "hi" {
		t.Errorf("expected caption text %q, got %v", "hi", rb.Caption.Text.Value)
	}
	if s, ok := rb.Caption.Credit.Value.(string); !ok || s != "me" {
		t.Errorf("expected caption credit %q, got %v", "me", rb.Caption.Credit.Value)
	}
}

// A table RichBlock's caption is a bare RichText, decoded into RichBlockCaption.Text.
func TestRichBlockUnmarshalTableCaption(t *testing.T) {
	slog.Info("testing unmarshalling of table RichBlock caption...")

	var rb RichBlock
	if err := json.Unmarshal([]byte(`{"type":"table","caption":"a plain caption"}`), &rb); err != nil {
		t.Fatalf("failed to unmarshal table RichBlock: %s", err)
	}
	if rb.Caption == nil {
		t.Fatalf("expected a non-nil caption")
	}
	if s, ok := rb.Caption.Text.Value.(string); !ok || s != "a plain caption" {
		t.Errorf("expected caption text %q, got %v", "a plain caption", rb.Caption.Text.Value)
	}

	// a table caption can also be a typed RichText object
	var rb2 RichBlock
	if err := json.Unmarshal([]byte(`{"type":"table","caption":{"type":"bold","text":"bold cap"}}`), &rb2); err != nil {
		t.Fatalf("failed to unmarshal table RichBlock with typed caption: %s", err)
	}
	if rb2.Caption == nil {
		t.Fatalf("expected a non-nil caption")
	}
	bold, ok := rb2.Caption.Text.Value.(*RichTextBold)
	if !ok {
		t.Fatalf("expected caption text to be *RichTextBold, got %T", rb2.Caption.Text.Value)
	}
	if s, ok := bold.Text.Value.(string); !ok || s != "bold cap" {
		t.Errorf("expected nested bold text %q, got %v", "bold cap", bold.Text.Value)
	}
}

// A RichMessage (received inside a Message) decodes its blocks recursively.
func TestRichMessageUnmarshal(t *testing.T) {
	slog.Info("testing recursive unmarshalling of RichMessage...")

	var rm RichMessage
	data := `{"blocks":[{"type":"paragraph","text":[{"type":"bold","text":"hi"}]}],"is_rtl":false}`
	if err := json.Unmarshal([]byte(data), &rm); err != nil {
		t.Fatalf("failed to unmarshal RichMessage: %s", err)
	}
	if len(rm.Blocks) != 1 {
		t.Fatalf("expected 1 block, got %d", len(rm.Blocks))
	}
	if rm.Blocks[0].Type != "paragraph" {
		t.Errorf("expected paragraph, got %q", rm.Blocks[0].Type)
	}

	arr, ok := rm.Blocks[0].Text.Value.([]RichText)
	if !ok {
		t.Fatalf("expected paragraph text to be []RichText, got %T", rm.Blocks[0].Text.Value)
	}
	bold, ok := arr[0].Value.(*RichTextBold)
	if !ok {
		t.Fatalf("expected nested *RichTextBold, got %T", arr[0].Value)
	}
	if s, ok := bold.Text.Value.(string); !ok || s != "hi" {
		t.Errorf("expected nested bold text %q, got %v", "hi", bold.Text.Value)
	}
}

// Send-path compatibility: helpers still produce the same JSON as before.
func TestRichTextMarshalCompat(t *testing.T) {
	slog.Info("testing send-path marshalling compatibility of RichText...")

	// plain text -> bare JSON string
	if b, err := json.Marshal(NewRichTextWithText("hello")); err != nil {
		t.Fatalf("failed to marshal plain-text RichText: %s", err)
	} else if string(b) != `"hello"` {
		t.Errorf("expected %q, got %q", `"hello"`, string(b))
	}

	// array -> JSON array of bare strings
	if b, err := json.Marshal(NewRichTextWithRichTexts(
		NewRichTextWithText("a"),
		NewRichTextWithText("b"),
	)); err != nil {
		t.Fatalf("failed to marshal array RichText: %s", err)
	} else if string(b) != `["a","b"]` {
		t.Errorf("expected %q, got %q", `["a","b"]`, string(b))
	}
}

// WidgetQueryType is a typed object discriminated by `type`, received in updates.
func TestWidgetQueryTypeUnmarshal(t *testing.T) {
	slog.Info("testing unmarshalling of WidgetQueryType...")

	// widget_query with `sign_data`
	var u Update
	if err := json.Unmarshal([]byte(`{
		"update_id": 1,
		"widget_query": {
			"id": "q1",
			"from": {"id": 1, "is_bot": false, "first_name": "a"},
			"chat_instance": "ci",
			"chat_type": "sender",
			"type": {"type": "sign_data", "wallet": {"address": "EQabc", "amount": "10"}, "sign_data": "{}"},
			"data": "d"
		}
	}`), &u); err != nil {
		t.Fatalf("failed to unmarshal Update with widget_query: %s", err)
	}
	if u.WidgetQuery == nil {
		t.Fatalf("expected Update.WidgetQuery to be set")
	}
	signData, ok := u.WidgetQuery.Type.Value.(*WidgetQueryTypeSignData)
	if !ok {
		t.Fatalf("expected WidgetQuery.Type.Value to be *WidgetQueryTypeSignData, got %T", u.WidgetQuery.Type.Value)
	}
	if signData.Wallet.Address != "EQabc" || signData.SignData != "{}" {
		t.Errorf("unexpected sign data: %+v", signData)
	}

	// shared_widget_query with `data` and a wallet card
	u = Update{}
	if err := json.Unmarshal([]byte(`{
		"update_id": 2,
		"shared_widget_query": {
			"id": "q2",
			"from": {"id": 1, "is_bot": false, "first_name": "a"},
			"type": {"type": "data", "wallet_card": {"address": "EQabc", "amount": "10", "stickers": []}},
			"data": "d",
			"widget_id": "w"
		}
	}`), &u); err != nil {
		t.Fatalf("failed to unmarshal Update with shared_widget_query: %s", err)
	}
	if u.SharedWidgetQuery == nil {
		t.Fatalf("expected Update.SharedWidgetQuery to be set")
	}
	data, ok := u.SharedWidgetQuery.Type.Value.(*WidgetQueryTypeData)
	if !ok {
		t.Fatalf("expected SharedWidgetQuery.Type.Value to be *WidgetQueryTypeData, got %T", u.SharedWidgetQuery.Type.Value)
	}
	if data.WalletCard == nil || data.WalletCard.Address != "EQabc" {
		t.Errorf("unexpected wallet card: %+v", data.WalletCard)
	}

	// `sent_transaction`
	var wqt WidgetQueryType
	if err := json.Unmarshal([]byte(`{"type":"sent_transaction","wallet":{"address":"EQabc","amount":"10"},"msg_hash":"h"}`), &wqt); err != nil {
		t.Fatalf("failed to unmarshal sent_transaction WidgetQueryType: %s", err)
	}
	if sent, ok := wqt.Value.(*WidgetQueryTypeSentTransaction); !ok {
		t.Fatalf("expected WidgetQueryType.Value to be *WidgetQueryTypeSentTransaction, got %T", wqt.Value)
	} else if sent.MessageHash != "h" {
		t.Errorf("expected msg_hash %q, got %q", "h", sent.MessageHash)
	}

	// an unknown type should decode to a generic map without error
	wqt = WidgetQueryType{}
	if err := json.Unmarshal([]byte(`{"type":"future_type"}`), &wqt); err != nil {
		t.Fatalf("failed to unmarshal unknown-type WidgetQueryType: %s", err)
	}
	if _, ok := wqt.Value.(map[string]any); !ok {
		t.Errorf("expected a map fallback for unknown type, got %T", wqt.Value)
	}
}

// ChatShareTheme is a typed object discriminated by `type`, and may nest EmojiTypes.
func TestChatShareThemeUnmarshal(t *testing.T) {
	slog.Info("testing unmarshalling of ChatShareTheme...")

	// `emoji` theme with nested regular and custom emoji
	var chat ChatFullInfo
	if err := json.Unmarshal([]byte(`{
		"id": 1,
		"type": "private",
		"share_theme": {
			"type": "emoji",
			"emojis": [
				{"type": "emoji", "emoji": "x"},
				{"type": "custom_emoji", "custom_emoji_id": "123"}
			],
			"background_backdrop_id": 3
		}
	}`), &chat); err != nil {
		t.Fatalf("failed to unmarshal ChatFullInfo with share_theme: %s", err)
	}
	if chat.ShareTheme == nil {
		t.Fatalf("expected ChatFullInfo.ShareTheme to be set")
	}
	theme, ok := chat.ShareTheme.Value.(*ChatShareThemeEmoji)
	if !ok {
		t.Fatalf("expected ShareTheme.Value to be *ChatShareThemeEmoji, got %T", chat.ShareTheme.Value)
	}
	if theme.BackgroundBackdropID == nil || *theme.BackgroundBackdropID != 3 {
		t.Errorf("expected background backdrop id 3, got %v", theme.BackgroundBackdropID)
	}
	if len(theme.Emojis) != 2 {
		t.Fatalf("expected 2 emojis, got %d", len(theme.Emojis))
	}
	if emoji, ok := theme.Emojis[0].Value.(*EmojiTypeEmoji); !ok {
		t.Errorf("expected first emoji to be *EmojiTypeEmoji, got %T", theme.Emojis[0].Value)
	} else if emoji.Emoji != "x" {
		t.Errorf("expected emoji %q, got %q", "x", emoji.Emoji)
	}
	if emoji, ok := theme.Emojis[1].Value.(*EmojiTypeCustomEmoji); !ok {
		t.Errorf("expected second emoji to be *EmojiTypeCustomEmoji, got %T", theme.Emojis[1].Value)
	} else if emoji.CustomEmojiID != "123" {
		t.Errorf("expected custom emoji id %q, got %q", "123", emoji.CustomEmojiID)
	}

	// `unique_gift` theme
	var cst ChatShareTheme
	if err := json.Unmarshal([]byte(`{"type":"unique_gift","gift":{"base_name":"b","name":"n","number":7}}`), &cst); err != nil {
		t.Fatalf("failed to unmarshal unique_gift ChatShareTheme: %s", err)
	}
	if gift, ok := cst.Value.(*ChatShareThemeUniqueGift); !ok {
		t.Fatalf("expected ChatShareTheme.Value to be *ChatShareThemeUniqueGift, got %T", cst.Value)
	} else if gift.Gift.Name != "n" {
		t.Errorf("expected gift name %q, got %q", "n", gift.Gift.Name)
	}

	// an omitted share_theme stays nil
	chat = ChatFullInfo{}
	if err := json.Unmarshal([]byte(`{"id":1,"type":"private"}`), &chat); err != nil {
		t.Fatalf("failed to unmarshal ChatFullInfo without share_theme: %s", err)
	}
	if chat.ShareTheme != nil {
		t.Errorf("expected ChatFullInfo.ShareTheme to be nil, got %+v", chat.ShareTheme)
	}
}

// Union wrappers marshal back to the bare typed object.
func TestTypedUnionMarshal(t *testing.T) {
	slog.Info("testing marshalling of typed unions...")

	const emojiTheme = `{"type":"emoji","emojis":[{"type":"emoji","emoji":"x"},{"type":"custom_emoji","custom_emoji_id":"123"}]}`

	var cst ChatShareTheme
	if err := json.Unmarshal([]byte(emojiTheme), &cst); err != nil {
		t.Fatalf("failed to unmarshal ChatShareTheme: %s", err)
	}
	if b, err := json.Marshal(cst); err != nil {
		t.Fatalf("failed to marshal ChatShareTheme: %s", err)
	} else if string(b) != emojiTheme {
		t.Errorf("expected %s, got %s", emojiTheme, string(b))
	}

	const sentTransaction = `{"type":"sent_transaction","wallet":{"address":"EQabc","amount":"10"},"msg_hash":"h"}`

	var wqt WidgetQueryType
	if err := json.Unmarshal([]byte(sentTransaction), &wqt); err != nil {
		t.Fatalf("failed to unmarshal WidgetQueryType: %s", err)
	}
	if b, err := json.Marshal(wqt); err != nil {
		t.Fatalf("failed to marshal WidgetQueryType: %s", err)
	} else if string(b) != sentTransaction {
		t.Errorf("expected %s, got %s", sentTransaction, string(b))
	}
}

// PaidMedia is a typed object discriminated by `type`, received in messages.
func TestPaidMediaUnmarshal(t *testing.T) {
	slog.Info("testing unmarshalling of PaidMedia...")

	const message = `{"message_id":1,"date":0,"chat":{"id":1,"type":"private"},"paid_media":{"star_count":5,"paid_media":[
		{"type":"preview","width":640,"height":480,"duration":3},
		{"type":"photo","photo":[{"file_id":"p","file_unique_id":"pu","width":1,"height":2}]},
		{"type":"live_photo","live_photo":{}},
		{"type":"video","video":{"file_id":"v","file_unique_id":"vu","width":1,"height":2,"duration":3}},
		{"type":"something_new","foo":"bar"}
	]}}`

	var m Message
	if err := json.Unmarshal([]byte(message), &m); err != nil {
		t.Fatalf("failed to unmarshal message with paid media: %s", err)
	}
	if m.PaidMedia == nil || len(m.PaidMedia.PaidMedia) != 5 {
		t.Fatalf("expected 5 paid media, got %+v", m.PaidMedia)
	}
	media := m.PaidMedia.PaidMedia

	if preview, ok := media[0].Value.(*PaidMediaPreview); !ok {
		t.Errorf("expected *PaidMediaPreview, got %T", media[0].Value)
	} else if preview.Width != 640 || preview.Height != 480 || preview.Duration != 3 {
		t.Errorf("unexpected PaidMediaPreview: %+v", preview)
	}
	if photo, ok := media[1].Value.(*PaidMediaPhoto); !ok {
		t.Errorf("expected *PaidMediaPhoto, got %T", media[1].Value)
	} else if len(photo.Photo) != 1 || photo.Photo[0].FileID != "p" {
		t.Errorf("unexpected PaidMediaPhoto: %+v", photo)
	}
	if _, ok := media[2].Value.(*PaidMediaLivePhoto); !ok {
		t.Errorf("expected *PaidMediaLivePhoto, got %T", media[2].Value)
	}
	if video, ok := media[3].Value.(*PaidMediaVideo); !ok {
		t.Errorf("expected *PaidMediaVideo, got %T", media[3].Value)
	} else if video.Video.FileID != "v" {
		t.Errorf("unexpected PaidMediaVideo: %+v", video)
	}
	// an unknown `type` falls back to a generic map
	if unknown, ok := media[4].Value.(map[string]any); !ok {
		t.Errorf("expected map[string]any for an unknown type, got %T", media[4].Value)
	} else if unknown["foo"] != "bar" {
		t.Errorf("unexpected fallback value: %+v", unknown)
	}
}

// MenuButton is a typed object discriminated by `type`, both sent and received.
func TestMenuButtonUnmarshal(t *testing.T) {
	slog.Info("testing un/marshalling of MenuButton...")

	for typ, check := range map[string]func(v any) bool{
		`{"type":"commands"}`: func(v any) bool { _, ok := v.(*MenuButtonCommands); return ok },
		`{"type":"web_app","text":"open","web_app":{"url":"https://example.com/app"}}`: func(v any) bool {
			webApp, ok := v.(*MenuButtonWebApp)
			return ok && webApp.Text == "open" && webApp.WebApp.URL == "https://example.com/app"
		},
		`{"type":"default"}`:       func(v any) bool { _, ok := v.(*MenuButtonDefault); return ok },
		`{"type":"something_new"}`: func(v any) bool { _, ok := v.(map[string]any); return ok },
	} {
		var mb MenuButton
		if err := json.Unmarshal([]byte(typ), &mb); err != nil {
			t.Fatalf("failed to unmarshal MenuButton %s: %s", typ, err)
		}
		if !check(mb.Value) {
			t.Errorf("unexpected MenuButton.Value for %s: %T (%+v)", typ, mb.Value, mb.Value)
		}

		// marshals back to the bare typed object
		if b, err := json.Marshal(mb); err != nil {
			t.Fatalf("failed to marshal MenuButton %s: %s", typ, err)
		} else if string(b) != typ {
			t.Errorf("expected %s, got %s", typ, string(b))
		}
	}

	// helper functions generate the same typed objects
	for expected, mb := range map[string]MenuButton{
		`{"type":"commands"}`: NewMenuButtonCommands(),
		`{"type":"web_app","text":"open","web_app":{"url":"https://example.com/app"}}`: NewMenuButtonWebApp("open", WebAppInfo{URL: "https://example.com/app"}),
		`{"type":"default"}`: NewMenuButtonDefault(),
	} {
		if b, err := json.Marshal(mb); err != nil {
			t.Fatalf("failed to marshal MenuButton: %s", err)
		} else if string(b) != expected {
			t.Errorf("expected %s, got %s", expected, string(b))
		}
	}
}

// Helper functions fill the fields of widget message contents.
func TestInputWidgetMessageContentHelpers(t *testing.T) {
	slog.Info("testing helper functions of widget message contents...")

	widget := NewInputWidgetMessageContent("<b>widget</b>").
		SetWidth(320).
		SetHeight(240).
		SetPublicData("public").
		SetChatData("chat").
		SetCaption("caption").
		SetParseMode(ParseModeHTML).
		SetShowCaptionAboveMedia(true).
		SetAllowQueries(true).
		SetIsShared(true)

	var decoded map[string]any
	if b, err := json.Marshal(widget); err != nil {
		t.Fatalf("failed to marshal InputWidgetMessageContent: %s", err)
	} else if err := json.Unmarshal(b, &decoded); err != nil {
		t.Fatalf("failed to unmarshal marshalled InputWidgetMessageContent: %s", err)
	}
	for key, expected := range map[string]any{
		"html":                     "<b>widget</b>",
		"width":                    float64(320),
		"height":                   float64(240),
		"public_data":              "public",
		"chat_data":                "chat",
		"caption":                  "caption",
		"parse_mode":               "HTML",
		"show_caption_above_media": true,
		"allow_queries":            true,
		"is_shared":                true,
	} {
		if decoded[key] != expected {
			t.Errorf("expected `%s` to be %v, got %v", key, expected, decoded[key])
		}
	}

	shared := NewInputSharedWidgetMessageContent("widget-id").
		SetChatData("chat").
		SetCaption("caption").
		SetParseMode(ParseModeMarkdownV2).
		SetShowCaptionAboveMedia(true)

	decoded = nil
	if b, err := json.Marshal(shared); err != nil {
		t.Fatalf("failed to marshal InputSharedWidgetMessageContent: %s", err)
	} else if err := json.Unmarshal(b, &decoded); err != nil {
		t.Fatalf("failed to unmarshal marshalled InputSharedWidgetMessageContent: %s", err)
	}
	for key, expected := range map[string]any{
		"widget_id":                "widget-id",
		"chat_data":                "chat",
		"caption":                  "caption",
		"parse_mode":               "MarkdownV2",
		"show_caption_above_media": true,
	} {
		if decoded[key] != expected {
			t.Errorf("expected `%s` to be %v, got %v", key, expected, decoded[key])
		}
	}
}

// Widget queries are dispatched to their own handlers.
func TestWidgetQueryHandlers(t *testing.T) {
	slog.Info("testing handlers of widget queries...")

	const (
		widgetQuery       = `{"update_id":1,"widget_query":{"id":"wq","from":{"id":42,"is_bot":false,"first_name":"u"},"chat_instance":"ci","type":{"type":"data"},"data":"d"}}`
		sharedWidgetQuery = `{"update_id":2,"shared_widget_query":{"id":"swq","from":{"id":43,"is_bot":false,"first_name":"u"},"type":{"type":"data"},"data":"d","widget_id":"w"}}`
	)

	var wq, swq Update
	if err := json.Unmarshal([]byte(widgetQuery), &wq); err != nil {
		t.Fatalf("failed to unmarshal update with widget query: %s", err)
	}
	if err := json.Unmarshal([]byte(sharedWidgetQuery), &swq); err != nil {
		t.Fatalf("failed to unmarshal update with shared widget query: %s", err)
	}

	if !wq.HasWidgetQuery() || wq.HasSharedWidgetQuery() {
		t.Errorf("expected only a widget query in update: %+v", wq)
	}
	if !swq.HasSharedWidgetQuery() || swq.HasWidgetQuery() {
		t.Errorf("expected only a shared widget query in update: %+v", swq)
	}
	if from := wq.GetFrom(); from == nil || from.ID != 42 {
		t.Errorf("unexpected `from` of widget query: %+v", from)
	}
	if from := swq.GetFrom(); from == nil || from.ID != 43 {
		t.Errorf("unexpected `from` of shared widget query: %+v", from)
	}

	client := NewClient("0123456:test-token")

	// not handled without handlers
	if handleUpdateByType(client, wq) || handleUpdateByType(client, swq) {
		t.Errorf("expected widget queries not to be handled without handlers")
	}

	handled := make(chan string, 2)
	client.SetWidgetQueryHandler(func(b *Bot, update Update, widgetQuery WidgetQuery) {
		handled <- widgetQuery.ID
	})
	client.SetSharedWidgetQueryHandler(func(b *Bot, update Update, sharedWidgetQuery SharedWidgetQuery) {
		handled <- sharedWidgetQuery.ID
	})

	for _, c := range []struct {
		update   Update
		expected string
	}{
		{wq, "wq"},
		{swq, "swq"},
	} {
		if !handleUpdateByType(client, c.update) {
			t.Fatalf("expected update with %s to be handled", c.expected)
		}
		if id := <-handled; id != c.expected {
			t.Errorf("expected handler of %s to be called, got %s", c.expected, id)
		}
	}
}

// The embedded InputMessageContent marker is not sent as a field.
func TestInputMessageContentMarshal(t *testing.T) {
	slog.Info("testing marshalling of input message contents...")

	for expected, content := range map[string]InputMessageContent{
		`{"message_text":"text"}`:                                NewInputTextMessageContent("text"),
		`{"latitude":1,"longitude":2}`:                           NewInputLocationMessageContent(1, 2),
		`{"phone_number":"+1234567","first_name":"u"}`:           NewInputContactMessageContent("+1234567", "u"),
		`{"html":"widget"}`:                                      NewInputWidgetMessageContent("widget"),
		`{"widget_id":"widget-id"}`:                              NewInputSharedWidgetMessageContent("widget-id"),
		`{"rich_message":{}}`:                                    InputRichMessageContent{},
		`{"latitude":1,"longitude":2,"title":"t","address":"a"}`: InputVenueMessageContent{Latitude: 1, Longitude: 2, Title: "t", Address: "a"},
	} {
		if b, err := json.Marshal(content); err != nil {
			t.Fatalf("failed to marshal %T: %s", content, err)
		} else if string(b) != expected {
			t.Errorf("expected %s, got %s", expected, string(b))
		}
	}

	// also for an invoice, and when nested in an inline query result
	article, _ := NewInlineQueryResultArticle("title", "text", "description")
	for _, v := range []any{
		NewInputInvoiceMessageContent("title", "description", "payload", "", "XTR", []LabeledPrice{{Label: "l", Amount: 1}}),
		article,
	} {
		if b, err := json.Marshal(v); err != nil {
			t.Fatalf("failed to marshal %T: %s", v, err)
		} else if strings.Contains(string(b), `"InputMessageContent"`) {
			t.Errorf("expected no `InputMessageContent` field in %T, got %s", v, string(b))
		}
	}
}

// An expandable block quotation contains arbitrary blocks, not a text.
func TestExpandableBlockQuotation(t *testing.T) {
	slog.Info("testing un/marshalling of expandable block quotations...")

	// marshal
	credit := NewRichTextWithText("me")
	block := NewInputRichBlockExpandableBlockQuotation([]InputRichBlock{
		NewInputRichBlockParagraph(NewRichTextWithText("hi")),
	}, &credit)
	if b, err := json.Marshal(block); err != nil {
		t.Fatalf("failed to marshal expandable block quotation: %s", err)
	} else if expected := `{"type":"expandable_blockquote","blocks":[{"type":"paragraph","text":"hi"}],"credit":"me"}`; string(b) != expected {
		t.Errorf("expected %s, got %s", expected, string(b))
	}

	// unmarshal
	var rb RichBlock
	if err := json.Unmarshal([]byte(`{"type":"expandable_blockquote","blocks":[{"type":"paragraph","text":"hi"}],"credit":"me"}`), &rb); err != nil {
		t.Fatalf("failed to unmarshal expandable block quotation: %s", err)
	}
	if len(rb.Blocks) != 1 || rb.Blocks[0].Type != "paragraph" {
		t.Fatalf("expected one paragraph block, got %+v", rb.Blocks)
	}
	if s, ok := rb.Blocks[0].Text.Value.(string); !ok || s != "hi" {
		t.Errorf("expected nested text %q, got %v", "hi", rb.Blocks[0].Text.Value)
	}
	if s, ok := rb.Credit.Value.(string); !ok || s != "me" {
		t.Errorf("expected credit %q, got %v", "me", rb.Credit.Value)
	}
}

// WriteAccessAllowed has the inviter when the bot owner invited the user.
func TestWriteAccessAllowedInviter(t *testing.T) {
	slog.Info("testing unmarshalling of WriteAccessAllowed with an inviter...")

	var msg Message
	if err := json.Unmarshal([]byte(`{"message_id":1,"date":0,"chat":{"id":1,"type":"private"},"write_access_allowed":{"inviter":{"id":2,"is_bot":false,"first_name":"owner"}}}`), &msg); err != nil {
		t.Fatalf("failed to unmarshal message: %s", err)
	}
	if msg.WriteAccessAllowed == nil || msg.WriteAccessAllowed.Inviter == nil {
		t.Fatalf("expected an inviter, got %+v", msg.WriteAccessAllowed)
	}
	if inviter := msg.WriteAccessAllowed.Inviter; inviter.ID != 2 || inviter.FirstName != "owner" {
		t.Errorf("unexpected inviter: %+v", inviter)
	}
}
