package tgbotapi

import (
	"fmt"
	"net/url"
)

// MessageDraftConfig streams a temporary text preview while a response is generated.
// Text may be empty to display Telegram's native “Thinking…” placeholder.
type MessageDraftConfig struct {
	ChatID          int64           `json:"chat_id"`
	MessageThreadID int64           `json:"message_thread_id,omitempty"`
	DraftID         int64           `json:"draft_id"`
	Text            string          `json:"text,omitempty"`
	ParseMode       string          `json:"parse_mode,omitempty"`
	Entities        []MessageEntity `json:"entities,omitempty"`
}

func (v MessageDraftConfig) Values() (url.Values, error) {
	if v.ChatID == 0 {
		return nil, fmt.Errorf("chat_id is required")
	}
	if v.DraftID == 0 {
		return nil, fmt.Errorf("draft_id must be non-zero")
	}
	params := newRequestParams()
	params.addInt("chat_id", v.ChatID)
	params.addNonZero("message_thread_id", v.MessageThreadID)
	params.addInt("draft_id", v.DraftID)
	// text is intentionally always included: an empty value requests Telegram's
	// native Thinking placeholder.
	params.add("text", v.Text)
	params.addString("parse_mode", v.ParseMode)
	if len(v.Entities) > 0 {
		params.addJSON("entities", v.Entities)
	}
	return params.Values()
}

func (MessageDraftConfig) TelegramMethod() string {
	return "sendMessageDraft"
}

var _ Sendable = MessageDraftConfig{}
