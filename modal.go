package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image/png"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nfnt/resize"
	"github.com/ucukertz/hfs"
	"go.mau.fi/whatsmeow/types/events"
)

const MODAL_TIMEOUT = 300 * time.Second

func ModQie(msg *events.Message, cmd string) {
	prompt := WaMsgPrompt(msg)
	if len(prompt) == 0 {
		WaReplyText(msg, "Prompt where?")
		return
	}

	s := hfs.NewHfsRaw[any, any](strings.TrimRight(ENV_BASEURL_QIE, "/") + "/gradio_api/call").
		WithTimeout(MODAL_TIMEOUT)

	ucfg := GenGet(msg)
	iimg, ierr := WaMsgMediaOrQuoted(msg)

	imgs := [][]byte{}
	if iimg != nil {
		imgs = append(imgs, iimg)
	} else {
		for _, p := range ucfg.Pics {
			if p == nil {
				break
			}
			imgs = append(imgs, p)
		}
	}
	if len(imgs) == 0 {
		if ierr != nil {
			WaSaad(msg, WaSaadExpired)
			return
		}
		WaReplyText(msg, "No image to edit ☹️")
		return
	}

	iimgarr := []any{}
	for _, p := range imgs {
		fd, err := hfs.NewFileData("input.jpg").FromUpload(*s, p)
		if err != nil {
			WaSaad(msg, err)
			return
		}
		iimgarr = append(iimgarr, map[string]any{"image": fd, "caption": nil})
	}

	log.Info().Msg("MOD QIE start")
	t_start := time.Now()

	const max_reso_dim = 1168
	reso := ucfg.Reso
	target_w, target_h := PicResoAdjust(reso.Width, reso.Height, max_reso_dim)

	// Plain !m.qie follows the input image's ratio; !m.qie.r uses the !reso setting.
	if !strings.HasSuffix(cmd, ".r") {
		imgimg, _ := PicImgImgFromBytes(imgs[0])
		target_w, target_h = PicResoAdjust(imgimg.Bounds().Dx(), imgimg.Bounds().Dy(), max_reso_dim)
	}

	rsp, err := s.Do("/infer",
		iimgarr,
		prompt,
		42,
		true,
		1,
		4,
		target_h,
		target_w,
		false,
	)
	if err != nil {
		WaSaad(msg, err)
		return
	}

	img, err := hfs.GetGalleryImage(rsp[0], 0)
	if err != nil {
		WaSaad(msg, err)
		return
	}

	t_all := time.Since(t_start).Round(time.Second)
	caption := fmt.Sprintf("%s\n%dx%d", t_all, target_w, target_h)
	WaReplyImg(msg, img, caption)
}

func ModKontext(msg *events.Message) {
	t_start := time.Now()
	defer func() {
		log.Info().Str("took", fmt.Sprintf("%s", time.Since(t_start).Round(time.Second))).Msg("KONTEXT END")
	}()

	var reqbody struct {
		Prompt string `json:"prompt,omitempty"`
		Img    string `json:"input_image,omitempty"`
	}

	img, ierr := WaMsgMediaOrQuoted(msg)
	if img == nil {
		if ierr != nil {
			WaSaad(msg, WaSaadExpired)
			return
		}
		WaSaadStr(msg, "No image to edit ☹️")
		return
	}

	imgimg, err := PicImgImgFromBytes(img)
	if err != nil {
		log.Error().Err(err).Msg("IMGCONV")
		WaSaadStr(msg, "IMGCONV: "+err.Error())
		return
	}

	imgr := resize.Thumbnail(1344, 1344, imgimg, resize.Lanczos3)
	thumbbuf := new(bytes.Buffer)
	if err := png.Encode(thumbbuf, imgr); err != nil {
		log.Error().Err(err).Msg("PNG ENCODE")
		WaSaadStr(msg, "PNG ENCODE: "+err.Error())
		return
	}

	reqbody.Img = base64.StdEncoding.EncodeToString(thumbbuf.Bytes())
	reqbody.Prompt = WaMsgPrompt(msg)

	r, err := HttpcBase().SetTimeout(MODAL_TIMEOUT).SetBasicAuth(ENV_BAUTH_SDAPI_USER, ENV_BAUTH_SDAPI_PASS).
		R().SetBody(reqbody).Post(ENV_BASEURL_KONTEXT)
	if err != nil {
		WaSaadStr(msg, "KONTEXT: "+err.Error())
		return
	}
	if r.StatusCode() != http.StatusOK {
		if r.StatusCode() == http.StatusTooManyRequests {
			WaReact(msg, "💸")
			return
		} else {
			WaSaadStr(msg, "KONTEXT DED "+r.Status())
			return
		}
	}

	image, err := base64.StdEncoding.DecodeString(r.String())
	if err != nil {
		WaSaadStr(msg, "KONTEXT DECODE: "+err.Error())
		return
	}
	t_all := time.Since(t_start).Round(time.Second)
	t_str := fmt.Sprintf("%s", t_all)
	WaReplyImg(msg, image, t_str)
}

const (
	BEAST_ENDPOINT_UNIFIED = "/_unified_click"
	BEAST_ENDPOINT_STYLE   = "/_style_click"

	BEAST_FINISH_REF    = "ref style"
	BEAST_FINISH_WEAK   = "weak style"
	BEAST_FINISH_NORMAL = "normal style"
	BEAST_FINISH_STRONG = "strong style"

	BEAST_AVOID     = "worst quality, low quality, score_1, score_2, score_3, blurry, watermark, text, signature, logo, bad anatomy, bad hands, missing fingers, extra digit, fewer digits, extra limbs, deformed, jpeg artifacts, scan artifacts, monochrome, sepia, desaturated, multiple views, clone, (chibi, child:1.2), bareness, copyright name, artistic error"
	BEAST_GUARD     = "apg"
	BEAST_WARN_RESO = "Reso too big, result may mangle, try 1k if so."
	BEAST_MAXPIC    = 3
)

type BeastMode int

const (
	BeastChar BeastMode = iota
	BeastStyle
)

type BeastCmd struct {
	Mode     BeastMode
	Endpoint string
	Finish   string
	Gate     float64
}

func BeastParse(cmd string) (BeastCmd, error) {
	out := BeastCmd{
		Mode:     BeastChar,
		Endpoint: BEAST_ENDPOINT_UNIFIED,
		Finish:   BEAST_FINISH_REF,
	}
	rest := strings.TrimPrefix(cmd, "!m.bea")
	if rest == "" {
		return out, nil
	}
	if !strings.HasPrefix(rest, ".") {
		return out, fmt.Errorf("bad suffix after !m.bea: %q", rest)
	}
	segs := strings.Split(rest[1:], ".")
	if len(segs) == 0 {
		return out, fmt.Errorf("empty suffix")
	}
	for _, s := range segs {
		if s == "" {
			return out, fmt.Errorf("empty segment")
		}
	}
	idx := 0
	switch segs[0] {
	case "st":
		out.Mode = BeastStyle
		out.Endpoint = BEAST_ENDPOINT_STYLE
		idx = 1
	case "k":
		out.Finish = BEAST_FINISH_WEAK
		idx = 1
	case "n":
		out.Finish = BEAST_FINISH_NORMAL
		idx = 1
	case "t":
		out.Finish = BEAST_FINISH_STRONG
		idx = 1
	default:
		return out, fmt.Errorf("unknown mode %q", segs[0])
	}
	if out.Mode == BeastChar && out.Finish != BEAST_FINISH_REF && idx < len(segs) && len(segs[idx]) == 1 && segs[idx][0] >= '0' && segs[idx][0] <= '9' {
		out.Gate = float64(segs[idx][0]-'0') / 10.0
		idx++
	}
	if idx != len(segs) {
		return out, fmt.Errorf("unexpected %q", strings.Join(segs[idx:], "."))
	}
	return out, nil
}

type BeastParams struct {
	Pics   []any
	Scene  string
	Finish string
	Gate   float64
	Seed   int
	Vary   bool
	Width  int
	Height int
}

func BeastDefaults() BeastParams {
	return BeastParams{
		Finish: BEAST_FINISH_REF,
		Gate:   0.0,
		Seed:   0,
		Vary:   true,
		Width:  1024,
		Height: 1024,
	}
}

func BeastUnifiedArgs(p BeastParams) []any {
	return []any{
		p.Pics, p.Scene, false, p.Finish, p.Gate, BEAST_AVOID,
		4.5, 28, p.Seed, p.Vary, p.Width, p.Height,
		1.0, 1.0, false, 4.5, BEAST_GUARD, 1.0, 1.0,
		1.0, 0.4, 0.4,
	}
}

func BeastStyleArgs(p BeastParams) []any {
	return []any{
		p.Pics, p.Scene, false, BEAST_AVOID,
		4.5, 28, p.Seed, p.Vary, p.Width, p.Height,
		1.0, 1.0, false, 4.5, BEAST_GUARD, 1.0, 1.0,
		1.0, 0.4, 0.4,
	}
}

func BeastPicsCheck(n int) string {
	if n > BEAST_MAXPIC {
		return "Haiwan Beast takes 1-3 pictures. Use !pic1..!pic3 (lead first)."
	}
	return ""
}

func BeastResoWarn(w, h int) bool {
	return w*h > 1024*1024
}

func BeastFileURL(base string, fd *hfs.FileData) string {
	if fd.URL == "" && fd.Path != "" {
		return strings.TrimRight(base, "/") + "/gradio_api/file=" + fd.Path
	}
	if strings.HasPrefix(fd.URL, "/") {
		return strings.TrimRight(base, "/") + fd.URL
	}
	return fd.URL
}

func BeastSeedString(v any) string {
	switch n := v.(type) {
	case float64:
		return strconv.FormatFloat(n, 'f', 0, 64)
	case int:
		return strconv.Itoa(n)
	default:
		return fmt.Sprint(v)
	}
}

const BEAST_TIMEOUT = 40 * time.Minute

func BeastImgs(msg *events.Message) ([][]byte, error) {
	img, err := WaMsgMediaOrQuoted(msg)
	if img != nil {
		return [][]byte{img}, nil
	}
	if err != nil {
		return nil, err
	}
	ucfg := GenGet(msg)
	var imgs [][]byte
	for _, p := range ucfg.Pics {
		if p != nil {
			imgs = append(imgs, p)
		}
	}
	return imgs, nil
}

func BeastGetImage(src any) ([]byte, error) {
	fd, err := hfs.ParseFileData(src)
	if err != nil {
		return nil, err
	}
	fd.URL = BeastFileURL(ENV_BASEURL_BEAST, fd)
	return hfs.GetFileData(fd)
}

func BeastRun(msg *events.Message, rawcmd string) {
	cmd, err := BeastParse("!m.bea" + strings.TrimPrefix(rawcmd, AdminDevDiff("!x.bea", "!m.bea")))
	if err != nil {
		WaReplyText(msg, "Bad Haiwan Beast command: "+ModSanitizeURL(err.Error())+"\nAsk !what for guide.")
		return
	}
	prompt := WaMsgPrompt(msg)
	if len(prompt) == 0 {
		WaReplyText(msg, "Prompt where?")
		return
	}
	imgs, ierr := BeastImgs(msg)
	if len(imgs) == 0 {
		if ierr != nil {
			WaSaad(msg, WaSaadExpired)
			return
		}
		WaReplyText(msg, "No image to read ☹️")
		return
	}
	if reason := BeastPicsCheck(len(imgs)); reason != "" {
		WaReplyText(msg, reason)
		return
	}
	ucfg := GenGet(msg)
	if BeastResoWarn(ucfg.Reso.Width, ucfg.Reso.Height) {
		WaReplyText(msg, BEAST_WARN_RESO)
	}
	seed := 0
	vary := true
	if ucfg.Seed != -1 {
		seed = int(ucfg.Seed)
		vary = false
	}
	WaReact(msg, "⏳")
	base := strings.TrimRight(ENV_BASEURL_BEAST, "/")
	s := hfs.NewHfsRaw[any, any](base + "/gradio_api/call").WithTimeout(BEAST_TIMEOUT)
	pics := []any{}
	for _, b := range imgs {
		fd, err := hfs.NewFileData("input.jpg").FromUpload(*s, b)
		if err != nil {
			log.Warn().Err(err).Int("pics", len(pics)).Msg("Haiwan Beast upload fail")
			WaSaad(msg, err)
			return
		}
		pics = append(pics, map[string]any{"image": fd, "caption": nil})
	}
	params := BeastDefaults()
	params.Pics = pics
	params.Scene = prompt
	params.Finish = cmd.Finish
	params.Gate = cmd.Gate
	params.Seed = seed
	params.Vary = vary
	params.Width = ucfg.Reso.Width
	params.Height = ucfg.Reso.Height
	var args []any
	switch cmd.Endpoint {
	case BEAST_ENDPOINT_UNIFIED:
		args = BeastUnifiedArgs(params)
	case BEAST_ENDPOINT_STYLE:
		args = BeastStyleArgs(params)
	default:
		WaSaadStr(msg, "bad endpoint")
		return
	}
	log.Info().Str("ep", cmd.Endpoint).Int("pics", len(pics)).Msg("Haiwan Beast start")
	t_start := time.Now()
	rsp, err := s.Do(cmd.Endpoint, args...)
	if err != nil {
		log.Warn().Err(err).Str("ep", cmd.Endpoint).Msg("Haiwan Beast fail")
		if strings.Contains(err.Error(), "Queue is full") || strings.Contains(err.Error(), "429") {
			WaReact(msg, "💸")
		}
		WaSaad(msg, err)
		return
	}
	if len(rsp) < 1 {
		WaSaadStr(msg, "empty response")
		return
	}
	out, err := BeastGetImage(rsp[0])
	if err != nil {
		WaSaad(msg, err)
		return
	}
	seedOut := any(0)
	if len(rsp) > 1 {
		seedOut = rsp[1]
	}
	caption := fmt.Sprintf("%s | seed %s\n%dx%d",
		time.Since(t_start).Round(time.Second), BeastSeedString(seedOut),
		ucfg.Reso.Width, ucfg.Reso.Height)
	WaReplyImg(msg, out, caption)
}

const (
	H3_ENDPOINT = "/launch_render"

	H3_PRESET_480 = "480p (0.41 MP)"
	H3_MODEL_1    = "fastvideo_fasth3_8step_v2_pruned_int8_convrot.safetensors"
	H3_MODEL_2    = "Dasiwa-mh3-v5-turbo.safetensors"
	H3_LORA_OFF   = "minimax_h3_taomate_fl2va_3step_ema_comfyui.safetensors"

	H3_SCALE = 1.5
	H3_FPS   = 24

	H3_DURATION_DEFAULT = 5
	H3_DURATION_MIN     = 1
	H3_DURATION_MAX     = 10

	H3_STEPS1      = 8
	H3_SHIFT1      = 10.0
	H3_STEPS2      = 3
	H3_DENOISE2    = 0.25
	H3_SHIFT2      = 12.0
	H3_SHIFT_AUDIO = 3.0
	H3_SAMPLER     = "res_multistep"
	H3_LORA_SLOTS  = 8

	H3_TIMEOUT      = 60 * time.Minute
	H3_FILE_TIMEOUT = 5 * time.Minute
)

var H3DailyLimit = 2

type H3Mode int

const (
	H3First H3Mode = iota
	H3Last
	H3FirstLast
)

type H3Cmd struct {
	Mode     H3Mode
	Duration int
}

func H3Parse(cmd string) (H3Cmd, error) {
	out := H3Cmd{Mode: H3First, Duration: H3_DURATION_DEFAULT}
	rest := strings.TrimPrefix(cmd, "!m.h3")
	if rest == "" {
		return out, nil
	}
	if !strings.HasPrefix(rest, ".") {
		return out, fmt.Errorf("bad suffix after !m.h3: %q", rest)
	}
	segs := strings.Split(rest[1:], ".")
	for _, s := range segs {
		if s == "" {
			return out, fmt.Errorf("empty segment")
		}
	}
	idx := 0
	switch segs[0] {
	case "l":
		out.Mode = H3Last
		idx = 1
	case "fl":
		out.Mode = H3FirstLast
		idx = 1
	}
	if idx < len(segs) {
		if idx+1 != len(segs) {
			return out, fmt.Errorf("unexpected %q", strings.Join(segs[idx+1:], "."))
		}
		n, err := strconv.Atoi(segs[idx])
		if err != nil {
			return out, fmt.Errorf("bad duration %q", segs[idx])
		}
		if n < H3_DURATION_MIN || n > H3_DURATION_MAX {
			return out, fmt.Errorf("duration must be %d-%d seconds", H3_DURATION_MIN, H3_DURATION_MAX)
		}
		out.Duration = n
	}
	return out, nil
}

func H3Args(prompt string, first any, last any, duration int, seed int) []any {
	args := []any{
		prompt, first, last, float64(duration), H3_PRESET_480, H3_SCALE,
		H3_MODEL_1, H3_MODEL_2,
		false, H3_LORA_OFF, 1.0,
		seed,
		H3_STEPS1, H3_SHIFT1, H3_STEPS2, H3_DENOISE2,
		H3_SHIFT2, H3_SHIFT_AUDIO, H3_SAMPLER, H3_FPS,
	}
	for range H3_LORA_SLOTS {
		args = append(args, false, H3_LORA_OFF, 0.0, 0.0)
	}
	return args
}

type H3DailyUse struct {
	Day   string
	Count int
}

var H3DailyUsageMap = map[string]H3DailyUse{}
var H3DailyUsageMu sync.Mutex

func H3WaitUntilMidnight(now time.Time) time.Duration {
	next := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
	return next.Sub(now)
}

func H3FormatWait(d time.Duration) string {
	mins := int(math.Ceil(d.Minutes()))
	if mins < 1 {
		mins = 1
	}
	return fmt.Sprintf("%dh %dm", mins/60, mins%60)
}

func H3UsageTake(user string, now time.Time) (bool, string) {
	H3DailyUsageMu.Lock()
	defer H3DailyUsageMu.Unlock()

	day := now.Format("2006-01-02")
	u := H3DailyUsageMap[user]
	if u.Day != day {
		u = H3DailyUse{Day: day}
	}
	if u.Count >= H3DailyLimit {
		return false, H3FormatWait(H3WaitUntilMidnight(now))
	}
	u.Count++
	H3DailyUsageMap[user] = u
	return true, ""
}

func H3UsageRefund(user string, now time.Time) {
	H3DailyUsageMu.Lock()
	defer H3DailyUsageMu.Unlock()

	day := now.Format("2006-01-02")
	u, ok := H3DailyUsageMap[user]
	if !ok || u.Day != day || u.Count <= 0 {
		return
	}
	u.Count--
	if u.Count == 0 {
		delete(H3DailyUsageMap, user)
		return
	}
	H3DailyUsageMap[user] = u
}

func H3GetVideo(src any) ([]byte, error) {
	fd, err := hfs.ParseFileData(src)
	if err != nil {
		return nil, err
	}
	fd.URL = BeastFileURL(ENV_BASEURL_H3, fd)
	return hfs.FileDataDownload(fd, H3_FILE_TIMEOUT)
}

func H3Run(msg *events.Message, rawcmd string) {
	cmd, err := H3Parse("!m.h3" + strings.TrimPrefix(rawcmd, AdminDevDiff("!x.h3", "!m.h3")))
	if err != nil {
		WaReplyText(msg, "Bad H3 command: "+ModSanitizeURL(err.Error())+"\nAsk !what for guide.")
		return
	}
	prompt := WaMsgPrompt(msg)
	if len(prompt) == 0 {
		WaReplyText(msg, "Prompt where?")
		return
	}

	ucfg := GenGet(msg)
	var first, last []byte
	switch cmd.Mode {
	case H3First, H3Last:
		img, ierr := WaMsgMediaOrQuoted(msg)
		if img == nil {
			img = ucfg.Pics[0]
			if img == nil {
				if ierr != nil {
					WaSaad(msg, WaSaadExpired)
					return
				}
				WaReplyText(msg, "No image to read ☹️")
				return
			}
		}
		if cmd.Mode == H3First {
			first = img
		} else {
			last = img
		}
	case H3FirstLast:
		if ucfg.Pics[0] == nil || ucfg.Pics[1] == nil {
			WaReplyText(msg, "Image where? Set first and last frames with !pic1 and !pic2.")
			return
		}
		first = ucfg.Pics[0]
		last = ucfg.Pics[1]
	default:
		WaReplyText(msg, "Bad H3 mode")
		return
	}

	user := WaMsgUser(msg)
	counted := false
	if !AdminChk(msg) {
		ok, wait := H3UsageTake(user, time.Now())
		if !ok {
			WaReplyText(msg, fmt.Sprintf("H3 daily limit reached. Try again in %s.", wait))
			return
		}
		counted = true
		defer func() {
			if counted {
				H3UsageRefund(user, time.Now())
			}
		}()
	}

	WaReact(msg, "⏳")
	base := strings.TrimRight(ENV_BASEURL_H3, "/")
	s := hfs.NewHfsRaw[any, any](base + "/gradio_api/call").WithTimeout(H3_TIMEOUT)

	var firstArg, lastArg any
	if first != nil {
		fd, err := hfs.NewFileData("first.jpg").FromUpload(*s, first)
		if err != nil {
			WaSaad(msg, err)
			return
		}
		firstArg = fd
	}
	if last != nil {
		fd, err := hfs.NewFileData("last.jpg").FromUpload(*s, last)
		if err != nil {
			WaSaad(msg, err)
			return
		}
		lastArg = fd
	}

	seed := -1
	if ucfg.Seed != -1 {
		seed = int(ucfg.Seed)
	}
	args := H3Args(prompt, firstArg, lastArg, cmd.Duration, seed)

	log.Info().Int("mode", int(cmd.Mode)).Int("duration", cmd.Duration).Msg("H3 start")
	t_start := time.Now()
	rsp, err := s.Do(H3_ENDPOINT, args...)
	if err != nil {
		log.Warn().Err(err).Msg("H3 fail")
		if strings.Contains(err.Error(), "Queue is full") || strings.Contains(err.Error(), "429") {
			WaReact(msg, "💸")
		}
		WaSaad(msg, err)
		return
	}
	if len(rsp) < 1 {
		WaSaadStr(msg, "empty response")
		return
	}
	video, err := H3GetVideo(rsp[0])
	if err != nil {
		WaSaad(msg, err)
		return
	}
	counted = false

	info := ""
	if len(rsp) > 1 {
		info = fmt.Sprint(rsp[1])
	}
	WaReplyVid(msg, video, H3Caption(time.Since(t_start), info), false)
}

func H3Caption(elapsed time.Duration, info string) string {
	parts := []string{elapsed.Round(time.Second).String()}
	for _, part := range strings.Split(info, " | ") {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "seed=") {
			parts = append(parts, part)
		} else if strings.HasPrefix(part, "pass2=") {
			parts = append(parts, strings.TrimPrefix(part, "pass2="))
		}
	}
	return strings.Join(parts, " | ")
}

var modalURLRe = regexp.MustCompile(`(?i)https?://[^\s"'<>)\]\\]*modal\.(?:com|run)[^\s"'<>)\]\\]*`)

func ModSanitizeURL(s string) string {
	return modalURLRe.ReplaceAllString(s, "<modal-url>")
}

func ModCmdChk(msg *events.Message, cmd string) bool {
	switch cmd {
	case AdminDevDiff("!x.flx", "!m.flx"):
		go ModKontext(msg)
		return true
	}

	if strings.HasPrefix(cmd, AdminDevDiff("!x.qie", "!m.qie")) {
		go ModQie(msg, cmd)
		return true
	} else if strings.HasPrefix(cmd, AdminDevDiff("!x.bea", "!m.bea")) {
		go BeastRun(msg, cmd)
		return true
	} else if strings.HasPrefix(cmd, AdminDevDiff("!x.h3", "!m.h3")) {
		go H3Run(msg, cmd)
		return true
	}

	return false
}
