package tgbotapi

import "net/url"

// LivePhotoConfig contains information about a sendLivePhoto request.
//
// https://core.telegram.org/bots/api#sendlivephoto
type LivePhotoConfig struct {
	BaseChat

	// LivePhoto should be PhotoUrl, FileID or InputFile
	Photo                 Photo  `json:"live_photo"`
	Caption               string `json:"caption,omitempty"`
	ParseMode             string `json:"parse_mode,omitempty"`
	ShowCaptionAboveMedia bool   `json:"show_caption_above_media,omitempty"`
	HasSpoiler            bool   `json:"has_spoiler,omitempty"`
}

// Values returns url.Values representation of LivePhotoConfig.
func (v LivePhotoConfig) Values() (url.Values, error) {
	values, _ := v.BaseChat.Values()
	return photoValues(values, "live_photo", v.Photo, v.Caption, v.ShowCaptionAboveMedia, v.HasSpoiler)
}

// TelegramMethod returns Telegram API method name for sending a LivePhoto.
func (LivePhotoConfig) TelegramMethod() string {
	return "sendLivePhoto"
}
