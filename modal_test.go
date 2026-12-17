package main

import (
	"reflect"
	"testing"
	"time"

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
		"!m.bea.st.1", "!m.bea.m", "!m.bea.m.1",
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

func TestH3ParseValid(t *testing.T) {
	cases := []struct {
		cmd      string
		mode     H3Mode
		duration int
	}{
		{"!m.h3", H3First, 5},
		{"!m.h3.8", H3First, 8},
		{"!m.h3.1", H3First, 1},
		{"!m.h3.10", H3First, 10},
		{"!m.h3.l", H3Last, 5},
		{"!m.h3.l.8", H3Last, 8},
		{"!m.h3.fl", H3FirstLast, 5},
		{"!m.h3.fl.8", H3FirstLast, 8},
		{"!m.h3.fl.10", H3FirstLast, 10},
	}
	for _, tc := range cases {
		got, err := H3Parse(tc.cmd)
		if err != nil {
			t.Fatalf("%s: unexpected err %v", tc.cmd, err)
		}
		if got.Mode != tc.mode || got.Duration != tc.duration {
			t.Fatalf("%s: got %+v, want mode=%d duration=%d", tc.cmd, got, tc.mode, tc.duration)
		}
	}
}

func TestH3ParseInvalid(t *testing.T) {
	bad := []string{
		"!m.h3.", "!m.h3..8", "!m.h3.0", "!m.h3.11", "!m.h3.-1",
		"!m.h3.abc", "!m.h3.8.9", "!m.h3.l.0", "!m.h3.l.11",
		"!m.h3.l.8.9", "!m.h3.fl.x", "!m.h3.L", "!m.h3.FL",
		"!m.h3.lf", "!m.h3.foo",
	}
	for _, cmd := range bad {
		if _, err := H3Parse(cmd); err == nil {
			t.Fatalf("%s: expected error", cmd)
		}
	}
}

func TestH3Args(t *testing.T) {
	first := &hfs.FileData{Path: "/tmp/first.jpg"}
	last := &hfs.FileData{Path: "/tmp/last.jpg"}
	args := H3Args("a cat", first, last, 8, 42)
	if len(args) != 52 {
		t.Fatalf("len=%d, want 52", len(args))
	}
	if args[0] != "a cat" || args[1] != first || args[2] != last {
		t.Fatalf("input args misplaced: %#v", args[:3])
	}
	if args[3] != float64(8) || args[4] != H3_PRESET_480 || args[5] != H3_SCALE {
		t.Fatalf("duration/preset/scale misplaced: %#v", args[3:6])
	}
	if args[6] != H3_MODEL_1 || args[7] != H3_MODEL_2 {
		t.Fatalf("models misplaced: %#v", args[6:8])
	}
	if args[8] != false || args[9] != H3_LORA_OFF || args[10] != 1.0 || args[11] != 42 {
		t.Fatalf("lora/seed misplaced: %#v", args[8:12])
	}
	if args[12] != H3_STEPS1 || args[13] != H3_SHIFT1 || args[14] != H3_STEPS2 || args[15] != H3_DENOISE2 {
		t.Fatalf("pass args misplaced: %#v", args[12:16])
	}
	if args[16] != H3_SHIFT2 || args[17] != H3_SHIFT_AUDIO || args[18] != H3_SAMPLER || args[19] != H3_FPS {
		t.Fatalf("sampler args misplaced: %#v", args[16:20])
	}
	for i := 20; i < 52; i += 4 {
		if args[i] != false || args[i+1] != H3_LORA_OFF || args[i+2] != 0.0 || args[i+3] != 0.0 {
			t.Fatalf("lora row at %d misplaced: %#v", i, args[i:i+4])
		}
	}
}

func TestH3Wait(t *testing.T) {
	loc := time.FixedZone("T", 3600)
	cases := []struct {
		now  time.Time
		want string
	}{
		{time.Date(2026, 12, 17, 23, 30, 0, 0, loc), "0h 30m"},
		{time.Date(2026, 12, 17, 22, 15, 30, 0, loc), "1h 45m"},
		{time.Date(2026, 12, 17, 0, 0, 0, 0, loc), "24h 0m"},
		{time.Date(2026, 12, 17, 23, 59, 59, 0, loc), "0h 1m"},
	}
	for _, tc := range cases {
		if got := H3FormatWait(H3WaitUntilMidnight(tc.now)); got != tc.want {
			t.Fatalf("wait at %v = %q, want %q", tc.now, got, tc.want)
		}
	}
}

func TestH3UsageLimit(t *testing.T) {
	oldLimit := H3DailyLimit
	H3DailyLimit = 1
	defer func() {
		H3DailyLimit = oldLimit
		H3DailyUsageMu.Lock()
		H3DailyUsageMap = map[string]H3DailyUse{}
		H3DailyUsageMu.Unlock()
	}()
	H3DailyUsageMu.Lock()
	H3DailyUsageMap = map[string]H3DailyUse{}
	H3DailyUsageMu.Unlock()

	now := time.Date(2026, 12, 17, 23, 30, 0, 0, time.Local)
	if ok, wait := H3UsageTake("user-a", now); !ok || wait != "" {
		t.Fatalf("first take: ok=%v wait=%q", ok, wait)
	}
	if ok, wait := H3UsageTake("user-a", now); ok || wait != "0h 30m" {
		t.Fatalf("second take: ok=%v wait=%q", ok, wait)
	}
	if ok, _ := H3UsageTake("user-b", now); !ok {
		t.Fatalf("other user should have own quota")
	}
	H3UsageRefund("user-a", now)
	if ok, _ := H3UsageTake("user-a", now); !ok {
		t.Fatalf("refund should allow retry")
	}
	if ok, _ := H3UsageTake("user-a", now.Add(24*time.Hour)); !ok {
		t.Fatalf("next day should reset")
	}
}

func TestH3Caption(t *testing.T) {
	info := "seed=1017072561 | frames=73 (3.0s @ 24fps) | pass1=800x544 | pass2=1216x832 | lora_stack=0 | extra_lora=off"
	want := "4m24s | seed=1017072561 | 1216x832"
	if got := H3Caption(264*time.Second, info); got != want {
		t.Fatalf("H3Caption = %q, want %q", got, want)
	}
	if got := H3Caption(5*time.Second, ""); got != "5s" {
		t.Fatalf("H3Caption empty info = %q", got)
	}
}

func TestModSanitizeURL(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{
			`Post "https://ucukertz--mh3-up2step-ui.ap-south.modal.run/gradio_api/call/launch_render": timeout`,
			`Post "<modal-url>": timeout`,
		},
		{
			`dial https://api.modal.com/v1/x?y=1 failed`,
			`dial <modal-url> failed`,
		},
		{
			`https://example.com/ok`,
			`https://example.com/ok`,
		},
		{
			`a https://x.modal.run b https://y.modal.com/c d`,
			`a <modal-url> b <modal-url> d`,
		},
	}
	for _, tc := range cases {
		if got := ModSanitizeURL(tc.in); got != tc.want {
			t.Fatalf("ModSanitizeURL(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
