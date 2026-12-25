package tgbotapi

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"testing/iotest"
	"testing/synctest"
	"time"
)

type recordedRequest struct {
	method string
	values url.Values
}

// recordingBot answers every request with the given result and records what was sent, whether
// url-encoded or multipart. Uploaded files are recorded as "<name>:<content>".
func recordingBot(t *testing.T, result string) (*BotAPI, *recordedRequest) {
	t.Helper()
	recorded := new(recordedRequest)
	bot := NewBotAPIWithClient("1:test", &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodPost {
			t.Errorf("HTTP method = %s, want POST", r.Method)
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil && !errors.Is(err, http.ErrNotMultipart) {
			t.Errorf("failed to parse request: %v", err)
		}
		recorded.method = strings.TrimPrefix(r.URL.Path, "/bot1:test/")
		recorded.values = trimValues(r.PostForm)
		if r.MultipartForm != nil {
			for field, files := range r.MultipartForm.File {
				f, err := files[0].Open()
				if err != nil {
					t.Fatal(err)
				}
				content, _ := io.ReadAll(f)
				recorded.values.Set(field, files[0].Filename+":"+string(content))
			}
		}
		return jsonResponse(`{"ok":true,"result":` + result + `}`), nil
	})})
	return bot, recorded
}

func jsonResponse(body string) *http.Response {
	return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

// trimValues drops the trailing newline that encodeToJson leaves in JSON parameters.
func trimValues(values url.Values) url.Values {
	trimmed := make(url.Values, len(values))
	for name, vv := range values {
		for _, v := range vv {
			trimmed.Add(name, strings.TrimSuffix(v, "\n"))
		}
	}
	return trimmed
}

func newValues(namesAndValues ...string) url.Values {
	values := make(url.Values)
	for i := 0; i < len(namesAndValues); i += 2 {
		values.Add(namesAndValues[i], namesAndValues[i+1])
	}
	return values
}

func assertEqual(t *testing.T, what string, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s:\n got: %#v\nwant: %#v", what, got, want)
	}
}

func assertErrorContains(t *testing.T, err error, want string) {
	t.Helper()
	if want == "" {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		return
	}
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("error = %v, want it to contain %q", err, want)
	}
}

// call adapts a BotAPI method for the request table.
func call[T any](result T, err error) (any, error) { return result, err }

func TestBotAPI_Requests(t *testing.T) {
	t.Parallel()
	ok := APIResponse{Ok: true, Result: []byte("true")}
	inlineResults := []InlineQueryResult{InlineQueryResultGame{InlineQueryResultBase: InlineQueryResultBase{Type: InlineQueryResultTypeGame, ID: "g"}, GameShortName: "chess"}}
	const inlineResultsJSON = `[{"type":"game","id":"g","game_short_name":"chess"}]`

	for _, tt := range []struct {
		method  string // expected Telegram method
		name    string // optional, defaults to method
		result  string // JSON returned by Telegram, defaults to true
		call    func(bot *BotAPI) (any, error)
		want    any // defaults to the raw successful response
		request url.Values
	}{
		{method: "getMe", result: `{"id":7,"username":"mybot"}`, want: User{ID: 7, UserName: "mybot"}, request: newValues(),
			call: func(bot *BotAPI) (any, error) { return call(bot.GetMe()) }},
		{method: "getChat", result: `{"id":5,"type":"private"}`, want: Chat{ID: 5, Type: "private"}, request: newValues("chat_id", "@chan"),
			call: func(bot *BotAPI) (any, error) { return call(bot.GetChat("@chan")) }},
		{method: "deleteMessage", request: newValues("chat_id", "5", "message_id", "6"),
			call: func(bot *BotAPI) (any, error) { return call(bot.DeleteMessage("5", 6)) }},
		{method: "getFile", name: "GetFileDirectURL", result: `{"file_id":"f1","file_path":"a/b.jpg"}`, request: newValues("file_id", "f1"),
			want: "https://api.telegram.org/file/bot1:test/a/b.jpg",
			call: func(bot *BotAPI) (any, error) { return call(bot.GetFileDirectURL("f1")) }},
		{method: "getUserProfilePhotos", result: `{"total_count":1,"photos":[]}`, request: newValues("user_id", "5", "offset", "2", "limit", "3"),
			want: UserProfilePhotos{TotalCount: 1, Photos: [][]PhotoSize{}},
			call: func(bot *BotAPI) (any, error) {
				config := NewUserProfilePhotos(5)
				config.Offset, config.Limit = 2, 3
				return call(bot.GetUserProfilePhotos(*config))
			}},
		{method: "getUpdates", result: `[{"update_id":8}]`, request: newValues("offset", "4", "limit", "5", "timeout", "6"),
			want: []Update{{UpdateID: 8}},
			call: func(bot *BotAPI) (any, error) {
				return call(bot.GetUpdates(&UpdateConfig{Offset: 4, Limit: 5, Timeout: 6}))
			}},
		{method: "deleteWebhook", request: newValues(), call: func(bot *BotAPI) (any, error) { return call(bot.RemoveWebhook()) }},
		{method: "setWebhook", request: newValues("url", "https://example.com/hook"),
			call: func(bot *BotAPI) (any, error) {
				return call(bot.SetWebhook(*NewWebhook("https://example.com/hook")))
			}},
		{method: "setWebhook", name: "setWebhook with certificate",
			request: newValues("url", "https://example.com/hook", "secret_token", "s3cret", "allowed_updates", `["message"]`, "certificate", "cert.pem:PEM"),
			call: func(bot *BotAPI) (any, error) {
				config := NewWebhookWithCert("https://example.com/hook", FileBytes{Name: "cert.pem", Bytes: []byte("PEM")})
				config.SecretToken = "s3cret"
				config.AllowedUpdates = []string{"message"}
				return call(bot.SetWebhook(*config))
			}},
		{method: "answerInlineQuery",
			request: newValues("inline_query_id", "q", "cache_time", "9", "is_personal", "true", "next_offset", "n", "results", inlineResultsJSON, "button", `{"text":"More"}`),
			call: func(bot *BotAPI) (any, error) {
				return call(bot.AnswerInlineQuery(InlineConfig{InlineQueryID: "q", CacheTime: 9, IsPersonal: true, NextOffset: "n", Results: inlineResults, Button: &InlineQueryResultsButton{Text: "More"}}))
			}},
		{method: "kickChatMember", request: newValues("chat_id", "-5", "user_id", "6"),
			call: func(bot *BotAPI) (any, error) {
				return call(bot.KickChatMember(ChatMemberConfig{ChatID: -5, UserID: 6}))
			}},
		{method: "unbanChatMember", request: newValues("chat_id", "@group", "user_id", "6"),
			call: func(bot *BotAPI) (any, error) {
				return call(bot.UnbanChatMember(ChatMemberConfig{SuperGroupUsername: "@group", UserID: 6}))
			}},
		{method: "setMyDescription", request: newValues("description", "About", "language_code", "en"),
			call: func(bot *BotAPI) (any, error) {
				return call(bot.SetDescription(SetMyDescription{Description: "About", LanguageCode: "en"}))
			}},
		{method: "setMyShortDescription", request: newValues("short_description", "Short", "language_code", ""),
			call: func(bot *BotAPI) (any, error) {
				return call(bot.SetShortDescription(SetMyShortDescription{ShortDescription: "Short"}))
			}},
		{method: "setMyCommands", request: newValues("commands", `[{"command":"go","description":"Go"}]`),
			call: func(bot *BotAPI) (any, error) {
				return call(bot.SetCommands(SetMyCommandsConfig{Commands: []TelegramBotCommand{{Command: "go", Description: "Go"}}}))
			}},
		{method: "getMyCommands", result: `[{"command":"go","description":"Go"}]`, request: newValues("language_code", "en"),
			want: []TelegramBotCommand{{Command: "go", Description: "Go"}},
			call: func(bot *BotAPI) (any, error) {
				return call(bot.GetCommands(context.Background(), GetMyCommandsConfig{LanguageCode: "en"}))
			}},
		{method: "getManagedBotToken", result: `"2:token"`, want: "2:token", request: newValues("user_id", "5"),
			call: func(bot *BotAPI) (any, error) { return call(bot.GetManagedBotToken(5)) }},
		{method: "replaceManagedBotToken", result: `"3:token"`, want: "3:token", request: newValues("user_id", "5"),
			call: func(bot *BotAPI) (any, error) { return call(bot.ReplaceManagedBotToken(5)) }},
		{method: "savePreparedKeyboardButton", result: `{"id":"p1"}`, want: PreparedKeyboardButton{ID: "p1"}, request: newValues("user_id", "5", "button", `{"text":"Pick"}`),
			call: func(bot *BotAPI) (any, error) {
				return call(bot.SavePreparedKeyboardButton(5, NewKeyboardButton("Pick")))
			}},
		{method: "getManagedBotAccessSettings", result: `{"is_access_restricted":true}`, want: BotAccessSettings{IsAccessRestricted: true}, request: newValues("user_id", "5"),
			call: func(bot *BotAPI) (any, error) { return call(bot.GetManagedBotAccessSettings(5)) }},
		{method: "answerGuestQuery", result: `{"inline_message_id":"im"}`, want: SentGuestMessage{InlineMessageID: "im"},
			request: newValues("guest_query_id", "q", "result", strings.Trim(inlineResultsJSON, "[]")),
			call:    func(bot *BotAPI) (any, error) { return call(bot.AnswerGuestQuery("q", inlineResults[0])) }},
		{method: "getUserPersonalChatMessages", result: `[{"message_id":3}]`, want: []Message{{MessageID: 3}}, request: newValues("user_id", "5", "limit", "20"),
			call: func(bot *BotAPI) (any, error) { return call(bot.GetUserPersonalChatMessages(5)) }},
		{method: "deleteAllMessageReactions", request: newValues("chat_id", "5", "message_id", "6"),
			call: func(bot *BotAPI) (any, error) { return call(bot.DeleteAllMessageReactions(5, 6)) }},
		{method: "deleteMessageReaction", request: newValues("chat_id", "5", "message_id", "6", "user_id", "7"),
			call: func(bot *BotAPI) (any, error) { return call(bot.DeleteMessageReaction(5, 6, 7)) }},
		{method: "answerChatJoinRequestQuery", request: newValues("chat_join_request_query_id", "q", "result", string(ChatJoinRequestQueryResultApprove)),
			call: func(bot *BotAPI) (any, error) {
				return call(bot.AnswerChatJoinRequestQuery("q", ChatJoinRequestQueryResultApprove))
			}},
		{method: "sendChatJoinRequestWebApp", request: newValues("chat_join_request_query_id", "q", "web_app_url", "https://example.com"),
			call: func(bot *BotAPI) (any, error) {
				return call(bot.SendChatJoinRequestWebApp("q", "https://example.com"))
			}},
		{method: "editEphemeralMessageText", request: newValues("chat_id", "5", "receiver_user_id", "6", "ephemeral_message_id", "7", "text", "hi"),
			call: func(bot *BotAPI) (any, error) {
				return call(bot.EditEphemeralMessageText(NewEditEphemeralMessageText(5, 6, 7, "hi")))
			}},
		{method: "editEphemeralMessageMedia", request: newValues("chat_id", "5", "receiver_user_id", "6", "ephemeral_message_id", "7", "media", `{"type":"photo","media":"f"}`),
			call: func(bot *BotAPI) (any, error) {
				return call(bot.EditEphemeralMessageMedia(NewEditEphemeralMessageMedia(5, 6, 7, InputMediaPhoto{Type: "photo", Media: "f"})))
			}},
		{method: "editEphemeralMessageCaption", request: newValues("chat_id", "5", "receiver_user_id", "6", "ephemeral_message_id", "7", "caption", "cap"),
			call: func(bot *BotAPI) (any, error) {
				return call(bot.EditEphemeralMessageCaption(NewEditEphemeralMessageCaption(5, 6, 7, "cap")))
			}},
		{method: "editEphemeralMessageReplyMarkup", request: newValues("chat_id", "5", "receiver_user_id", "6", "ephemeral_message_id", "7", "reply_markup", `{"inline_keyboard":[]}`),
			call: func(bot *BotAPI) (any, error) {
				return call(bot.EditEphemeralMessageReplyMarkup(NewEditEphemeralMessageReplyMarkup(5, 6, 7, &InlineKeyboardMarkup{InlineKeyboard: [][]InlineKeyboardButton{}})))
			}},
		{method: "deleteEphemeralMessage", request: newValues("chat_id", "5", "receiver_user_id", "6", "ephemeral_message_id", "7"),
			call: func(bot *BotAPI) (any, error) {
				return call(bot.DeleteEphemeralMessage(NewDeleteEphemeralMessage(5, 6, 7)))
			}},
		{method: "answerCallbackQuery", name: "Send with a true result", want: Message{}, request: newValues("callback_query_id", "c"),
			call: func(bot *BotAPI) (any, error) { return call(bot.Send(AnswerCallbackQueryConfig{CallbackQueryID: "c"})) }},
		{method: "sendAudio", name: "Send existing file", result: `{"message_id":9}`, want: Message{MessageID: 9},
			request: newValues("chat_id", "5", "disable_notification", "false", "audio", "f1"),
			call:    func(bot *BotAPI) (any, error) { return call(bot.Send(NewAudioShare(5, "f1"))) }},
		{method: "sendAudio", name: "Send new file", result: `{"message_id":9}`, want: Message{MessageID: 9},
			request: newValues("chat_id", "5", "disable_notification", "false", "audio", "a.mp3:MP3"),
			call: func(bot *BotAPI) (any, error) {
				return call(bot.Send(NewAudioUpload(5, FileBytes{Name: "a.mp3", Bytes: []byte("MP3")})))
			}},
	} {
		name := tt.name
		if name == "" {
			name = tt.method
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if tt.result == "" {
				tt.result = "true"
			}
			if tt.want == nil {
				tt.want = ok
			}
			bot, recorded := recordingBot(t, tt.result)
			bot.EnableDebug(context.Background())
			got, err := tt.call(bot)
			if err != nil {
				t.Fatal(err)
			}
			assertEqual(t, "Telegram method", recorded.method, tt.method)
			assertEqual(t, "request", recorded.values, tt.request)
			assertEqual(t, "result", got, tt.want)
		})
	}
}

// TestBotAPI_RequestErrors checks failures detected before anything is sent.
func TestBotAPI_RequestErrors(t *testing.T) {
	t.Parallel()
	bot := NewBotAPIWithClient("1:test", &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		t.Errorf("unexpected request to %s", r.URL.Path)
		return nil, errors.New("unexpected request")
	})})
	invalidMarkup := func(file *BaseFile) { file.ReplyMarkup = make(chan int) }
	audio, voice, document := NewAudioUpload(5, nil), NewVoiceUpload(5, nil), NewDocumentUpload(5, nil)
	invalidMarkup(&audio.BaseFile)
	invalidMarkup(&voice.BaseFile)
	invalidMarkup(&document.BaseFile)
	article := NewInlineQueryResultArticle("a", "A", "text")
	article.InputMessageContent = make(chan int)

	for name, tt := range map[string]struct {
		call    func() (any, error)
		wantErr string
	}{
		"set webhook without URL":            {func() (any, error) { return call(bot.SetWebhook(WebhookConfig{})) }, "URL is nil"},
		"set webhook with cert without URL":  {func() (any, error) { return call(bot.SetWebhook(WebhookConfig{Certificate: "cert.pem"})) }, "URL is nil"},
		"set webhook with an empty URL":      {func() (any, error) { return call(bot.SetWebhook(*NewWebhook(""))) }, "URL is empty string"},
		"managed access without user":        {func() (any, error) { return call(bot.SetManagedBotAccessSettings(0, true, nil)) }, "user_id is required"},
		"managed access with too many users": {func() (any, error) { return call(bot.SetManagedBotAccessSettings(1, true, make([]int64, 11))) }, "at most 10 users"},
		"personal messages: two limits":      {func() (any, error) { return call(bot.GetUserPersonalChatMessages(1, 2, 3)) }, "only one limit"},
		"personal messages: no user":         {func() (any, error) { return call(bot.GetUserPersonalChatMessages(0)) }, "user_id is required"},
		"personal messages: limit too low":   {func() (any, error) { return call(bot.GetUserPersonalChatMessages(1, 0)) }, "between 1 and 20"},
		"personal messages: limit too high":  {func() (any, error) { return call(bot.GetUserPersonalChatMessages(1, 21)) }, "between 1 and 20"},
		"guest query without id":             {func() (any, error) { return call(bot.AnswerGuestQuery("", article)) }, "guest_query_id is required"},
		"guest query without result":         {func() (any, error) { return call(bot.AnswerGuestQuery("q", nil)) }, "result is nil"},
		"guest query with an invalid result": {func() (any, error) { return call(bot.AnswerGuestQuery("q", InlineQueryResultArticle{})) }, "invalid inline query result"},
		"guest query that can't be encoded":  {func() (any, error) { return call(bot.AnswerGuestQuery("q", article)) }, "failed to marshal result as JSON"},
		"administrators without chat":        {func() (any, error) { return call(bot.GetChatAdministrators("")) }, "chat_id is required"},
		"administrators with two flags":      {func() (any, error) { return call(bot.GetChatAdministrators("1", true, true)) }, "only one return_bots"},
		"join request without id": {func() (any, error) {
			return call(bot.AnswerChatJoinRequestQuery("", ChatJoinRequestQueryResultApprove))
		}, "chat_join_request_query_id is required"},
		"join request with unknown result":   {func() (any, error) { return call(bot.AnswerChatJoinRequestQuery("q", "maybe")) }, `invalid chat join request result "maybe"`},
		"join request web app without id":    {func() (any, error) { return call(bot.SendChatJoinRequestWebApp("", "https://example.com")) }, "chat_join_request_query_id is required"},
		"join request web app without URL":   {func() (any, error) { return call(bot.SendChatJoinRequestWebApp("q", "")) }, "web_app_url is required"},
		"send invalid message":               {func() (any, error) { return call(bot.Send(LeaveChatConfig{})) }, ErrNoChatID.Error()},
		"custom message that is invalid":     {func() (any, error) { return nil, bot.SendCustomMessage(context.Background(), LeaveChatConfig{}, nil) }, ErrNoChatID.Error()},
		"audio with invalid reply markup":    {func() (any, error) { return call(bot.Send(audio)) }, "failed to marshal reply_markup"},
		"voice with invalid reply markup":    {func() (any, error) { return call(bot.Send(voice)) }, "failed to marshal reply_markup"},
		"document with invalid reply markup": {func() (any, error) { return call(bot.Send(document)) }, "failed to marshal reply_markup"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := tt.call()
			assertErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestBotAPI_ResponseErrors(t *testing.T) {
	t.Parallel()
	const undecodable = `{"ok":true,"result":[[]]}`
	transportErr := errors.New("connection reset")

	calls := map[string]func(bot *BotAPI) (any, error){
		"request result": func(bot *BotAPI) (any, error) { return call(bot.GetMe()) },
		"file URL":       func(bot *BotAPI) (any, error) { return call(bot.GetFileDirectURL("f")) },
		"message":        func(bot *BotAPI) (any, error) { return call(bot.Send(NewMessage(5, "hi"))) },
		"uploaded file":  func(bot *BotAPI) (any, error) { return call(bot.Send(NewVoiceUpload(5, FileBytes{Name: "v"}))) },
		"custom result type": func(bot *BotAPI) (any, error) {
			return nil, bot.SendCustomMessage(context.Background(), NewMessage(5, "hi"), new(User))
		},
	}
	for name, tryCall := range calls {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Run("undecodable result", func(t *testing.T) {
				if got, err := tryCall(testBotWithResponse("1:test", http.StatusOK, undecodable)); err == nil {
					t.Errorf("error = nil, result = %#v", got)
				}
			})
			t.Run("transport error", func(t *testing.T) {
				bot := NewBotAPIWithClient("1:test", &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
					return nil, transportErr
				})})
				if _, err := tryCall(bot); !errors.Is(err, transportErr) {
					t.Errorf("error = %v, want %v", err, transportErr)
				}
			})
		})
	}

	t.Run("forbidden", func(t *testing.T) {
		t.Parallel()
		_, err := testBotWithResponse("1:test", http.StatusForbidden, "{}").MakeRequest("sendMessage", nil)
		var forbidden *ErrAPIForbidden
		if !errors.As(err, &forbidden) || !forbidden.IsForbidden() {
			t.Fatalf("error = %v, want ErrAPIForbidden", err)
		}
		assertEqual(t, "error text", err.Error(), "forbidden")
	})
	t.Run("ok response with an error code", func(t *testing.T) {
		t.Parallel()
		_, err := testBotWithResponse("1:test", http.StatusOK, `{"ok":true,"error_code":7}`).Send(NewMessage(5, "hi"))
		var response APIResponse
		if !errors.As(err, &response) || response.ErrorCode != 7 {
			t.Fatalf("error = %v, want APIResponse with code 7", err)
		}
	})
	t.Run("upload response is not JSON", func(t *testing.T) {
		t.Parallel()
		if _, err := testBotWithResponse("1:test", http.StatusOK, "<html>").UploadFile("sendVoice", nil, "voice", FileBytes{Name: "v"}); err == nil {
			t.Fatal("error = nil")
		}
	})
}

func TestMakeRequest_RetriesOnceAfterDeadline(t *testing.T) {
	t.Parallel()
	const notModified = `{"ok":false,"error_code":400,"description":"Bad Request: message is not modified"}`
	deadline := errors.New("DEADLINE_EXCEEDED")
	newBot := func(attempts *int, bodies ...string) *BotAPI {
		return NewBotAPIWithClient("1:test", &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			*attempts++
			body := bodies[*attempts-1]
			if body == "" {
				return nil, deadline
			}
			return jsonResponse(body), nil
		})})
	}

	t.Run("second attempt finds the first one was applied", func(t *testing.T) {
		var attempts int
		resp, err := newBot(&attempts, "", notModified).MakeRequest("editMessageText", nil)
		if err != nil {
			t.Fatal(err)
		}
		assertEqual(t, "attempts", attempts, 2)
		assertEqual(t, "error code", resp.ErrorCode, 400)
	})
	t.Run("message can't be decoded from it", func(t *testing.T) {
		var attempts int
		_, err := newBot(&attempts, "", notModified).Send(NewMessage(5, "hi"))
		assertErrorContains(t, err, "message is not modified")
	})
	t.Run("not modified without a deadline is an error", func(t *testing.T) {
		var attempts int
		bot := newBot(&attempts, notModified)
		bot.EnableDebug(context.Background())
		_, err := bot.MakeRequest("editMessageText", nil)
		assertErrorContains(t, err, "error code 400")
		assertEqual(t, "attempts", attempts, 1)
	})
	t.Run("gives up after two attempts", func(t *testing.T) {
		var attempts int
		_, err := newBot(&attempts, "", "", "").MakeRequest("editMessageText", nil)
		if !errors.Is(err, deadline) {
			t.Fatalf("error = %v, want %v", err, deadline)
		}
		assertEqual(t, "attempts", attempts, 2)
	})
}

func TestUploadFile_Sources(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "voice.ogg")
	if err := os.WriteFile(path, []byte("OGG"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, tt := range map[string]struct {
		file    any
		want    string
		wantErr string
	}{
		"path":                 {file: path, want: "voice.ogg:OGG"},
		"reader":               {file: FileReader{Name: "r.ogg", Reader: strings.NewReader("OGG"), Size: 3}, want: "r.ogg:OGG"},
		"reader without size":  {file: FileReader{Name: "r.ogg", Reader: strings.NewReader("OGG"), Size: -1}, want: "r.ogg:OGG"},
		"missing path":         {file: path + ".missing", wantErr: "no such file"},
		"failing reader":       {file: FileReader{Reader: iotest.ErrReader(errors.New("bad disk")), Size: -1}, wantErr: "bad disk"},
		"unsupported type":     {file: 42, wantErr: ErrBadFileType.Error()},
		"unsupported nil file": {file: nil, wantErr: ErrBadFileType.Error()},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			bot, recorded := recordingBot(t, "true")
			_, err := bot.UploadFile("sendVoice", map[string]string{"chat_id": "5"}, "voice", tt.file)
			assertErrorContains(t, err, tt.wantErr)
			if tt.wantErr == "" {
				assertEqual(t, "request", recorded.values, newValues("chat_id", "5", "voice", tt.want))
			}
		})
	}
	t.Run("invalid endpoint", func(t *testing.T) {
		t.Parallel()
		bot, _ := recordingBot(t, "true")
		_, err := bot.UploadFile("bad\nendpoint", nil, "voice", FileBytes{Name: "v"})
		var urlErr *url.Error
		if !errors.As(err, &urlErr) {
			t.Fatalf("error = %v, want url.Error", err)
		}
		assertDoesNotContainPrivateValues(t, err.Error(), bot.Token)
	})
	t.Run("file that can't be opened", func(t *testing.T) {
		t.Parallel()
		socket := filepath.Join(t.TempDir(), "s")
		listener, err := net.Listen("unix", socket)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = listener.Close() }()
		bot, _ := recordingBot(t, "true")
		_, err = bot.UploadFile("sendVoice", nil, "voice", socket)
		var pathErr *os.PathError
		if !errors.As(err, &pathErr) || pathErr.Op != "open" {
			t.Fatalf("error = %v, want a failure to open the file", err)
		}
	})
}

func TestGetUpdatesChan(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var offsets []string
		var requestedAt []time.Duration
		start := time.Now()
		responses := []string{
			"",
			`{"ok":true,"result":[{"update_id":3},{"update_id":5},{"update_id":6}]}`,
			`{"ok":true,"result":[]}`,
		}
		bot := NewBotAPIWithClient("1:test", &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if len(responses) == 0 {
				runtime.Goexit() // The polling goroutine never ends by itself
			}
			_ = r.ParseForm()
			offsets = append(offsets, r.PostForm.Get("offset"))
			requestedAt = append(requestedAt, time.Since(start))
			body := responses[0]
			responses = responses[1:]
			if body == "" {
				return nil, errors.New("temporary failure")
			}
			return jsonResponse(body), nil
		})})

		updates, err := bot.GetUpdatesChan(NewUpdate(5))
		if err != nil {
			t.Fatal(err)
		}
		assertEqual(t, "1st update", (<-updates).UpdateID, 5) // Update 3 is stale
		assertEqual(t, "2nd update", (<-updates).UpdateID, 6)
		synctest.Wait()
		assertEqual(t, "offsets", offsets, []string{"5", "5", "7"})
		assertEqual(t, "retry timing", requestedAt, []time.Duration{0, 3 * time.Second, 3 * time.Second})
	})
}

func TestListenForWebhook(t *testing.T) {
	pattern := "/" + strings.ReplaceAll(t.TempDir(), "/", "_") // http.DefaultServeMux panics on a repeated pattern
	updates := NewBotAPI("1:test").ListenForWebhook(pattern)
	for _, body := range []string{"not JSON", `{"update_id":12}`} {
		http.DefaultServeMux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, pattern, strings.NewReader(body)))
	}
	assertEqual(t, "number of updates", len(updates), 1)
	assertEqual(t, "update ID", (<-updates).UpdateID, 12)
}

func TestBotAPI_IsMessageToMe(t *testing.T) {
	t.Parallel()
	bot := &BotAPI{Self: User{UserName: "mybot"}}
	assertEqual(t, "mentioned", bot.IsMessageToMe(Message{Text: "hey @mybot!"}), true)
	assertEqual(t, "not mentioned", bot.IsMessageToMe(Message{Text: "hey mybot!"}), false)
}
