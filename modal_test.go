package main

import (
	"reflect"
	"testing"

	"github.com/ucukertz/hfs"
)

func TestBeastParseValid(t *testing.T) {
	cases := []struct {
		cmd      string
		endpoint string
		mode     BeastMode
		finish   string
		gate     float64
	}{
		{"!m.bea", BEAST_ENDPOINT_UNIFIED, BeastChar, BEAST_FINISH_REF, 0},
		{"!m.bea.k", BEAST_ENDPOINT_UNIFIED, BeastChar, BEAST_FINISH_WEAK, 0},
		{"!m.bea.k.5", BEAST_ENDPOINT_UNIFIED, BeastChar, BEAST_FINISH_WEAK, 0.5},
		{"!m.bea.n", BEAST_ENDPOINT_UNIFIED, BeastChar, BEAST_FINISH_NORMAL, 0},
		{"!m.bea.n.1", BEAST_ENDPOINT_UNIFIED, BeastChar, BEAST_FINISH_NORMAL, 0.1},
		{"!m.bea.t", BEAST_ENDPOINT_UNIFIED, BeastChar, BEAST_FINISH_STRONG, 0},
		{"!m.bea.t.9", BEAST_ENDPOINT_UNIFIED, BeastChar, BEAST_FINISH_STRONG, 0.9},
		{"!m.bea.st", BEAST_ENDPOINT_STYLE, BeastStyle, BEAST_FINISH_REF, 0},
		{"!m.bea.m", BEAST_ENDPOINT_MIX, BeastMix, BEAST_FINISH_REF, 0},
	}
	for _, tc := range cases {
		got, err := BeastParse(tc.cmd)
		if err != nil {
			t.Fatalf("%s: unexpected err %v", tc.cmd, err)
		}
		if got.Endpoint != tc.endpoint || got.Mode != tc.mode || got.Finish != tc.finish || got.Gate != tc.gate {
			t.Fatalf("%s: got %+v", tc.cmd, got)
		}
	}
}

func TestBeastParseInvalid(t *testing.T) {
	bad := []string{
		"!m.bea.", "!m.bea..", "!m.bean.1", "!m.bea.1",
		"!m.bea.st.1", "!m.bea.m.1",
		"!m.bea.k.10", "!m.bea.k.1.2",
		"!m.bea.x", "!m.bea.K", "!m.bea.n.1.extra",
	}
	for _, cmd := range bad {
		if _, err := BeastParse(cmd); err == nil {
			t.Fatalf("%s: expected error", cmd)
		}
	}
}

func TestBeastArgs(t *testing.T) {
	pics := []any{map[string]any{"image": "ref", "caption": nil}}
	p := BeastDefaults()
	p.Pics = pics
	p.Scene = "girl by the window"
	p.Finish = BEAST_FINISH_NORMAL
	p.Gate = 0.1
	p.Seed = 42
	p.Vary = false
	p.Width = 1024
	p.Height = 1280

	u := BeastUnifiedArgs(p)
	wantU := []any{
		pics, "girl by the window", false, BEAST_FINISH_NORMAL, 0.1, BEAST_AVOID,
		4.5, 28, 42, false, 1024, 1280,
		1.0, 1.0, false, 4.5, BEAST_GUARD, 1.0, 1.0,
		1.0, 0.4, 0.4,
	}
	if !reflect.DeepEqual(u, wantU) {
		t.Fatalf("unified args:\n got %#v\nwant %#v", u, wantU)
	}

	s := BeastStyleArgs(p)
	if len(s) != 20 {
		t.Fatalf("style len=%d", len(s))
	}
	if s[2] != false || s[3] != BEAST_AVOID || s[4] != 4.5 || s[5] != 28 || s[10] != 1.0 {
		t.Fatalf("style args misplaced: %#v", s)
	}
	if s[17] != 1.0 || s[18] != 0.4 || s[19] != 0.4 {
		t.Fatalf("style masses misplaced: %#v", s)
	}

	m := BeastMixArgs(p)
	wantM := []any{
		pics, "girl by the window", false, BEAST_AVOID,
		4.5, 28, 42, false, 1024, 1280,
		1.0, 1.0, 1.0, 1.0, BEAST_LEAD_CHAR,
	}
	if !reflect.DeepEqual(m, wantM) {
		t.Fatalf("mix args:\n got %#v\nwant %#v", m, wantM)
	}
}

func TestBeastPicsCheck(t *testing.T) {
	cases := []struct {
		n    int
		want string
	}{
		{1, ""},
		{3, ""},
		{4, "Haiwan Beast takes 1-3 pictures. Use !pic1..!pic3 (lead first)."},
	}
	for _, tc := range cases {
		if got := BeastPicsCheck(tc.n); got != tc.want {
			t.Fatalf("BeastPicsCheck(%d) = %q, want %q", tc.n, got, tc.want)
		}
	}
}

func TestBeastResoWarn(t *testing.T) {
	for _, r := range [][2]int{{1024, 1024}, {1344, 576}, {1280, 720}} {
		if BeastResoWarn(r[0], r[1]) {
			t.Fatalf("%dx%d should not warn", r[0], r[1])
		}
	}
	for _, r := range [][2]int{{1280, 1280}, {1440, 1120}, {2048, 1152}} {
		if !BeastResoWarn(r[0], r[1]) {
			t.Fatalf("%dx%d should warn", r[0], r[1])
		}
	}
	if BEAST_WARN_RESO != "Reso too big, result may mangle, try 1k if so." {
		t.Fatalf("warning text changed: %q", BEAST_WARN_RESO)
	}
}

func TestBeastFileURL(t *testing.T) {
	cases := []struct {
		base string
		fd   hfs.FileData
		want string
	}{
		{"https://x.test", hfs.FileData{Path: "/tmp/a.png"}, "https://x.test/gradio_api/file=/tmp/a.png"},
		{"https://x.test/", hfs.FileData{Path: "/tmp/a.png"}, "https://x.test/gradio_api/file=/tmp/a.png"},
		{"https://x.test", hfs.FileData{URL: "/gradio_api/file=/tmp/a.png"}, "https://x.test/gradio_api/file=/tmp/a.png"},
		{"https://x.test", hfs.FileData{URL: "https://cdn.test/a.png"}, "https://cdn.test/a.png"},
	}
	for _, tc := range cases {
		if got := BeastFileURL(tc.base, &tc.fd); got != tc.want {
			t.Fatalf("BeastFileURL(%q, %+v) = %q, want %q", tc.base, tc.fd, got, tc.want)
		}
	}
}
