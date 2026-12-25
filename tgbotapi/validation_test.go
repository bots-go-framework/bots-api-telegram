package tgbotapi

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/bots-go-framework/bots-go-core/botkb"
)

type validator interface{ Validate() error }

type validationCase struct {
	value validator
	want  string // substring of the expected error, empty when the value is valid
}

func testValidation(t *testing.T, cases map[string]validationCase) {
	t.Helper()
	t.Parallel()
	for name, tt := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assertErrorContains(t, tt.value.Validate(), tt.want)
		})
	}
}

// mutated returns a copy of the valid fixture with one thing changed.
func mutated[T any](valid T, mutate func(v *T)) T {
	mutate(&valid)
	return valid
}

func TestKeyboards_Validate(t *testing.T) {
	query := "q"
	button := func(mutate func(b *InlineKeyboardButton)) validator {
		return &InlineKeyboardMarkup{InlineKeyboard: [][]InlineKeyboardButton{{mutated(InlineKeyboardButton{Text: "T"}, mutate)}}}
	}
	testValidation(t, map[string]validationCase{
		"url":                 {button(func(b *InlineKeyboardButton) { b.URL = "https://u" }), ""},
		"callback data":       {button(func(b *InlineKeyboardButton) { b.CallbackData = strings.Repeat("x", 64) }), ""},
		"web app":             {button(func(b *InlineKeyboardButton) { b.WebApp = &WebAppInfo{Url: "https://u"} }), ""},
		"login url":           {button(func(b *InlineKeyboardButton) { b.LoginUrl = &LoginUrl{Url: "https://u"} }), ""},
		"switch inline":       {button(func(b *InlineKeyboardButton) { b.SwitchInlineQuery = &query }), ""},
		"switch current chat": {button(func(b *InlineKeyboardButton) { b.SwitchInlineQueryCurrentChat = &query }), ""},
		"switch chosen chat":  {button(func(b *InlineKeyboardButton) { b.SwitchInlineQueryChosenChat = &SwitchInlineQueryChosenChat{} }), ""},
		"game":                {button(func(b *InlineKeyboardButton) { b.CallbackGame = &CallbackGame{} }), ""},
		"pay":                 {button(func(b *InlineKeyboardButton) { b.Pay = true }), ""},
		"copy text":           {button(func(b *InlineKeyboardButton) { b.CopyText = &CopyTextButton{Text: "c"} }), ""},

		"no action":           {button(func(*InlineKeyboardButton) {}), "exactly one of the optional fields"},
		"two actions":         {button(func(b *InlineKeyboardButton) { b.URL, b.CallbackData = "https://u", "d" }), "got: url, callback_data"},
		"pay and url":         {button(func(b *InlineKeyboardButton) { b.URL, b.Pay = "https://u", true }), "got: url, pay"},
		"bad style":           {button(func(b *InlineKeyboardButton) { b.Style = "pink" }), `invalid button style "pink"`},
		"long callback data":  {button(func(b *InlineKeyboardButton) { b.CallbackData = strings.Repeat("x", 65) }), "callback_data is too long, must be less than 64 bytes, got 65"},
		"web app without url": {button(func(b *InlineKeyboardButton) { b.WebApp = &WebAppInfo{} }), "WebAppInfo is invalid: url is empty"},
		"login without url":   {button(func(b *InlineKeyboardButton) { b.LoginUrl = &LoginUrl{} }), "LoginUrl is invalid: url is empty"},
		"login bot with space": {button(func(b *InlineKeyboardButton) {
			b.LoginUrl = &LoginUrl{Url: "https://u", BotUsername: " bot"}
		}), "bot_username must not have leading or trailing spaces"},
		"copy empty text": {button(func(b *InlineKeyboardButton) { b.CopyText = &CopyTextButton{} }), "invalid field CopyText: text is empty"},

		"chosen chat":                 {SwitchInlineQueryChosenChat{}, ""},
		"callback game":               {CallbackGame{}, ""},
		"reply button":                {&KeyboardButton{Text: "T"}, ""},
		"reply button without text":   {&KeyboardButton{}, "requires 'text' field"},
		"reply button with bad style": {&KeyboardButton{Text: "T", Style: "pink"}, `invalid button style "pink"`},
		"results button":              {InlineQueryResultsButton{Text: "T", StartParameter: "s"}, ""},
		"results button without text": {InlineQueryResultsButton{}, "Text is empty"},
		"results button, two actions": {InlineQueryResultsButton{Text: "T", WebApp: &WebAppInfo{}, StartParameter: "s"}, "more than one field populated"},
		"no command scope":            {(*BotCommandScope)(nil), ""},
		"command scope":               {&BotCommandScope{Type: BotCommandScopeChatMember, ChatID: "@g", UserID: 5}, ""},
		"entity":                      {&bold[0], ""},
		"entity without type":         {&MessageEntity{Length: 1}, "Type is empty"},
		"entity with negative offset": {&MessageEntity{Type: "bold", Offset: -1, Length: 1}, "Offset is negative"},
		"entity without length":       {&MessageEntity{Type: "bold"}, "Length is not positive"},
	})
}

func TestInputMessageContent_Validate(t *testing.T) {
	text := InputTextMessageContent{MessageText: "T", ParseMode: "HTML", Entities: bold}
	venue := InputVenueMessageContent{Title: "T", Address: "A"}
	contact := InputContactMessageContent{PhoneNumber: "+1", FirstName: "Ann"}
	testValidation(t, map[string]validationCase{
		"text":                 {text, ""},
		"no text":              {mutated(text, func(v *InputTextMessageContent) { v.MessageText = "" }), "MessageText is empty"},
		"unknown parse mode":   {mutated(text, func(v *InputTextMessageContent) { v.ParseMode = "RTF" }), "ParseMode is not"},
		"bad entity":           {mutated(text, func(v *InputTextMessageContent) { v.Entities = []MessageEntity{bold[0], {}} }), "invalid entities[1]: "},
		"location":             {InputLocationMessageContent{}, ""},
		"venue":                {venue, ""},
		"venue, no title":      {mutated(venue, func(v *InputVenueMessageContent) { v.Title = "" }), "title is empty"},
		"venue, no address":    {mutated(venue, func(v *InputVenueMessageContent) { v.Address = "" }), "address is empty"},
		"contact":              {contact, ""},
		"contact, no phone":    {mutated(contact, func(v *InputContactMessageContent) { v.PhoneNumber = "" }), "phone_number is empty"},
		"contact, no name":     {mutated(contact, func(v *InputContactMessageContent) { v.FirstName = "" }), "first_name is empty"},
		"rich message":         {InputRichMessageContent{RichMessage: InputRichMessage{HTML: "x"}}, ""},
		"rich message, 2 ways": {InputRichMessageContent{RichMessage: InputRichMessage{HTML: "x", Markdown: "x"}}, "only one of HTML, Markdown, or Blocks"},
	})
}

func TestInlineQueryResults_Validate(t *testing.T) {
	base := func(resultType InlineQueryResultType) InlineQueryResultBase {
		return InlineQueryResultBase{Type: resultType, ID: "id"}
	}
	article := func(mutate func(b *InlineQueryResultBase)) validator {
		return InlineQueryResultArticle{InlineQueryResultBase: mutated(base(InlineQueryResultTypeArticle), mutate)}
	}
	sticker := InlineQueryResultCachedSticker{InlineQueryResultBase: base(InlineQueryResultTypeSticker), InputMessageContent: InputTextMessageContent{MessageText: "T"}}
	game := InlineQueryResultGame{InlineQueryResultBase: base(InlineQueryResultTypeGame)}
	badKeyboard := &InlineKeyboardMarkup{InlineKeyboard: [][]InlineKeyboardButton{{{Text: "no action"}}}}

	cases := map[string]validationCase{
		"base":                   {base("any"), "should be implemented in child struct"},
		"without ID":             {article(func(b *InlineQueryResultBase) { b.ID = "" }), "ID is empty"},
		"long ID":                {article(func(b *InlineQueryResultBase) { b.ID = strings.Repeat("x", 65) }), "ID length is 65"},
		"title with spaces":      {article(func(b *InlineQueryResultBase) { b.Title = " T" }), "leading or trailing white spaces"},
		"valid keyboard":         {article(func(b *InlineQueryResultBase) { b.ReplyMarkup = keyboard }), ""},
		"invalid keyboard":       {article(func(b *InlineQueryResultBase) { b.ReplyMarkup = badKeyboard }), "invalid InlineQueryResultBase.ReplyMarkup: "},
		"sticker with title":     {mutated(sticker, func(v *InlineQueryResultCachedSticker) { v.Title = "T" }), "Title should be empty"},
		"sticker, empty content": {mutated(sticker, func(v *InlineQueryResultCachedSticker) { v.InputMessageContent = InputTextMessageContent{} }), "invalid InlineQueryResultCachedSticker.InputMessageContent: "},
		"game with title":        {mutated(game, func(v *InlineQueryResultGame) { v.Title = "T" }), "Title should be empty"},
	}
	// Every result accepts only its own type.
	for resultType, newResult := range map[InlineQueryResultType]func(InlineQueryResultBase) InlineQueryResult{
		InlineQueryResultTypeArticle: func(b InlineQueryResultBase) InlineQueryResult {
			return InlineQueryResultArticle{InlineQueryResultBase: b}
		},
		InlineQueryResultTypePhoto: func(b InlineQueryResultBase) InlineQueryResult {
			return InlineQueryResultPhoto{InlineQueryResultBase: b}
		},
		InlineQueryResultTypeGIF: func(b InlineQueryResultBase) InlineQueryResult { return InlineQueryResultGIF{InlineQueryResultBase: b} },
		InlineQueryResultTypeMpeg4Gif: func(b InlineQueryResultBase) InlineQueryResult {
			return InlineQueryResultMPEG4GIF{InlineQueryResultBase: b}
		},
		InlineQueryResultTypeVideo: func(b InlineQueryResultBase) InlineQueryResult {
			return InlineQueryResultVideo{InlineQueryResultBase: b}
		},
		InlineQueryResultTypeAudio: func(b InlineQueryResultBase) InlineQueryResult {
			return InlineQueryResultAudio{InlineQueryResultBase: b}
		},
		InlineQueryResultTypeVoice: func(b InlineQueryResultBase) InlineQueryResult {
			return InlineQueryResultVoice{InlineQueryResultBase: b}
		},
		InlineQueryResultTypeDocument: func(b InlineQueryResultBase) InlineQueryResult {
			return InlineQueryResultDocument{InlineQueryResultBase: b}
		},
		InlineQueryResultTypeLocation: func(b InlineQueryResultBase) InlineQueryResult {
			return InlineQueryResultLocation{InlineQueryResultBase: b}
		},
		InlineQueryResultTypeVenue: func(b InlineQueryResultBase) InlineQueryResult {
			return InlineQueryResultVenue{InlineQueryResultBase: b}
		},
		InlineQueryResultTypeContact: func(b InlineQueryResultBase) InlineQueryResult {
			return InlineQueryResultContact{InlineQueryResultBase: b}
		},
		InlineQueryResultTypeGame: func(b InlineQueryResultBase) InlineQueryResult {
			return InlineQueryResultGame{InlineQueryResultBase: b}
		},
		InlineQueryResultTypeSticker: func(b InlineQueryResultBase) InlineQueryResult {
			return mutated(sticker, func(v *InlineQueryResultCachedSticker) { v.InlineQueryResultBase = b })
		},
	} {
		result := newResult(base(resultType))
		assertEqual(t, "type", result.GetType(), resultType)
		assertEqual(t, "ID", result.GetID(), "id")
		cases[string(resultType)] = validationCase{result, ""}
		cases[string(resultType)+" of another type"] = validationCase{newResult(base("other")), "expected to have type=" + string(resultType) + ", got: other"}
	}
	assertEqual(t, "title", InlineQueryResultBase{Title: "T"}.GetTitle(), "T")
	testValidation(t, cases)
}

func TestRichText_Validate(t *testing.T) {
	text := &RichText{PlainText: "x"}
	invalid := RichText{Type: "unknown"}
	dateTime := RichText{Type: RichTextTypeDateTime, Text: text, DateTimeFormat: "wDT"}
	date := func(fallback RichText) RichText {
		return mutated(dateTime, func(v *RichText) { v.Text = &fallback })
	}
	bytes := func(n int) string { return strings.Repeat("a", n) }

	cases := map[string]validationCase{
		"plain":                  {*text, ""},
		"list":                   {RichText{Items: []RichText{*text}}, ""},
		"plain and list":         {RichText{PlainText: "x", Items: []RichText{}}, "plain text and item array are mutually exclusive"},
		"invalid list item":      {RichText{Items: []RichText{*text, invalid}}, `items[1]: unknown rich text type "unknown"`},
		"object with plain text": {RichText{Type: RichTextTypeBold, PlainText: "x"}, "can't also contain plain text or items"},
		"date format":            {mutated(dateTime, func(v *RichText) { v.DateTimeFormat = "x" }), `date_time_format must match r|w?[dD]?[tT]?, got "x"`},
		"date, list fits":        {date(RichText{Items: []RichText{{PlainText: bytes(15)}, {PlainText: bytes(16)}}}), ""},
		"date, long list":        {date(RichText{Items: []RichText{{PlainText: bytes(16)}, {PlainText: bytes(16)}}}), "got 32"},
		"date, long emoji":       {date(RichText{Type: RichTextTypeCustomEmoji, CustomEmojiID: "1", AlternativeText: bytes(40)}), "got 40"},
		"date, long expression":  {date(RichText{Type: RichTextTypeMathematicalExpression, Expression: bytes(41)}), "got 41"},
		"date, anchor is hidden": {date(RichText{Type: RichTextTypeAnchor, Name: bytes(42)}), ""},
		"date, long nested text": {date(RichText{Type: RichTextTypeBold, Text: &RichText{PlainText: bytes(43)}}), "got 43"},
		"emoji without a code":   {RichText{Type: RichTextTypeCustomEmoji, CustomEmojiID: "1"}, "custom_emoji_id and alternative_text are required"},
		"anchor link to the top": {RichText{Type: RichTextTypeAnchorLink, Text: text}, ""},
	}
	// Types that decorate a text, with the attribute they require besides it.
	for richTextType, tt := range map[string]struct {
		set  func(v *RichText)
		want string
	}{
		RichTextTypeDateTime:       {func(v *RichText) { v.DateTimeFormat = "r" }, ""},
		RichTextTypeBold:           {nil, ""},
		RichTextTypeAnchorLink:     {nil, ""},
		RichTextTypeTextMention:    {func(v *RichText) { v.User = &User{ID: 1} }, "user is required"},
		RichTextTypeUrl:            {func(v *RichText) { v.URL = "u" }, "url is required"},
		RichTextTypeEmailAddress:   {func(v *RichText) { v.EmailAddress = "e" }, "email_address is required"},
		RichTextTypePhoneNumber:    {func(v *RichText) { v.PhoneNumber = "p" }, "phone_number is required"},
		RichTextTypeBankCardNumber: {func(v *RichText) { v.BankCardNumber = "b" }, "bank_card_number is required"},
		RichTextTypeMention:        {func(v *RichText) { v.Username = "u" }, "username is required"},
		RichTextTypeHashtag:        {func(v *RichText) { v.Hashtag = "h" }, "hashtag is required"},
		RichTextTypeCashtag:        {func(v *RichText) { v.Cashtag = "c" }, "cashtag is required"},
		RichTextTypeBotCommand:     {func(v *RichText) { v.BotCommand = "b" }, "bot_command is required"},
		RichTextTypeReference:      {func(v *RichText) { v.Name = "n" }, "name is required"},
		RichTextTypeReferenceLink:  {func(v *RichText) { v.ReferenceName = "r" }, "reference_name is required"},
	} {
		valid := RichText{Type: richTextType, Text: text}
		if tt.set != nil {
			if tt.want != "" {
				cases[richTextType+" without attribute"] = validationCase{valid, tt.want}
			}
			tt.set(&valid)
		}
		cases[richTextType] = validationCase{valid, ""}
		cases[richTextType+" without text"] = validationCase{mutated(valid, func(v *RichText) { v.Text = nil }), "text is required for rich text type"}
	}
	for richTextType, tt := range map[string]struct {
		valid RichText
		want  string
	}{
		RichTextTypeMathematicalExpression: {RichText{Type: RichTextTypeMathematicalExpression, Expression: "e"}, "expression is required"},
		RichTextTypeAnchor:                 {RichText{Type: RichTextTypeAnchor, Name: "n"}, "name is required"},
	} {
		cases[richTextType] = validationCase{tt.valid, ""}
		cases[richTextType+" without attribute"] = validationCase{RichText{Type: richTextType}, tt.want}
	}
	testValidation(t, cases)
}

func TestInputRichBlock_Validate(t *testing.T) {
	text := &RichText{PlainText: "x"}
	invalid := &RichText{Type: "unknown"}
	const invalidText = `unknown rich text type "unknown"`
	paragraph := InputRichBlock{Type: RichBlockTypeParagraph, Text: text}
	children := []InputRichBlock{paragraph}

	// One valid block per type, the starting point for the invalid ones.
	valid := map[string]InputRichBlock{
		RichBlockTypeParagraph:              paragraph,
		RichBlockTypeSectionHeading:         {Type: RichBlockTypeSectionHeading, Text: text, Size: 6},
		RichBlockTypePullQuotation:          {Type: RichBlockTypePullQuotation, Text: text, Credit: text},
		RichBlockTypeDivider:                {Type: RichBlockTypeDivider},
		RichBlockTypeMathematicalExpression: {Type: RichBlockTypeMathematicalExpression, Expression: "e"},
		RichBlockTypeAnchor:                 {Type: RichBlockTypeAnchor, Name: "n"},
		RichBlockTypeList:                   {Type: RichBlockTypeList, Items: []InputRichBlockListItem{{Blocks: children, HasCheckbox: true, IsChecked: true, Type: "a"}}},
		RichBlockTypeBlockQuotation:         {Type: RichBlockTypeBlockQuotation, Blocks: children},
		RichBlockTypeTable:                  {Type: RichBlockTypeTable, Cells: [][]RichBlockTableCell{{{Text: text, Align: "left", Valign: "top"}, {}}}, TableCaption: text},
		RichBlockTypeDetails:                {Type: RichBlockTypeDetails, Summary: text, Blocks: children},
		RichBlockTypeMap:                    {Type: RichBlockTypeMap, Location: new(Location), Zoom: 24, Width: 200, Height: 10},
		RichBlockTypeAnimation:              {Type: RichBlockTypeAnimation, Animation: &InputMediaAnimation{Type: "animation", Media: "f"}},
		RichBlockTypeAudio:                  {Type: RichBlockTypeAudio, Audio: &InputMediaAudio{Type: "audio", Media: "f"}},
		RichBlockTypePhoto:                  {Type: RichBlockTypePhoto, Photo: &InputMediaPhoto{Type: "photo", Media: "f"}, Caption: &RichBlockCaption{Text: *text, Credit: text}},
		RichBlockTypeVideo:                  {Type: RichBlockTypeVideo, Video: &InputMediaVideo{Type: "video", Media: "f"}},
		RichBlockTypeVoiceNote:              {Type: RichBlockTypeVoiceNote, VoiceNote: &InputMediaVoiceNote{Type: "voice_note", Media: "f"}},
	}
	cases := map[string]validationCase{}
	for blockType, block := range valid {
		cases[blockType] = validationCase{block, ""}
	}
	for name, tt := range map[string]struct {
		blockType string
		mutate    func(b *InputRichBlock)
		want      string
	}{
		"paragraph without text":      {RichBlockTypeParagraph, func(b *InputRichBlock) { b.Text = nil }, "text is required"},
		"paragraph with invalid text": {RichBlockTypeParagraph, func(b *InputRichBlock) { b.Text = invalid }, "text: " + invalidText},
		"heading without text":        {RichBlockTypeSectionHeading, func(b *InputRichBlock) { b.Text = nil }, "text is required"},
		"heading size":                {RichBlockTypeSectionHeading, func(b *InputRichBlock) { b.Size = 7 }, "heading size must be between 1 and 6"},
		"no expression":               {RichBlockTypeMathematicalExpression, func(b *InputRichBlock) { b.Expression = "" }, "expression is required"},
		"anchor without name":         {RichBlockTypeAnchor, func(b *InputRichBlock) { b.Name = "" }, "name is required"},
		"empty list":                  {RichBlockTypeList, func(b *InputRichBlock) { b.Items = nil }, "items are required"},
		"checked without checkbox":    {RichBlockTypeList, func(b *InputRichBlock) { b.Items = []InputRichBlockListItem{{IsChecked: true}} }, "items[0]: is_checked requires has_checkbox"},
		"list label type":             {RichBlockTypeList, func(b *InputRichBlock) { b.Items = []InputRichBlockListItem{{Type: "Z"}} }, `items[0]: invalid label type "Z"`},
		"empty list item":             {RichBlockTypeList, func(b *InputRichBlock) { b.Items = []InputRichBlockListItem{{}} }, "items[0]: blocks are required"},
		"invalid nested block":        {RichBlockTypeBlockQuotation, func(b *InputRichBlock) { b.Blocks = []InputRichBlock{paragraph, {Type: "x"}} }, `blocks[1]: unknown input rich block type "x"`},
		"empty table":                 {RichBlockTypeTable, func(b *InputRichBlock) { b.Cells = nil }, "cells are required"},
		"empty row":                   {RichBlockTypeTable, func(b *InputRichBlock) { b.Cells = [][]RichBlockTableCell{{}} }, "cells[0] must not be empty"},
		"cell text":                   {RichBlockTypeTable, func(b *InputRichBlock) { b.Cells = [][]RichBlockTableCell{{{Text: invalid}}} }, "cells[0][0].text: " + invalidText},
		"cell span":                   {RichBlockTypeTable, func(b *InputRichBlock) { b.Cells = [][]RichBlockTableCell{{{}, {Colspan: -1}}} }, "cells[0][1] spans can't be negative"},
		"cell align":                  {RichBlockTypeTable, func(b *InputRichBlock) { b.Cells = [][]RichBlockTableCell{{{Align: "x"}}} }, `cells[0][0] has invalid align "x"`},
		"cell valign":                 {RichBlockTypeTable, func(b *InputRichBlock) { b.Cells = [][]RichBlockTableCell{{{Valign: "x"}}} }, `cells[0][0] has invalid valign "x"`},
		"table caption":               {RichBlockTypeTable, func(b *InputRichBlock) { b.TableCaption = invalid }, "caption: " + invalidText},
		"details without summary":     {RichBlockTypeDetails, func(b *InputRichBlock) { b.Summary = nil }, "summary is required"},
		"map without location":        {RichBlockTypeMap, func(b *InputRichBlock) { b.Location = nil }, "location is required"},
		"map zoom":                    {RichBlockTypeMap, func(b *InputRichBlock) { b.Zoom = 25 }, "zoom must be between 0 and 24"},
		"map size":                    {RichBlockTypeMap, func(b *InputRichBlock) { b.Width, b.Height = 5001, 5000 }, "total at most 10000"},
		"map ratio":                   {RichBlockTypeMap, func(b *InputRichBlock) { b.Width = 201 }, "ratio must be at most 20"},
		"no animation":                {RichBlockTypeAnimation, func(b *InputRichBlock) { b.Animation = nil }, "animation is required"},
		"no audio":                    {RichBlockTypeAudio, func(b *InputRichBlock) { b.Audio = nil }, "audio is required"},
		"no photo":                    {RichBlockTypePhoto, func(b *InputRichBlock) { b.Photo = nil }, "photo is required"},
		"photo of wrong type":         {RichBlockTypePhoto, func(b *InputRichBlock) { b.Photo = &InputMediaPhoto{Type: "video"} }, `type must be "photo", got "video"`},
		"photo caption":               {RichBlockTypePhoto, func(b *InputRichBlock) { b.Caption = &RichBlockCaption{Text: *invalid} }, "caption.text: " + invalidText},
		"photo caption credit":        {RichBlockTypePhoto, func(b *InputRichBlock) { b.Caption = &RichBlockCaption{Credit: invalid} }, "caption.credit: " + invalidText},
		"no video":                    {RichBlockTypeVideo, func(b *InputRichBlock) { b.Video = nil }, "video is required"},
		"no voice note":               {RichBlockTypeVoiceNote, func(b *InputRichBlock) { b.VoiceNote = nil }, "voice_note is required"},
		"quote credit":                {RichBlockTypePullQuotation, func(b *InputRichBlock) { b.Credit = invalid }, "credit: " + invalidText},
	} {
		cases[name] = validationCase{mutated(valid[tt.blockType], tt.mutate), tt.want}
	}
	testValidation(t, cases)
}

func TestInputRichMessage_Media(t *testing.T) {
	cases := map[string]validationCase{
		"with blocks": {InputRichMessage{Blocks: []InputRichBlock{{Type: RichBlockTypeDivider}}, Media: []InputRichMessageMedia{{}}}, "media can only be referenced by HTML or Markdown"},
		"unsupported": {InputRichMessageMedia{ID: "a", Media: 1}, "unsupported media type int"},
		"missing":     {InputRichMessageMedia{ID: "a"}, "unsupported media type <nil>"},
		"nil pointer": {InputRichMessageMedia{ID: "a", Media: (*InputMediaPhoto)(nil)}, "media is nil"},
		"wrong type":  {InputRichMessageMedia{ID: "a", Media: InputMediaPhoto{Type: "video"}}, `type must be "photo", got "video"`},
		"no file":     {InputRichMessageMedia{ID: "a", Media: &InputMediaPhoto{Type: "photo"}}, "media is required"},
	}
	for name, media := range map[string]any{
		"animation": InputMediaAnimation{Type: "animation", Media: "f"}, "animation pointer": &InputMediaAnimation{Type: "animation", Media: "f"},
		"audio": InputMediaAudio{Type: "audio", Media: "f"}, "video": InputMediaVideo{Type: "video", Media: "f"},
		"voice note": &InputMediaVoiceNote{Type: "voice_note", Media: "f"}, "photo": InputMediaPhoto{Type: "photo", Media: "f"},
	} {
		cases[name] = validationCase{InputRichMessage{HTML: "x", Media: []InputRichMessageMedia{{ID: "a", Media: media}}}, ""}
	}
	testValidation(t, cases)
}

func TestInputPollMedia_MarshalJSON(t *testing.T) {
	t.Parallel()
	const pollOnly, optionOnly = 1, 2
	venue := &Venue{Title: "T", Address: "A", Location: Location{Latitude: 1, Longitude: 2}}
	location := InputMediaLocation{Type: "location", Latitude: 1, Longitude: 2}
	const locationJSON = `{"type":"location","latitude":1,"longitude":2}`
	const venueJSON = `{"type":"venue","latitude":1,"longitude":2,"title":"T","address":"A"}`

	for name, tt := range map[string]struct {
		media   InputPollOptionMedia
		only    int    // which of the two unions accepts the media, both by default
		want    string // JSON
		wantErr string // for both unions, or for the one that doesn't accept it
	}{
		"animation":       {media: InputPollOptionMedia{Input: InputMediaAnimation{Type: "animation", Media: "f"}}, want: `{"type":"animation","media":"f"}`},
		"live photo":      {media: InputPollOptionMedia{Input: &InputMediaLivePhoto{Type: "live_photo", Media: "f"}}, want: `{"type":"live_photo","media":"f"}`},
		"photo":           {media: InputPollOptionMedia{Input: InputMediaPhoto{Type: "photo", Media: "f"}}, want: `{"type":"photo","media":"f"}`},
		"video":           {media: InputPollOptionMedia{Input: InputMediaVideo{Type: "video", Media: "f"}}, want: `{"type":"video","media":"f"}`},
		"location":        {media: InputPollOptionMedia{Input: &location}, want: locationJSON},
		"venue":           {media: InputPollOptionMedia{Input: &InputMediaVenue{Type: "venue", Latitude: 1, Longitude: 2, Title: "T", Address: "A"}}, want: venueJSON},
		"audio":           {media: InputPollOptionMedia{Input: InputMediaAudio{Type: "audio", Media: "f"}}, only: pollOnly, want: `{"type":"audio","media":"f"}`, wantErr: "audio is not valid poll-option media"},
		"document":        {media: InputPollOptionMedia{Input: &InputMediaDocument{Type: "document", Media: "f"}}, only: pollOnly, want: `{"type":"document","media":"f"}`, wantErr: "document is not valid poll-option media"},
		"link":            {media: InputPollOptionMedia{Input: InputMediaLink{Type: "link", URL: "u"}}, only: optionOnly, want: `{"type":"link","url":"u"}`, wantErr: "link is only valid for poll options"},
		"sticker":         {media: InputPollOptionMedia{Input: &InputMediaSticker{Type: "sticker", Media: "f"}}, only: optionOnly, want: `{"type":"sticker","media":"f"}`, wantErr: "sticker is only valid for poll options"},
		"nil pointer":     {media: InputPollOptionMedia{Input: (*InputMediaPhoto)(nil)}, wantErr: "invalid poll media: media is nil"},
		"bad location":    {media: InputPollOptionMedia{Input: InputMediaLocation{}}, wantErr: "location type must be"},
		"bad venue":       {media: InputPollOptionMedia{Input: InputMediaVenue{Type: "venue"}}, wantErr: "venue type, title, and address are required"},
		"unsupported":     {media: InputPollOptionMedia{Input: 1}, wantErr: "unsupported poll media type int"},
		"NaN latitude":    {media: InputPollOptionMedia{Input: InputMediaLocation{Type: "location", Latitude: math.NaN()}}, wantErr: "NaN"},
		"legacy photo":    {media: InputPollOptionMedia{Type: "photo", Media: "f"}, want: `{"type":"photo","media":"f"}`},
		"legacy audio":    {media: InputPollOptionMedia{Type: "audio", Media: "f"}, only: pollOnly, want: `{"type":"audio","media":"f"}`, wantErr: `media type "audio" is not valid for this poll media union`},
		"legacy sticker":  {media: InputPollOptionMedia{Type: "sticker", Media: "f"}, only: optionOnly, want: `{"type":"sticker","media":"f"}`, wantErr: `media type "sticker" is not valid`},
		"legacy location": {media: InputPollOptionMedia{Type: "location", Location: &Location{Latitude: 1, Longitude: 2}}, want: locationJSON},
		"legacy venue":    {media: InputPollOptionMedia{Type: "venue", Venue: venue}, want: venueJSON},
		"legacy link":     {media: InputPollOptionMedia{Type: "link", URL: "u"}, only: optionOnly, want: `{"type":"link","url":"u"}`, wantErr: "link is only valid for poll-option media"},
		"no type":         {wantErr: "poll media type is required"},
		"no file":         {media: InputPollOptionMedia{Type: "photo"}, wantErr: "media is required"},
		"no location":     {media: InputPollOptionMedia{Type: "location"}, wantErr: "location is required"},
		"no venue":        {media: InputPollOptionMedia{Type: "venue"}, wantErr: "venue is required"},
	} {
		check := func(union int, media interface{ MarshalJSON() ([]byte, error) }) {
			t.Run(name, func(t *testing.T) {
				data, err := media.MarshalJSON()
				if tt.want == "" || tt.only != 0 && tt.only != union {
					assertErrorContains(t, err, tt.wantErr)
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				assertEqual(t, "JSON", string(data), tt.want)
			})
		}
		check(pollOnly, InputPollMedia{Input: tt.media.Input, Type: tt.media.Type, Media: tt.media.Media, Location: tt.media.Location, Venue: tt.media.Venue})
		check(optionOnly, tt.media)
	}
	t.Run("legacy link without URL", func(t *testing.T) {
		_, err := InputPollOptionMedia{Type: "link"}.MarshalJSON()
		assertErrorContains(t, err, "url is required")
	})
	assertEqual(t, "option media", NewInputPollOptionMedia(location), InputPollOptionMedia{Input: location})
}

func TestRichJSON_Errors(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		into interface{ UnmarshalJSON([]byte) error }
		data string
		want string
	}{
		"text, string":  {new(RichText), `"x`, "failed to unmarshal RichText plain text"},
		"text, array":   {new(RichText), `[1]`, "failed to unmarshal RichText array"},
		"text, object":  {new(RichText), `{"text":1}`, "failed to unmarshal RichText object"},
		"text, number":  {new(RichText), ` 5 `, "unexpected RichText JSON token: 5"},
		"block":         {new(RichBlock), `[]`, "failed to unmarshal RichBlock"},
		"caption":       {new(RichBlock), `{"type":"photo","caption":5}`, "failed to unmarshal RichBlock.Caption"},
		"table caption": {new(RichBlock), `{"type":"table","caption":5}`, "failed to unmarshal RichBlock.TableCaption"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assertErrorContains(t, tt.into.UnmarshalJSON([]byte(tt.data)), tt.want)
		})
	}
	t.Run("null text", func(t *testing.T) {
		t.Parallel()
		text := RichText{PlainText: "old"}
		assertErrorContains(t, text.UnmarshalJSON([]byte("null")), "")
		assertEqual(t, "text", text, RichText{})
	})
	t.Run("captioned map that can't be encoded", func(t *testing.T) {
		t.Parallel()
		_, err := InputRichBlock{Type: RichBlockTypeMap, Location: &Location{Latitude: math.NaN()}, Caption: &RichBlockCaption{}}.MarshalJSON()
		assertErrorContains(t, err, "NaN")
	})
}

func TestKeyboardTypes(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		keyboard botkb.Keyboard
		want     botkb.KeyboardType
		internal keyboardType
	}{
		{new(ReplyKeyboardMarkup), botkb.KeyboardTypeBottom, "reply_keyboard"},
		{new(ReplyKeyboardHide), botkb.KeyboardTypeHide, "ReplyKeyboardHide"},
		{new(InlineKeyboardMarkup), botkb.KeyboardTypeInline, "InlineKeyboardMarkup"},
		{new(ForceReply), botkb.KeyboardTypeForceReply, ""},
	} {
		assertEqual(t, "keyboard type", tt.keyboard.KeyboardType(), tt.want)
		if keyboard, ok := tt.keyboard.(Keyboard); ok {
			assertEqual(t, "Telegram keyboard type", keyboard.telegramKeyboardType(), tt.internal)
		}
	}
}

func TestKeyboardConstructors(t *testing.T) {
	t.Parallel()
	a, b := NewKeyboardButton("a"), NewKeyboardButton("b")
	assertEqual(t, "contact button", NewKeyboardButtonContact("c"), KeyboardButton{Text: "c", RequestContact: true})
	assertEqual(t, "location button", NewKeyboardButtonLocation("l"), KeyboardButton{Text: "l", RequestLocation: true})
	want := &ReplyKeyboardMarkup{ResizeKeyboard: true, Keyboard: [][]KeyboardButton{{a, b}, {a}}}
	assertEqual(t, "reply keyboard", NewReplyKeyboard(NewKeyboardButtonRow(a, b), NewKeyboardButtonRow(a)), want)
	assertEqual(t, "reply keyboard from strings", NewReplyKeyboardUsingStrings([][]string{{"a", "b"}, {"a"}}), want)
	assertEqual(t, "hide keyboard", NewHideKeyboard(true), &ReplyKeyboardHide{HideKeyboard: true, Selective: true})
	assertEqual(t, "inline URL button", NewInlineKeyboardButtonURL("T", "u"), InlineKeyboardButton{Text: "T", URL: "u"})
	assertEqual(t, "inline keyboard", NewInlineKeyboardMarkup(NewInlineKeyboardRow(NewInlineKeyboardButtonData("T", "D"))), keyboard)
	assertEqual(t, "inline switch button", NewInlineKeyboardButtonSwitchInlineQuery("T", "q"), InlineKeyboardButton{Text: "T", SwitchInlineQuery: new("q")})
	assertEqual(t, "inline current chat button", NewInlineKeyboardButtonSwitchInlineQueryCurrentChat("T", "q"), InlineKeyboardButton{Text: "T", SwitchInlineQueryCurrentChat: new("q")})
	assertEqual(t, "callback", NewCallback("c", "T"), AnswerCallbackQueryConfig{CallbackQueryID: "c", Text: "T"})
	assertEqual(t, "callback with alert", NewCallbackWithAlert("c", "T"), AnswerCallbackQueryConfig{CallbackQueryID: "c", Text: "T", ShowAlert: true})
	assertEqual(t, "callback with URL", NewCallbackWithURL("u"), AnswerCallbackQueryConfig{URL: "u"})
}

func TestUser_Names(t *testing.T) {
	t.Parallel()
	for want, user := range map[string]User{
		"Ann Lee":       {FirstName: "Ann", LastName: "Lee", UserName: "annlee"},
		"Ann (@annlee)": {FirstName: "Ann", UserName: "annlee"},
		"Ann":           {FirstName: "Ann"},
		"Lee (@annlee)": {LastName: "Lee", UserName: "annlee"},
		"Lee":           {LastName: "Lee"},
		"@annlee":       {UserName: "annlee"},
	} {
		assertEqual(t, "full name", user.GetFullName(), want)
	}
	user := User{ID: 5, FirstName: "Ann", LastName: "Lee", UserName: "annlee", LanguageCode: "en"}
	got := []any{user.Platform(), user.GetID(), user.GetIDInt64(), user.GetFirstName(), user.GetLastName(), user.GetUserName(), user.GetLanguage()}
	assertEqual(t, "user", got, []any{"telegram", int64(5), int64(5), "Ann", "Lee", "annlee", "en"})
}

func TestSmallAccessors(t *testing.T) {
	t.Parallel()
	assertEqual(t, "member is a bot", ChatMember{MemberUser: &User{IsBot: true}}.IsBotUser(), true)
	assertEqual(t, "legacy member is a bot", ChatMember{IsBot: true}.IsBotUser(), true)
	assertEqual(t, "member is a human", ChatMember{IsBot: true, MemberUser: &User{}}.IsBotUser(), false)

	assertEqual(t, "message ID", (&Message{MessageID: 12}).GetMessageID(), "12")
	assertEqual(t, "command addressed to a bot", (&Message{Text: "/start@mybot now"}).Command(), "start")
	assertEqual(t, "arguments without a command", (&Message{Text: "hi all"}).CommandArguments(), "")
	assertEqual(t, "missing arguments", (&Message{Text: "/start"}).CommandArguments(), "")
	assertEqual(t, "photo size", (&PhotoSize{FileID: "f", Width: 1, Height: 2, FileSize: 3}).String(), "f@1x2:3bytes")

	assertEqual(t, "user origin", MessageOriginUser{}.MessageOriginType(), MessageOriginTypeUser)
	assertEqual(t, "hidden user origin", MessageOriginHiddenUser{}.MessageOriginType(), MessageOriginTypeHiddenUser)
	assertEqual(t, "file ID", FileID("f").PhotoType(), PhotoTypeFileID)
	assertEqual(t, "photo URL", PhotoUrl("u").PhotoType(), PhotoTypeUrl)

	assertEqual(t, "failure", APIResponse{ErrorCode: 7, Description: "d"}.Error(), "APIResponse{Ok: false, ErrorCode: 7, Description: d}")
	assertEqual(t, "empty response", APIResponse{}.Error(), "")

	entityURL, err := (&MessageEntity{URL: "https://example.com/x"}).ParseURL()
	assertErrorContains(t, err, "")
	assertEqual(t, "entity URL host", entityURL.Host, "example.com")
	if _, err = (&MessageEntity{}).ParseURL(); !errors.Is(err, ErrBadURL) {
		t.Errorf("error = %v, want %v", err, ErrBadURL)
	}
}

func TestOwnedGifts(t *testing.T) {
	t.Parallel()
	sender := &User{ID: 5}
	base := ownedGift{OwnedGiftID: "g", SenderUser: sender, SendDate: 7, IsSaved: true}
	for want, gift := range map[OwnedGiftType]OwnedGift{
		OwnedGiftTypeRegular: &OwnedGiftRegular{ownedGift: base},
		OwnedGiftTypeUnique:  &OwnedGiftUnique{ownedGift: base},
	} {
		got := []any{gift.GetType(), gift.GetOwnedGiftID(), gift.GetSenderUser(), gift.GetSendDate(), gift.GetIsSaved()}
		assertEqual(t, "gift", got, []any{want, "g", sender, 7, true})
	}
}
