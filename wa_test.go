package main

import (
	"bytes"
	"testing"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

func waTestStr(s string) *string {
	return &s
}

func TestWaTextFormat(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"**bold**", "*bold*"},
		{"**a** and **b**", "*a* and *b*"},
		{"***bold***", "*bold*"},
		{"****", "*"},
		{"*already*", "*already*"},
		{"plain", "plain"},
	}
	for _, tc := range cases {
		if got := WaTextFormat(tc.in); got != tc.want {
			t.Fatalf("WaTextFormat(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestWaImgBuildE2e(t *testing.T) {
	upr := whatsmeow.UploadResponse{
		URL:           "https://example.invalid/img",
		DirectPath:    "/img",
		MediaKey:      []byte{1, 2},
		FileEncSHA256: []byte{3, 4},
		FileSHA256:    []byte{5, 6},
		FileLength:    1234,
	}
	thumbupr := whatsmeow.UploadResponse{
		DirectPath:    "/thumb",
		FileEncSHA256: []byte{7},
		FileSHA256:    []byte{8},
	}
	upi := WaUploadedImage{
		upb:      WaUploadedBytes{mime: "image/png", upr: upr},
		thumb:    []byte("thumb-bytes"),
		thumbupr: thumbupr,
	}

	if _, err := WaImgBuildE2e(true, upi, "cap", nil); err == nil || err.Error() != "no message to reply to" {
		t.Fatalf("reply with nil message: err = %v, want no message to reply to", err)
	}

	got, err := WaImgBuildE2e(false, upi, "**cap**", nil)
	if err != nil {
		t.Fatalf("WaImgBuildE2e(false) error: %v", err)
	}
	im := got.ImageMessage
	if im == nil {
		t.Fatal("ImageMessage is nil")
	}
	if got := im.GetCaption(); got != "*cap*" {
		t.Fatalf("caption = %q, want %q", got, "*cap*")
	}
	if got := im.GetMimetype(); got != "image/png" {
		t.Fatalf("mimetype = %q, want image/png", got)
	}
	if got := im.GetURL(); got != upr.URL {
		t.Fatalf("url = %q, want %q", got, upr.URL)
	}
	if got := im.GetDirectPath(); got != upr.DirectPath {
		t.Fatalf("direct path = %q, want %q", got, upr.DirectPath)
	}
	if !bytes.Equal(im.GetMediaKey(), upr.MediaKey) ||
		!bytes.Equal(im.GetFileEncSHA256(), upr.FileEncSHA256) ||
		!bytes.Equal(im.GetFileSHA256(), upr.FileSHA256) {
		t.Fatal("image hash/key fields not copied from upload response")
	}
	if im.GetFileLength() != upr.FileLength {
		t.Fatalf("file length = %d, want %d", im.GetFileLength(), upr.FileLength)
	}
	if !bytes.Equal(im.GetJPEGThumbnail(), upi.thumb) {
		t.Fatal("thumbnail bytes not copied")
	}
	if got := im.GetThumbnailDirectPath(); got != thumbupr.DirectPath {
		t.Fatalf("thumbnail direct path = %q, want %q", got, thumbupr.DirectPath)
	}
	if !bytes.Equal(im.GetThumbnailEncSHA256(), thumbupr.FileEncSHA256) ||
		!bytes.Equal(im.GetThumbnailSHA256(), thumbupr.FileSHA256) {
		t.Fatal("thumbnail hash fields not copied")
	}
	if im.GetContextInfo() != nil {
		t.Fatal("non-reply image unexpectedly has context info")
	}

	evt := &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{
				Sender: types.NewJID("555", types.DefaultUserServer),
			},
			ID: "MSG-1",
		},
		Message: &waE2E.Message{Conversation: waTestStr("quoted")},
	}
	got, err = WaImgBuildE2e(true, upi, "**reply**", evt)
	if err != nil {
		t.Fatalf("WaImgBuildE2e(true) error: %v", err)
	}
	im = got.ImageMessage
	if im == nil {
		t.Fatal("reply ImageMessage is nil")
	}
	if got := im.GetCaption(); got != "*reply*" {
		t.Fatalf("reply caption = %q, want %q", got, "*reply*")
	}
	ctx := im.GetContextInfo()
	if ctx == nil {
		t.Fatal("reply image missing context info")
	}
	if ctx.GetStanzaID() != "MSG-1" {
		t.Fatalf("stanza id = %q, want MSG-1", ctx.GetStanzaID())
	}
	if ctx.GetParticipant() != evt.Info.MessageSource.Sender.String() {
		t.Fatalf("participant = %q, want %q", ctx.GetParticipant(), evt.Info.MessageSource.Sender.String())
	}
	if ctx.GetQuotedMessage() != evt.Message {
		t.Fatal("quoted message not attached")
	}

	got, err = WaImgBuildE2e(false, upi, "cap", evt)
	if err != nil {
		t.Fatalf("WaImgBuildE2e(false with msg) error: %v", err)
	}
	if got.ImageMessage.GetContextInfo() != nil {
		t.Fatal("non-reply image with msg unexpectedly has context info")
	}
}

func TestWaVidE2eBuild(t *testing.T) {
	upb := WaUploadedBytes{
		mime: "video/mp4",
		upr: whatsmeow.UploadResponse{
			URL:           "https://example.invalid/vid",
			DirectPath:    "/vid",
			MediaKey:      []byte{1, 2},
			FileEncSHA256: []byte{3, 4},
			FileSHA256:    []byte{5, 6},
			FileLength:    9999,
		},
	}

	if _, err := WaVidE2eBuild(true, upb, nil, "cap", false); err == nil || err.Error() != "no message to reply to" {
		t.Fatalf("reply with nil message: err = %v, want no message to reply to", err)
	}

	for _, gif := range []bool{false, true} {
		got, err := WaVidE2eBuild(false, upb, nil, "**cap**", gif)
		if err != nil {
			t.Fatalf("WaVidE2eBuild(false, gif=%v) error: %v", gif, err)
		}
		vm := got.VideoMessage
		if vm == nil {
			t.Fatalf("gif=%v: VideoMessage is nil", gif)
		}
		if got := vm.GetCaption(); got != "*cap*" {
			t.Fatalf("gif=%v: caption = %q, want %q", gif, got, "*cap*")
		}
		if got := vm.GetMimetype(); got != upb.mime {
			t.Fatalf("gif=%v: mimetype = %q, want %q", gif, got, upb.mime)
		}
		if got := vm.GetURL(); got != upb.upr.URL {
			t.Fatalf("gif=%v: url = %q, want %q", gif, got, upb.upr.URL)
		}
		if got := vm.GetDirectPath(); got != upb.upr.DirectPath {
			t.Fatalf("gif=%v: direct path = %q, want %q", gif, got, upb.upr.DirectPath)
		}
		if !bytes.Equal(vm.GetMediaKey(), upb.upr.MediaKey) ||
			!bytes.Equal(vm.GetFileEncSHA256(), upb.upr.FileEncSHA256) ||
			!bytes.Equal(vm.GetFileSHA256(), upb.upr.FileSHA256) {
			t.Fatalf("gif=%v: video hash/key fields not copied from upload response", gif)
		}
		if vm.GetFileLength() != upb.upr.FileLength {
			t.Fatalf("gif=%v: file length = %d, want %d", gif, vm.GetFileLength(), upb.upr.FileLength)
		}
		if got := vm.GetGifPlayback(); got != gif {
			t.Fatalf("gif=%v: GifPlayback = %v", gif, got)
		}
		if vm.GetContextInfo() != nil {
			t.Fatalf("gif=%v: non-reply video unexpectedly has context info", gif)
		}
	}

	evt := &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{
				Sender: types.NewJID("555", types.DefaultUserServer),
			},
			ID: "MSG-2",
		},
		Message: &waE2E.Message{Conversation: waTestStr("quoted")},
	}
	got, err := WaVidE2eBuild(true, upb, evt, "**reply**", true)
	if err != nil {
		t.Fatalf("WaVidE2eBuild(true) error: %v", err)
	}
	vm := got.VideoMessage
	if vm == nil {
		t.Fatal("reply VideoMessage is nil")
	}
	if got := vm.GetCaption(); got != "*reply*" {
		t.Fatalf("reply caption = %q, want %q", got, "*reply*")
	}
	if !vm.GetGifPlayback() {
		t.Fatal("reply GifPlayback = false, want true")
	}
	ctx := vm.GetContextInfo()
	if ctx == nil {
		t.Fatal("reply video missing context info")
	}
	if ctx.GetStanzaID() != "MSG-2" {
		t.Fatalf("stanza id = %q, want MSG-2", ctx.GetStanzaID())
	}
	if ctx.GetParticipant() != evt.Info.MessageSource.Sender.String() {
		t.Fatalf("participant = %q, want %q", ctx.GetParticipant(), evt.Info.MessageSource.Sender.String())
	}
	if ctx.GetQuotedMessage() != evt.Message {
		t.Fatal("quoted message not attached")
	}
}

func TestWaMsgStr(t *testing.T) {
	cases := []struct {
		name string
		msg  *events.Message
		want string
	}{
		{"nil event", nil, ""},
		{"nil message", &events.Message{}, ""},
		{"conversation", &events.Message{Message: &waE2E.Message{Conversation: waTestStr("hello")}}, "hello"},
		{"extended text", &events.Message{Message: &waE2E.Message{ExtendedTextMessage: &waE2E.ExtendedTextMessage{Text: waTestStr("extended")}}}, "extended"},
		{"image caption", &events.Message{Message: &waE2E.Message{ImageMessage: &waE2E.ImageMessage{Caption: waTestStr("image")}}}, "image"},
		{"video caption", &events.Message{Message: &waE2E.Message{VideoMessage: &waE2E.VideoMessage{Caption: waTestStr("video")}}}, "video"},
		{"document caption", &events.Message{Message: &waE2E.Message{DocumentMessage: &waE2E.DocumentMessage{Caption: waTestStr("document")}}}, "document"},
		{
			"empty conversation falls through",
			&events.Message{Message: &waE2E.Message{
				Conversation:        waTestStr(""),
				ExtendedTextMessage: &waE2E.ExtendedTextMessage{Text: waTestStr("fallback")},
			}},
			"fallback",
		},
		{
			"conversation has priority",
			&events.Message{Message: &waE2E.Message{
				Conversation:        waTestStr("primary"),
				ExtendedTextMessage: &waE2E.ExtendedTextMessage{Text: waTestStr("secondary")},
			}},
			"primary",
		},
		{"empty image caption", &events.Message{Message: &waE2E.Message{ImageMessage: &waE2E.ImageMessage{}}}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := WaMsgStr(tc.msg); got != tc.want {
				t.Fatalf("WaMsgStr() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestWaMsgPrompt(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"with args", "!m.h3 a cat", "a cat"},
		{"no args", "!m.h3", ""},
		{"plain word", "hello", ""},
		{"empty", "", ""},
		{"multiple args", "!cmd one two three", "one two three"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			msg := &events.Message{Message: &waE2E.Message{Conversation: waTestStr(tc.in)}}
			if got := WaMsgPrompt(msg); got != tc.want {
				t.Fatalf("WaMsgPrompt(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestWaMsgUser(t *testing.T) {
	if got := WaMsgUser(nil); got != "" {
		t.Fatalf("WaMsgUser(nil) = %q, want empty", got)
	}
	cases := []struct {
		name string
		user string
		want string
	}{
		{"short", "12345", "12345"},
		{"exact suffix", "123456789012", "123456789012"},
		{"long suffix", "1234567890123456", "567890123456"},
		{"empty", "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			msg := &events.Message{Info: types.MessageInfo{
				MessageSource: types.MessageSource{
					Sender: types.NewJID(tc.user, types.DefaultUserServer),
				},
			}}
			if got := WaMsgUser(msg); got != tc.want {
				t.Fatalf("WaMsgUser(%q) = %q, want %q", tc.user, got, tc.want)
			}
		})
	}
}

func TestWaMsgChat(t *testing.T) {
	msg := &events.Message{Info: types.MessageInfo{
		MessageSource: types.MessageSource{
			Chat: types.NewJID("chat-user", types.DefaultUserServer),
		},
	}}
	if got := WaMsgChat(msg); got != "chat-user" {
		t.Fatalf("WaMsgChat() = %q, want chat-user", got)
	}
}

func TestWaMsgMediaQuotedShortCircuits(t *testing.T) {
	cases := []struct {
		name string
		msg  *events.Message
	}{
		{"conversation", &events.Message{Message: &waE2E.Message{Conversation: waTestStr("hello")}}},
		{"extended without quote", &events.Message{Message: &waE2E.Message{ExtendedTextMessage: &waE2E.ExtendedTextMessage{Text: waTestStr("hello")}}}},
		{"image", &events.Message{Message: &waE2E.Message{ImageMessage: &waE2E.ImageMessage{Caption: waTestStr("image")}}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := WaMsgMediaQuoted(tc.msg)
			if got != nil || err != nil {
				t.Fatalf("WaMsgMediaQuoted() = (%v, %v), want (nil, nil)", got, err)
			}
		})
	}
}
