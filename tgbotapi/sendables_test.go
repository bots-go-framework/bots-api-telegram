package tgbotapi

import (
	"context"
	"math"
	"net/url"
	"strings"
	"testing"
)

const noLinkPreview = "disable_web_page_preview"

// chatValues are the parameters that every message to chat 5 carries.
func chatValues(namesAndValues ...string) url.Values {
	return newValues(append([]string{"chat_id", "5", "disable_notification", "false"}, namesAndValues...)...)
}

func ephemeralValues(namesAndValues ...string) url.Values {
	return newValues(append([]string{"chat_id", "5", "receiver_user_id", "6", "ephemeral_message_id", "7"}, namesAndValues...)...)
}

var (
	bold     = []MessageEntity{{Type: "bold", Length: 1}}
	keyboard = &InlineKeyboardMarkup{InlineKeyboard: [][]InlineKeyboardButton{{NewInlineKeyboardButtonData("T", "D")}}}
)

const (
	boldJSON     = `[{"type":"bold","offset":0,"length":1}]`
	keyboardJSON = `{"inline_keyboard":[[{"text":"T","callback_data":"D"}]]}`
)

func TestSendables_Values(t *testing.T) {
	t.Parallel()
	channel := BaseChat{
		ChannelUsername: "@chan", ReplyToMessageID: 1, ProtectContent: true, MessageEffectID: "fx", CallbackQueryID: "cq", ReceiverUserID: 8,
		ReplyMarkup: keyboard, ReplyParameters: &ReplyParameters{EphemeralMessageID: 3}, DisableNotification: true,
	}
	video := NewVideoShare(5, "f")
	video.Duration, video.Caption = 4, "cap"
	audio := NewAudioShare(5, "f")
	audio.Duration, audio.Performer, audio.Title = 4, "P", "T"
	voice := NewVoiceShare(5, "f")
	voice.Duration = 4
	photo := NewPhotoShare(5, "f")
	photo.Caption, photo.ShowCaptionAboveMedia, photo.HasSpoiler = "cap", true, true
	venue := NewVenue(5, "T", "A", 1.5, -2.25)
	venue.FoursquareID = "4sq"
	message := NewMessage(5, "hi")
	message.ParseMode = ModeHTML
	editText := newEphemeralEditFixture()

	for _, tt := range []struct {
		name   string
		config Sendable
		method string
		want   url.Values
	}{
		{"message", message, "sendMessage", chatValues("text", "hi", noLinkPreview, "false", "parse_mode", "HTML")},
		{"message to channel", NewMessageToChannel("@chan", "hi"), "sendMessage", newValues("chat_id", "@chan", "disable_notification", "false", "text", "hi", noLinkPreview, "false")},
		{"all chat options", MessageConfig{BaseChat: channel, Text: "hi", DisableWebPagePreview: true}, "sendMessage", newValues(
			"chat_id", "@chan", "disable_notification", "true", "reply_to_message_id", "1", "protect_content", "true", "message_effect_id", "fx",
			"callback_query_id", "cq", "receiver_user_id", "8", "reply_markup", keyboardJSON, "reply_parameters", `{"ephemeral_message_id":3}`,
			"text", "hi", noLinkPreview, "true")},
		{"forward", NewForward(5, 6, 7), "forwardMessage", chatValues("from_chat_id", "6", "message_id", "7")},
		{"photo by file ID", photo, "sendPhoto", chatValues("photo", "f", "caption", "cap", "show_caption_above_media", "true", "has_spoiler", "true")},
		{"photo by URL", PhotoConfig{BaseChat: BaseChat{ChatID: 5}, Photo: PhotoUrl("https://p")}, "sendPhoto", chatValues("photo", "https://p")},
		{"live photo", LivePhotoConfig{BaseChat: BaseChat{ChatID: 5}, Photo: FileID("f"), Caption: "cap"}, "sendLivePhoto", chatValues("live_photo", "f", "caption", "cap")},
		{"audio", audio, "sendAudio", chatValues("audio", "f", "duration", "4", "performer", "P", "title", "T")},
		{"document", NewDocumentShare(5, "f"), "sendDocument", chatValues("document", "f")},
		{"sticker", NewStickerShare(5, "f"), "sendSticker", chatValues("sticker", "f")},
		{"video", video, "sendVideo", chatValues("video", "f", "duration", "4", "caption", "cap")},
		{"voice", voice, "sendVoice", chatValues("voice", "f", "duration", "4")},
		{"location", NewLocation(5, 1.5, -2.25), "sendLocation", chatValues("latitude", "1.500000", "longitude", "-2.250000")},
		{"venue", venue, "sendVenue", chatValues("latitude", "1.500000", "longitude", "-2.250000", "title", "T", "address", "A", "foursquare_id", "4sq")},
		{"contact", NewContact(5, "+1", "Ann"), "sendContact", chatValues("phone_number", "+1", "first_name", "Ann", "last_name", "")},
		{"chat action", NewChatAction(5, ChatTyping), "sendChatAction", chatValues("action", "typing")},
		{"leave chat", LeaveChatConfig{chatMethod{ChatID: "5"}}, "leaveChat", newValues("chat_id", "5")},
		{"export invite link", ExportChatInviteLink{chatMethod{ChatID: "@chan"}}, "exportChatInviteLink", newValues("chat_id", "@chan")},
		{"delete message", &DeleteMessage{ChatID: 5, MessageID: 6}, "deleteMessage", newValues("chat_id", "5", "message_id", "6")},
		{"edit text", NewEditMessageText(5, 6, "", "new"), "editMessageText", newValues("chat_id", "5", "message_id", "6", "text", "new", "parse_mode", "HTML", noLinkPreview, "true")},
		{"edit inline text", EditMessageTextConfig{BaseEdit: BaseEdit{InlineMessageID: "im", BusinessConnectionID: "biz"}, Text: "new"}, "editMessageText",
			newValues("inline_message_id", "im", "business_connection_id", "biz", "text", "new")},
		{"edit to rich message", EditMessageTextConfig{BaseEdit: BaseEdit{ChannelUsername: "@chan"}, RichMessage: &InputRichMessage{HTML: "<b>"}, Text: "ignored"}, "editMessageText",
			newValues("chat_id", "@chan", "rich_message", `{"html":"<b>"}`)},
		{"edit caption", NewEditMessageCaption(5, 6, "cap"), "editMessageCaption", newValues("chat_id", "5", "message_id", "6", "caption", "cap")},
		{"edit reply markup", NewEditMessageReplyMarkup(5, 6, "", keyboard), "editMessageReplyMarkup", newValues("chat_id", "5", "message_id", "6", "reply_markup", keyboardJSON)},
		{"webhook", WebhookConfig{URL: NewWebhook("https://h").URL, IPAddress: "1.2.3.4", MaxConnections: 5, AllowedUpdates: []string{"message", "poll"}, DropPendingUpdates: true, SecretToken: "s"}.sendable(), "setWebhook",
			newValues("url", "https://h", "ip_address", "1.2.3.4", "max_connections", "5", "allowed_updates", `["message","poll"]`, "drop_pending_updates", "True", "secret_token", "s")},
		{"callback answer with alert", AnswerCallbackQueryConfig{CallbackQueryID: "c", Text: "hi", ShowAlert: true}, "answerCallbackQuery", newValues("callback_query_id", "c", "text", "hi", "show_alert", "true")},
		{"callback answer with URL", AnswerCallbackQueryConfig{CallbackQueryID: "c", URL: "https://u"}, "answerCallbackQuery", newValues("callback_query_id", "c", "url", "https://u")},
		{"pre-checkout OK", AnswerPreCheckoutQueryWithOK("q"), "answerPreCheckoutQuery", newValues("pre_checkout_query_id", "q", "ok", "true")},
		{"pre-checkout not OK", AnswerPreCheckoutQueryWithNotOK("q", "sold out"), "answerPreCheckoutQuery", newValues("pre_checkout_query_id", "q", "ok", "false", "error_message", "sold out")},
		{"inline answer", InlineConfig{InlineQueryID: "q", CacheTime: 7, Results: []InlineQueryResult{NewInlineQueryResultGIF("g", "https://g", "")}}, "answerInlineQuery",
			newValues("inline_query_id", "q", "cache_time", "7", "results", `[{"type":"gif","id":"g","gif_url":"https://g"}]`)},
		{"invoice", &InvoiceConfig{BaseChat: BaseChat{ChatID: 5}, Title: "T", Description: "D", Payload: "P", ProviderToken: "pt", Currency: "EUR", Prices: []LabeledPrice{{Label: "L", Amount: 9}}}, "sendInvoice",
			chatValues("title", "T", "description", "D", "payload", "P", "provider_token", "pt", "currency", "EUR", "prices", `[{"label":"L","amount":9}]`)},
		{"message draft", MessageDraftConfig{ChatID: 5, MessageThreadID: 2, DraftID: 9, Text: "x", ParseMode: "HTML", Entities: bold}, "sendMessageDraft",
			newValues("chat_id", "5", "message_thread_id", "2", "draft_id", "9", "text", "x", "parse_mode", "HTML", "entities", boldJSON)},
		{"rich message", RichMessageConfig{BaseChat: BaseChat{ChatID: 5}, RichMessage: InputRichMessage{Markdown: "*b*"}}, "sendRichMessage", chatValues("rich_message", `{"markdown":"*b*"}`)},
		{"rich message draft", RichMessageDraftConfig{ChatID: 5, MessageThreadID: 2, DraftID: 9, RichMessage: InputRichMessage{Markdown: "*b*"}}, "sendRichMessageDraft",
			newValues("chat_id", "5", "message_thread_id", "2", "draft_id", "9", "rich_message", `{"markdown":"*b*"}`)},
		{"ephemeral text", editText, "editEphemeralMessageText", newValues("chat_id", "@chan", "receiver_user_id", "6", "ephemeral_message_id", "7",
			"text", "hi", "entities", boldJSON, "link_preview_options", `{"is_disabled":true}`)},
		{"ephemeral text with parse mode", EditEphemeralMessageTextConfig{baseEphemeralMessageEdit: newBaseEphemeralMessageEdit(5, 6, 7), Text: "hi", ParseMode: "HTML"}, "editEphemeralMessageText",
			ephemeralValues("text", "hi", "parse_mode", "HTML")},
		{"ephemeral caption", EditEphemeralMessageCaptionConfig{baseEphemeralMessageEdit: newBaseEphemeralMessageEdit(5, 6, 7), Caption: "c", CaptionEntities: bold}, "editEphemeralMessageCaption",
			ephemeralValues("caption", "c", "caption_entities", boldJSON)},
		{"ephemeral keyboard", NewEditEphemeralMessageReplyMarkup(5, 6, 7, keyboard), "editEphemeralMessageReplyMarkup", ephemeralValues("reply_markup", keyboardJSON)},
		{"poll", &PollConfig{
			BaseChat: BaseChat{ChatID: 5}, Question: "Q", QuestionParseMode: "HTML", QuestionEntities: bold, Options: []InputPollOption{{Text: "A"}},
			Media: &InputPollMedia{Type: "photo", Media: "f"}, IsAnonymous: true, Type: "quiz", AllowsMultipleAnswers: true, AllowsRevoting: true,
			ShuffleOptions: true, AllowAddingOptions: true, HideResultsUntilCloses: true, CorrectOptionIDs: []int{0}, Explanation: "E",
			ExplanationParseMode: "HTML", ExplanationEntities: bold, ExplanationMedia: &InputPollMedia{Type: "audio", Media: "a"}, OpenPeriod: 6, CloseDate: 7,
			IsClosed: true, Description: "D", DescriptionParseMode: "HTML", DescriptionEntities: bold, MembersOnly: true, CountryCodes: []string{"IE"},
		}, "sendPoll", chatValues(
			"question", "Q", "question_parse_mode", "HTML", "question_entities", boldJSON, "options", `[{"text":"A"}]`,
			"media", `{"type":"photo","media":"f"}`, "is_anonymous", "true", "type", "quiz", "allows_multiple_answers", "true", "allows_revoting", "true",
			"shuffle_options", "true", "allow_adding_options", "true", "hide_results_until_closes", "true", "correct_option_ids", "[0]", "explanation", "E",
			"explanation_parse_mode", "HTML", "explanation_entities", boldJSON, "explanation_media", `{"type":"audio","media":"a"}`, "open_period", "6", "close_date", "7",
			"is_closed", "true", "description", "D", "description_parse_mode", "HTML", "description_entities", boldJSON, "members_only", "true", "country_codes", `["IE"]`)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			values, err := tt.config.Values()
			if err != nil {
				t.Fatal(err)
			}
			assertEqual(t, "values", trimValues(values), tt.want)
			assertEqual(t, "method", tt.config.TelegramMethod(), tt.method)
		})
	}
}

// newEphemeralEditFixture edits a message in a public supergroup using every optional parameter.
func newEphemeralEditFixture() EditEphemeralMessageTextConfig {
	edit := NewEditEphemeralMessageText(0, 6, 7, "hi")
	edit.ChannelUsername = "@chan"
	edit.Entities = bold
	edit.LinkPreviewOptions = &LinkPreviewOptions{IsDisabled: true}
	return edit
}

type sendableWebhook struct{ WebhookConfig }

func (sendableWebhook) TelegramMethod() string { return "setWebhook" }

// sendable lets WebhookConfig, which is sent by BotAPI.SetWebhook, share the table above.
func (j WebhookConfig) sendable() Sendable { return sendableWebhook{j} }

func TestUploads_params(t *testing.T) {
	t.Parallel()
	upload := func(file BaseFile) BaseFile {
		file.File = FileBytes{Name: "f.bin", Bytes: []byte("BIN")}
		return file
	}
	audio := NewAudioUpload(5, FileBytes{Name: "f.bin", Bytes: []byte("BIN")})
	audio.Duration, audio.Performer, audio.Title = 4, "P", "T"
	voice := NewVoiceUpload(5, FileBytes{Name: "f.bin", Bytes: []byte("BIN")})
	voice.Duration = 4
	full := upload(BaseFile{
		BaseChat: BaseChat{
			ChannelUsername: "@chan", ReplyToMessageID: 1, MessageThreadID: 2, DirectMessagesTopicID: 3, BusinessConnectionID: "biz", MessageEffectID: "fx",
			ProtectContent: true, AllowPaidBroadcast: true, SuggestedPostParameters: &SuggestedPostParameters{SendDate: 4}, ReplyMarkup: keyboard,
			ReceiverUserID: 8, CallbackQueryID: "cq", DisableNotification: true,
		},
		MimeType: "text/plain", FileSize: 3,
	})
	const file = "f.bin:BIN"

	for name, tt := range map[string]struct {
		config Fileable
		want   url.Values
	}{
		"audio":   {audio, chatValues("audio", file, "duration", "4", "performer", "P", "title", "T")},
		"voice":   {voice, chatValues("voice", file, "duration", "4")},
		"video":   {NewVideoUpload(5, FileBytes{Name: "f.bin", Bytes: []byte("BIN")}), chatValues("video", file)},
		"sticker": {NewStickerUpload(5, FileBytes{Name: "f.bin", Bytes: []byte("BIN")}), chatValues("sticker", file)},
		"document with all options": {DocumentConfig{BaseFile: full}, newValues(
			"chat_id", "@chan", "document", file, "reply_to_message_id", "1", "message_thread_id", "2", "direct_messages_topic_id", "3", "business_connection_id", "biz",
			"message_effect_id", "fx", "protect_content", "true", "allow_paid_broadcast", "true", "suggested_post_parameters", `{"send_date":4}`,
			"reply_markup", keyboardJSON, "receiver_user_id", "8", "callback_query_id", "cq", "mime_type", "text/plain", "file_size", "3", "disable_notification", "true")},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			bot, recorded := recordingBot(t, `{"message_id":1}`)
			if _, err := bot.Send(tt.config); err != nil {
				t.Fatal(err)
			}
			assertEqual(t, "request", recorded.values, tt.want)
			assertEqual(t, "method", recorded.method, tt.config.TelegramMethod())
		})
	}
}

type unsupportedPhoto struct{}

func (unsupportedPhoto) PhotoType() PhotoType { return PhotoTypeInputFile }

func TestSendables_ValuesErrors(t *testing.T) {
	t.Parallel()
	notJSON := make(chan int)
	validCommand := TelegramBotCommand{Command: "go", Description: "Go"}
	commands := func(mutate func(config *SetMyCommandsConfig)) Sendable {
		config := SetMyCommandsConfig{Commands: []TelegramBotCommand{validCommand}}
		mutate(&config)
		return config
	}
	command := func(command, description string) Sendable {
		return commands(func(config *SetMyCommandsConfig) {
			config.Commands = append(config.Commands, TelegramBotCommand{Command: command, Description: description})
		})
	}
	scope := func(scope BotCommandScope) Sendable { return MyCommandsBase{Scope: &scope} }
	ephemeral := newBaseEphemeralMessageEdit(5, 6, 7)
	invalidBlock := InputRichMessage{Blocks: []InputRichBlock{{Type: "unknown"}}}
	unencodable := InputRichMessage{Blocks: []InputRichBlock{{Type: RichBlockTypeMap, Location: &Location{Latitude: math.NaN()}}}}
	results := []InlineQueryResult{NewInlineQueryResultGIF("g", "https://g", "")}

	for name, tt := range map[string]struct {
		config Sendable
		want   string
	}{
		"photo missing":                    {PhotoConfig{}, "photo is required"},
		"photo upload":                     {PhotoConfig{Photo: unsupportedPhoto{}}, "not implemented yet for photo type: 1"},
		"live photo missing":               {LivePhotoConfig{}, "live_photo is required"},
		"leave chat without chat":          {LeaveChatConfig{}, ErrNoChatID.Error()},
		"callback answer: text and URL":    {AnswerCallbackQueryConfig{Text: "a", URL: "b"}, "both"},
		"pre-checkout OK with message":     {AnswerPreCheckoutQueryConfig{OK: true, ErrorMessage: "no"}, "has OK=true and error message: no"},
		"pre-checkout not OK, no message":  {AnswerPreCheckoutQueryConfig{}, "has OK=false and no error message"},
		"inline: long offset":              {InlineConfig{NextOffset: strings.Repeat("x", 65), Results: results}, "NextOffset length can't exceed 64 bytes"},
		"inline: no results":               {InlineConfig{}, "Results is empty"},
		"description too long":             {SetMyDescription{Description: strings.Repeat("я", 513)}, "description is too long, should be up to 512 characters, got 513"},
		"short description too long":       {SetMyShortDescription{ShortDescription: strings.Repeat("я", 121)}, "up to 120 characters, got 121"},
		"commands: bad language":           {commands(func(c *SetMyCommandsConfig) { c.LanguageCode = "eng" }), "language code length must be 0 or 2"},
		"commands: none":                   {SetMyCommandsConfig{}, "at least one command"},
		"commands: too many":               {commands(func(c *SetMyCommandsConfig) { c.Commands = make([]TelegramBotCommand, 101) }), "at most 100 commands"},
		"command: no name":                 {command("", "Go"), "commands[1]: command is required"},
		"command: long name":               {command(strings.Repeat("a", 33), "Go"), "command is too long"},
		"command: no description":          {command("go", ""), "description is required"},
		"command: long description":        {command("go", strings.Repeat("a", 257)), "description is too long"},
		"scope without type":               {scope(BotCommandScope{}), "scope type is required"},
		"scope of unknown type":            {scope(BotCommandScope{Type: "moon"}), "unknown command scope type: moon"},
		"scope with bad chat ID":           {scope(BotCommandScope{Type: BotCommandScopeChat, ChatID: 1.5}), "chat_id is required"},
		"scope with negative user ID":      {scope(BotCommandScope{Type: BotCommandScopeChatMember, ChatID: "@g", UserID: -1}), "user_id must be positive"},
		"draft without chat":               {MessageDraftConfig{DraftID: 1}, "chat_id is required"},
		"draft without ID":                 {MessageDraftConfig{ChatID: 1}, "draft_id must be non-zero"},
		"rich message empty":               {RichMessageConfig{}, "invalid rich message"},
		"rich message to bad reply":        {RichMessageConfig{BaseChat: BaseChat{ReplyParameters: &ReplyParameters{}}, RichMessage: InputRichMessage{HTML: "x"}}, "invalid reply_parameters"},
		"rich message unencodable":         {RichMessageConfig{RichMessage: unencodable}, "failed to marshal rich_message"},
		"rich draft without chat":          {RichMessageDraftConfig{DraftID: 1}, "chat_id is required"},
		"rich draft without ID":            {RichMessageDraftConfig{ChatID: 1}, "draft_id must be non-zero"},
		"rich draft invalid":               {RichMessageDraftConfig{ChatID: 1, DraftID: 1, RichMessage: invalidBlock}, "invalid rich message draft"},
		"edit to invalid rich message":     {EditMessageTextConfig{RichMessage: &invalidBlock}, `unknown input rich block type "unknown"`},
		"ephemeral without receiver":       {NewDeleteEphemeralMessage(5, 0, 7), "receiver_user_id is required"},
		"ephemeral without message":        {NewDeleteEphemeralMessage(5, 6, 0), "ephemeral_message_id is required"},
		"ephemeral text without chat":      {NewEditEphemeralMessageText(0, 6, 7, "hi"), "chat_id is required"},
		"ephemeral text too long":          {NewEditEphemeralMessageText(5, 6, 7, strings.Repeat("я", 4097)), "1-4096 characters"},
		"ephemeral text over-formatted":    {EditEphemeralMessageTextConfig{baseEphemeralMessageEdit: ephemeral, Text: "x", ParseMode: "HTML", Entities: bold}, "mutually exclusive"},
		"ephemeral media without chat":     {NewEditEphemeralMessageMedia(0, 6, 7, "f"), "chat_id is required"},
		"ephemeral media missing":          {NewEditEphemeralMessageMedia(5, 6, 7, nil), "media is required"},
		"ephemeral media unencodable":      {NewEditEphemeralMessageMedia(5, 6, 7, notJSON), "failed to marshal media"},
		"ephemeral caption without chat":   {NewEditEphemeralMessageCaption(0, 6, 7, "c"), "chat_id is required"},
		"ephemeral caption too long":       {NewEditEphemeralMessageCaption(5, 6, 7, strings.Repeat("я", 1025)), "at most 1024 characters"},
		"ephemeral caption over-formatted": {EditEphemeralMessageCaptionConfig{baseEphemeralMessageEdit: ephemeral, ParseMode: "HTML", CaptionEntities: bold}, "mutually exclusive"},
		"poll to bad reply":                {&PollConfig{BaseChat: BaseChat{ReplyParameters: &ReplyParameters{}}}, "invalid reply_parameters"},
		"poll with two bad media":          {&PollConfig{Media: &InputPollMedia{}, ExplanationMedia: &InputPollMedia{Type: "x"}}, "failed to marshal media as JSON: "},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := tt.config.Values()
			assertErrorContains(t, err, tt.want)
		})
	}
}

func TestBaseChat_ValuesErrors(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		chat BaseChat
		want string
	}{
		"no reply target":          {BaseChat{ReplyParameters: &ReplyParameters{}}, "message_id or ephemeral_message_id is required"},
		"two reply targets":        {BaseChat{ReplyParameters: &ReplyParameters{MessageID: 1, EphemeralMessageID: 2}}, "message_id and ephemeral_message_id are mutually exclusive"},
		"two reply chats":          {BaseChat{ReplyParameters: &ReplyParameters{MessageID: 1, ChatIDInt: 2, ChatIDStr: "@c"}}, "ChatIDInt and ChatIDStr are mutually exclusive"},
		"over-formatted quote":     {BaseChat{ReplyParameters: &ReplyParameters{MessageID: 1, QuoteParseMode: "HTML", QuoteEntities: bold}}, "quote_parse_mode and quote_entities are mutually exclusive"},
		"ephemeral, no receiver":   {BaseChat{ReplyParameters: &ReplyParameters{EphemeralMessageID: 2}}, "receiver_user_id is required"},
		"unencodable reply markup": {BaseChat{ReplyMarkup: make(chan int)}, "failed to marshal reply_markup as JSON"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := tt.chat.Values()
			assertErrorContains(t, err, tt.want)
		})
	}
}

func TestReplyParameters_MarshalJSON(t *testing.T) {
	t.Parallel()
	for want, v := range map[string]ReplyParameters{
		`{"chat_id":"@chan","message_id":1}`: {MessageID: 1, ChatIDStr: "@chan"},
		`{"chat_id":-7,"message_id":1}`:      {MessageID: 1, ChatIDInt: -7},
		`{"message_id":1,"quote":"q"}`:       {MessageID: 1, Quote: "q"},
	} {
		data, err := v.MarshalJSON()
		if err != nil {
			t.Fatal(err)
		}
		assertEqual(t, "JSON", string(data), want)
	}
	_, err := ReplyParameters{}.MarshalJSON()
	assertErrorContains(t, err, "is required")
}

func TestConstructorsThatPanic(t *testing.T) {
	t.Parallel()
	for name, construct := range map[string]func(){
		"photo upload":                     func() { NewPhotoUpload(5, "p.jpg") },
		"edit text without target":         func() { NewEditMessageText(0, 0, "", "text") },
		"edit reply markup without target": func() { NewEditMessageReplyMarkup(0, 0, "", keyboard) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer func() {
				if recover() == nil {
					t.Error("expected a panic")
				}
			}()
			construct()
		})
	}
}

func TestWebhookConfig_Validate(t *testing.T) {
	t.Parallel()
	assertErrorContains(t, WebhookConfig{}.Validate(), "URL is required")
	assertErrorContains(t, NewWebhook("").Validate(), "URL is required")
	assertErrorContains(t, NewWebhook("https://h").Validate(), "")
}

func TestGetCommands_InvalidLanguage(t *testing.T) {
	t.Parallel()
	_, err := NewBotAPI("1:test").GetCommands(context.Background(), GetMyCommandsConfig{LanguageCode: "english"})
	assertErrorContains(t, err, "language code length")
}
