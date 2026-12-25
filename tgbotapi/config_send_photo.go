package tgbotapi

import (
	"fmt"
	"net/url"
)

// PhotoConfig contains information about a SendPhoto request.
type PhotoConfig struct {
	BaseChat

	// Photo should be PhotoUrl, FileID or InputFile
	Photo                 Photo  `json:"photo"`
	Caption               string `json:"caption,omitempty"`
	ParseMode             string `json:"parse_mode,omitempty"`
	ShowCaptionAboveMedia bool   `json:"show_caption_above_media,omitempty"`
	HasSpoiler            bool   `json:"has_spoiler,omitempty"`
}

type Photo interface {
	PhotoType() PhotoType
}

type PhotoUrl string

func (PhotoUrl) PhotoType() PhotoType {
	return PhotoTypeUrl
}

type FileID string

func (FileID) PhotoType() PhotoType {
	return PhotoTypeFileID
}

type PhotoType int

const (
	PhotoTypeInputFile PhotoType = 1
	PhotoTypeFileID    PhotoType = 2
	PhotoTypeUrl       PhotoType = 3
)

// Values returns url.Values representation of PhotoConfig.
func (v PhotoConfig) Values() (url.Values, error) {
	values, _ := v.BaseChat.Values()
	return photoValues(values, "photo", v.Photo, v.Caption, v.ShowCaptionAboveMedia, v.HasSpoiler)
}

// TelegramMethod returns Telegram API method name for sending Photo.
func (PhotoConfig) TelegramMethod() string {
	return "sendPhoto"
}

// photoValues adds the parameters shared by sendPhoto and sendLivePhoto.
func photoValues(
	values url.Values, photoParamName string, photo Photo, caption string, showCaptionAboveMedia, hasSpoiler bool,
) (url.Values, error) {
	params := &requestParams{values: values}
	switch photo := photo.(type) {
	case nil:
		return values, fmt.Errorf("%s is required", photoParamName)
	case PhotoUrl:
		params.add(photoParamName, string(photo))
	case FileID:
		params.add(photoParamName, string(photo))
	default:
		return values, fmt.Errorf("not implemented yet for photo type: %v", photo.PhotoType())
	}
	params.addString("caption", caption)
	params.addTrue("show_caption_above_media", showCaptionAboveMedia)
	params.addTrue("has_spoiler", hasSpoiler)
	return params.Values()
}
