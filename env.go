package main

import (
	"os"

	"github.com/joho/godotenv"
)

var (
	ENV_LOADED   = ""
	ENV_DEV_MODE = ""

	ENV_BASEURL_SDAPI       = ""
	ENV_BASEURL_KONTEXT     = ""
	ENV_BASEURL_QIE         = ""
	ENV_BASEURL_BEAST       = ""
	ENV_BASEURL_HUGGINGFACE = ""
	ENV_BASEURL_REFUSELESS  = ""
	ENV_BASEURL_SEARCH      = ""

	ENV_TOKEN_HUGGING    = ""
	ENV_TOKEN_OPENROUTER = ""
	ENV_TOKEN_GEMINI     = ""
	ENV_TOKEN_REFUSELESS = ""
	ENV_TOKEN_SEARCH     = ""

	ENV_BAUTH_SDAPI_USER = ""
	ENV_BAUTH_SDAPI_PASS = ""
)

func EnvLoad() {
	ENV_LOADED = os.Getenv("ENV_LOADED")
	ENV_DEV_MODE = os.Getenv("DEV_MODE")

	ENV_BASEURL_SDAPI = os.Getenv("BASEURL_SDAPI")
	ENV_BASEURL_KONTEXT = os.Getenv("BASEURL_KONTEXT")
	ENV_BASEURL_QIE = os.Getenv("BASEURL_QIE")
	ENV_BASEURL_BEAST = os.Getenv("BASEURL_BEAST")
	ENV_BASEURL_HUGGINGFACE = os.Getenv("BASEURL_HUGGINGFACE")
	ENV_BASEURL_REFUSELESS = os.Getenv("BASEURL_REFUSELESS")
	if ENV_BASEURL_REFUSELESS == "" {
		ENV_BASEURL_REFUSELESS = "https://api.refuseless.com/v1"
	}
	ENV_BASEURL_SEARCH = os.Getenv("BASEURL_SEARCH")
	if ENV_BASEURL_SEARCH == "" {
		ENV_BASEURL_SEARCH = "https://mcp.exa.ai/mcp"
	}

	ENV_TOKEN_HUGGING = os.Getenv("TOKEN_HUGGING")
	ENV_TOKEN_OPENROUTER = os.Getenv("TOKEN_OPENROUTER")
	ENV_TOKEN_GEMINI = os.Getenv("TOKEN_GEMINI")
	ENV_TOKEN_REFUSELESS = os.Getenv("TOKEN_REFUSELESS")
	ENV_TOKEN_SEARCH = os.Getenv("TOKEN_SEARCH")

	ENV_BAUTH_SDAPI_USER = os.Getenv("BAUTH_SDAPI_USER")
	ENV_BAUTH_SDAPI_PASS = os.Getenv("BAUTH_SDAPI_PASS")
}

func EnvInit() {
	EnvLoad()
	if ENV_LOADED != "" {
		log.Info().Msg("ENV already loaded")
		return
	}

	log.Info().Msg("Loading .env file")
	err := godotenv.Load(".env")
	if err != nil {
		panic(err)
	}

	EnvLoad()
	if ENV_LOADED == "" {
		panic("NO ENV LOADED")
	}
}
