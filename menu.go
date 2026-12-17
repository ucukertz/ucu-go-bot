package main

import (
	"strings"

	"go.mau.fi/whatsmeow/types/events"
)

func MenuTop() string {
	return strings.Join([]string{
		"*Ucukertz WA bot*",
		"*!ai* Nemotron VL",
		"*!gai* Gemini",
		"*!dai* DeepSeek",
		"*!dau* DeepSeek Uncensored",
		"*!img* Z-Image Turbo [ZeroGPU]",
		"",
		"_Advanced menu_",
		"*!img.z* Image gen with ZeroGPU",
		"*!img.m* Image gen with Modal",
		"*!img.e* Image editing",
		"*!m.h3* H3 video (first; .l last; .fl first+last)",
		"",
		"*!what* Ask about commands (ex: '!what how to use !m.bea')",
	}, "\n")
}

func MenuImgm() string {
	return strings.Join([]string{
		"*Image gen with Modal*",
		"",
		"*Stable Diffusion*",
		"*!m.wai* Waifu v5 Normal",
		"*!m.mei* Meina v6",
		"*!m.fws* Fuwa v7 Super",
		"*!m.fwa* Fuwa v7 Anthro",
		"*!m.fwt* Fuwa v7 Turbo",
		"*!m.hwn* Haiwan v1 Normal",
		"*!m.hwo* Haiwan v1 Overdrive",
		"*!m.hwr* Haiwan v1 Raw",
		"Add .up at the end for upscaling ex:`!m.fws.up`",
		"",
		"_Utilities_",
		"*!reso* Set custom resolution",
		"*!resos* Show resolution choices",
		"*!den* Set denoise strength",
		"*!dens* Show denoise strength choices",
		"*!bluff* Bluff",
		"*!seed* Set or lock seed",
		"",
	}, "\n")
}

func MenuImgz() string {
	return strings.Join([]string{
		"*Image gen with ZeroGPU*",
		"",
		"*!z.zit* Z-Image Turbo",
		"*!z.wai* Wai Illu v12-16",
		"",
		"_Utilities_",
		"*!reso* Set custom resolution",
		"*!resos* Show resolution choices",
		"*!z.tag* Get booru tags for an image",
		"",
		"*Legacy Stable Diffusion*",
		"*!l.sxl* Stable Diffusion XL",
	}, "\n")
}

func MenuImge() string {
	return strings.Join([]string{
		"*Image editing*",
		"",
		"*Natural Language Editing*",
		"*!m.qie* Qwen Image Edit",
		"*!m.flx* Flux Kontext",
		"",
		"*Specialized editing*",
		"*!z.qma* Qwen Many Angles",
		"*!z.rbg* Remove background",
		"",
		"*Haiwan Beast*",
		"*!m.bea* Character, style from uploaded pic (attach or !pic1..3, lead first)",
		"*!m.bea.k* / *.n* / *.t* Character, weak / normal / strong guidance to Haiwan style",
		"*!m.bea.st* Style only",
		"Append .1-.9 to k/n/t for activation step",
		"",
		"*H3 Video*",
		"*!m.h3* First frame (attach, quote, or !pic1)",
		"*!m.h3.l* Last frame",
		"*!m.h3.fl* First + last frames from !pic1 / !pic2",
		"Append .1-.10 for duration in seconds (default 5)",
		"",
		"_Utilities_",
		"*!reso* Set custom resolution (qie)",
		"*!resos* Show resolution choices (qie)",
		"*!picN* Multi image input (qie)",
	}, "\n")
}

const WhatDocs = `You are the command help assistant for a WhatsApp bot. Answer the user's question about the bot's commands using only the documentation below. Be concise, accurate and practical, in plain text suitable for WhatsApp. Commands are case-sensitive, start with "!" and are the first word of a message; any text after the command is the prompt. Do not invent commands or features; if something is not covered, say so and suggest !menu.

# General
- !menu — main menu listing the command categories and advanced menus.
- !img.m — menu of Stable Diffusion image generation models (Modal).
- !img.z — menu of ZeroGPU/HuggingFace image tools.
- !img.e — menu of image editing commands.
- !what <question> — ask this AI help assistant about any bot command; e.g. "!what how do I use Qie?". Empty !what replies with a usage example instead of calling the AI.
- !ping — bot reacts with an up-arrow emoji to confirm it is alive.
- !l.sxl — legacy Stable Diffusion XL text-to-image via HuggingFace.

# AI chat
- !ai <prompt> — chat with Nemotron VL (the same model this !what assistant uses). Understands text and images (attach or quote an image), has web search, and keeps conversation history separate from !gai. Send "!ai /reset" to clear its history.
- !gai <prompt> — chat with Gemini. Understands text and images (attach or quote an image), has web search, and keeps conversation history separate from !ai. Send "!gai /reset" to clear its history.
- !dai <prompt> — chat with DeepSeek Flash. Supports text/images, web search, and conversation history. Shares history with !dau. Use "!dai /reset" or "!dau /reset" to reset that shared history.
- !dau <prompt> — chat with DeepSeek Flash Uncensored. Same features and shared history as !dai.

# Per-user settings (shared across image commands)
- !reso <code> — set the user's image resolution. Use !resos to see all codes and their pixel sizes. Common families: SDXL standard codes sq, w1..w3, h1..h3; 1K codes 10sq, 10w1..10w5, 10h1..10h5; 1.2K codes 12sq, 12w1..12w5, 12h1..12h5; 1.5K codes 15sq, 15w1..15w5, 15h1..15h5. Default is sq (1024x1024).
- !resos — list all resolution codes with names and dimensions.
- !den <1-9> — set denoise strength used by ".up" img2img upscaling: 1 near-exact (0.1), 2 regenerative (0.2), 3 creative (0.3), 4 transformative (0.4), 5 scramble (0.5), 6 wild (0.6), 7 chaotic (0.7), 8 abstract (0.8), 9 unrecognizable (0.9). Default is 3.
- !dens — list all denoise strengths.
- !bluff — arm the bluff: the next Stable Diffusion (!m.* text-to-image model) call replies with a joke bluff image after a short fake wait instead of using the GPU, then the bluff disarms itself.
- !seed <number> — lock a specific seed for reproducible image generation. !seed with a number locks it; !seed with no argument while unlocked picks/locks a random seed; !seed with no argument while locked toggles back to random (-1). Affects image generation commands that use the shared settings.
- !picN — store an image from the current message attachment or quoted message in user slot N (1..5). !pic0 clears all stored pictures. Multi-image commands (e.g. Qwen Image Edit, Haiwan Beast) read these slots.

# Stable Diffusion text-to-image and upscaling (Modal, menu !img.m)
Prompt is required. Models:
- !m.wai — Waifu v5, anime-style, booru average style for characters.
- !m.mei — Meina v6, cutesy anime-style.
- !m.fws — Fuwa v7 Super, stable cutesy anime-style, vibrant colors; adds style prompt tokens.
- !m.fwa — Fuwa v7 Anthro, stable clean anime-style, better anatomy; adds style prompt tokens.
- !m.fwt — Fuwa v7 Turbo, stable cutesy anime-style, vibrant colors; adds turbo tokens.
- !m.hwn — Haiwan v1 Normal, curated anime-style; understands both booru tags and natural language.
- !m.hwo — Haiwan v1 Overdrive, like Normal but intentionally overtuned.
- !m.hwr — Haiwan v1 Raw, raw anime-style; booru tags and natural language understanding.
All of these use the user's !reso width/height and !seed (random if unlocked). A prompt can include "nega" to separate the positive prompt from a negative prompt: everything after "nega" becomes the negative prompt. Certain character names (e.g. elsie, minami rio, lucy variants) expand into preset traits/clothes.
- Append .up to any model command (example !m.fws.up) to run img2img upscaling on a single attached or quoted image. Width/height are derived by doubling the input with a ~2K area cap, and !den controls denoising strength; input over 2048x2048 is reduced first.
If the selected resolution is not an SDXL resolution, the bot warns that image quality may be affected.

# ZeroGPU / HuggingFace image generation and tools (menu !img.z)
- !z.zit <prompt> — Z-Image Turbo text-to-image (also works as !img <prompt>). Uses the user's !reso.
- !z.wai[.version] <prompt> — Wai Illus text-to-image; append a version number 11-16 (e.g. !z.wai.15); default 16, values below 11 clamp to 11 and above 16 clamp to 16. Uses the user's !reso with minimum side expanded to 1024 and snapped to 16.
- !z.tag — get booru tags for an attached or quoted image. No prompt needed.
- !z.rbg — remove the background from an attached or quoted image, returning an image.
- !z.qma.<rot>.<elv>.<dst> — Qwen Many Angles camera edit on an attached or quoted image (example: !z.qma.r.h1.1). rot: f=front (0°), fr=front-right (45°), r=right (90°), br=back-right (135°), b=back (180°), bl=back-left (225°), l=left (270°), fl=front-left (315°). elv: lo=low (-30°), md=medium (0°), h1=high (30°), h2=very high (60°). dst: 0=close (0.6x), 1=normal (1.0x), 2=far (1.4x). Unknown/missing values fall back to f/md/1.

# Image editing (menu !img.e)
- !m.qie <prompt> — Qwen Image Edit via Modal. Natural-language edit of the attached/quoted image or stored !pic1.. images. Plain !m.qie keeps the first input image's aspect ratio; use !m.qie.r to use the user's !reso aspect ratio for output. Work resolution is adjusted around 1168px.
- !m.flx <prompt> — Flux Kontext natural-language image editing on the attached/quoted image; input is thumbnailed within 1344x1344.
- !m.bea... — Haiwan Beast reference-conditioned generation. Needs a prompt and 1-3 reference pictures, supplied as an attached/quoted image (uses only that image) or from stored !pic1..!pic3 slots in order (lead first). More than 3 references, no reference, or no prompt is rejected. Uses the user's !reso, !seed, and fixed anime-oriented defaults (cfg 4.5, 28 steps, anti-artifact negative prompt, guard "apg", mass 1.0/0.4/0.4).
  - !m.bea — Character mode, uses the uploaded reference picture's own style ("ref style"), activation gate 0.0.
  - !m.bea.k[.X] — Character mode, weak guidance toward Haiwan's own style (not the reference picture's style).
  - !m.bea.n[.X] — Character mode, normal guidance toward Haiwan's own style (not the reference picture's style).
  - !m.bea.t[.X] — Character mode, strong guidance toward Haiwan's own style (not the reference picture's style).
  - !m.bea.st — Style mode: borrow only the look/style of 1-3 references.
  - Character k/n/t variants accept one optional activation digit X from 0-9 mapping to step 0.0-0.9 (e.g. !m.bea.n.1 = 0.1; !m.bea.t.9 = 0.9). No finer steps; invalid on base and st and multi-digit values are rejected.
  - Segment order is strict and lowercase.
  - Resolution warning: if the selected resolution area exceeds 1024x1024 (e.g. 1.2K/1.5K codes), the bot first replies "Reso too big, result may mangle, try 1k if so." and still renders. 1024x1024 and SDXL sizes do not warn. Reference images are sent without downscaling.
  - Reply caption shows elapsed render time, the seed used, and output dimensions.

# H3 video generation (Modal)
- !m.h3 <prompt> — first-frame video from an attached/quoted image or stored !pic1. Append .1-.10 for duration in seconds (example !m.h3.8); default 5 seconds, max 10. Uses fasth3 480p first pass and Dasiwa v5 second pass at 1.5x with no LoRA. Prompt is required; empty prompt replies "Prompt where?". There are limits per day, reset at server midnight. A failed render refunds the daily use.
- !m.h3.l <prompt> — last-frame video; same image input, duration suffix, models, and limit.
- !m.h3.fl <prompt> — first + last frame video using !pic1 as first and !pic2 as last; same duration suffix and limit.
- !m.h3 duration/mode suffix order is strict and lowercase: !m.h3[.duration], !m.h3.l[.duration], !m.h3.fl[.duration].`

func WhatAsk(msg *events.Message) {
	query := WaMsgPrompt(msg)
	if len(query) == 0 {
		WaReplyText(msg, "Ask about bot commands. Example: `!what how do I use !m.bea`")
		return
	}
	res, err := ChatAiTextOnce(msg, query, WhatDocs)
	if err != nil {
		return
	}
	if len(res) > 0 {
		WaReplyText(msg, res)
	}
}

func MenuCmdChk(msg *events.Message, cmd string) bool {
	switch cmd {
	case "!menu":
		WaReplyText(msg, MenuTop())
		return true
	case "!img.m":
		WaReplyText(msg, MenuImgm())
		return true
	case "!img.z":
		WaReplyText(msg, MenuImgz())
		return true
	case "!img.e":
		WaReplyText(msg, MenuImge())
		return true
	case "!what":
		go WhatAsk(msg)
		return true
	case "!ping":
		WaReact(msg, "🆙")
		return true
	}
	return false
}
