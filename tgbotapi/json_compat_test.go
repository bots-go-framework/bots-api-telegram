package tgbotapi

import (
	"bytes"
	jsonv1 "encoding/json"
	"testing"
)

func TestEncodeToJSONPreservesLegacyWireFormat(t *testing.T) {
	// Result remains assignable from the established public raw-message type.
	_ = APIResponse{Result: jsonv1.RawMessage(`null`)}
	type payload struct {
		Disabled bool     `json:"disabled,omitempty"`
		Count    int      `json:"count,omitempty"`
		Tags     []string `json:"tags"`
		HTML     string   `json:"html"`
	}
	value := payload{HTML: "<b>&</b>"}
	var want bytes.Buffer
	encoder := jsonv1.NewEncoder(&want)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		t.Fatal(err)
	}
	got, err := encodeToJson(value)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want.Bytes()) {
		t.Fatalf("JSON request changed: got %q, want %q", got, want.Bytes())
	}
}

func TestNestedMarshalJSONPreservesLegacyWireFormat(t *testing.T) {
	mention := RichText{Type: RichTextTypeTextMention, User: &User{ID: 1, FirstName: "<user>"}}
	for _, tc := range []struct {
		name  string
		value any
		want  string
	}{
		{"rich text user", mention, `{"type":"text_mention","user":{"id":1,"first_name":"\u003cuser\u003e"}}`},
		{"poll location", InputPollMedia{Type: "location", Location: &Location{}}, `{"type":"location","latitude":0,"longitude":0}`},
		{"input block caption", InputRichBlock{Type: RichBlockTypePhoto, Caption: &RichBlockCaption{Text: mention}}, `{"caption":{"text":{"type":"text_mention","user":{"id":1,"first_name":"\u003cuser\u003e"}}},"type":"photo"}`},
		{"output block caption", RichBlock{Type: RichBlockTypePhoto, Caption: &RichBlockCaption{Text: mention}}, `{"caption":{"text":{"type":"text_mention","user":{"id":1,"first_name":"\u003cuser\u003e"}}},"type":"photo"}`},
		{"reply parameters", ReplyParameters{MessageID: 1, ChatIDInt: 2}, `{"chat_id":2,"message_id":1}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// The outer legacy encoder cannot repair defaults chosen inside a
			// custom MarshalJSON method. Assert those nested wire bytes too.
			got, err := jsonv1.Marshal(tc.value)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.want {
				t.Fatalf("nested JSON changed: got %s, want %s", got, tc.want)
			}
			request, err := encodeToJson(tc.value)
			if err != nil {
				t.Fatal(err)
			}
			if string(request) != tc.want+"\n" {
				t.Fatalf("request nested JSON changed: got %q, want %q", request, tc.want+"\n")
			}
		})
	}
}
