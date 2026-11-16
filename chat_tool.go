package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/zendev-sh/goai"
)

type ChatSearchInput struct {
	Query string `json:"query" jsonschema:"description=The natural language search query to find current web information"`
}

type chatSearchRpcRequest struct {
	Jsonrpc string              `json:"jsonrpc"`
	ID      int                 `json:"id"`
	Method  string              `json:"method"`
	Params  chatSearchRpcParams `json:"params"`
}

type chatSearchRpcParams struct {
	Name      string         `json:"name"`
	Arguments chatSearchArgs `json:"arguments"`
}

type chatSearchArgs struct {
	Query      string `json:"query"`
	Objective  string `json:"objective"`
	NumResults int    `json:"numResults"`
}

type chatSearchRpcResponse struct {
	Result struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	} `json:"result"`
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func ChatSearch(ctx context.Context, query string) (string, error) {
	reqPayload := chatSearchRpcRequest{
		Jsonrpc: "2.0",
		ID:      1,
		Method:  "tools/call",
		Params: chatSearchRpcParams{
			Name: "web_search_exa",
			Arguments: chatSearchArgs{
				Query:      query,
				Objective:  query,
				NumResults: 5,
			},
		},
	}

	payloadBytes, err := json.Marshal(reqPayload)
	if err != nil {
		return "", fmt.Errorf("SEARCH JSON: %w", err)
	}

	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ENV_BASEURL_SEARCH, bytes.NewReader(payloadBytes))
	if err != nil {
		return "", fmt.Errorf("SEARCH REQ: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if ENV_TOKEN_SEARCH != "" {
		req.Header.Set("x-api-key", ENV_TOKEN_SEARCH)
	}

	res, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("SEARCH HTTP: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return "", fmt.Errorf("SEARCH STATUS: %d %s", res.StatusCode, res.Status)
	}

	scanner := bufio.NewScanner(res.Body)
	var foundData []byte
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "data: ") {
			foundData = []byte(strings.TrimPrefix(line, "data: "))
			break
		}
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("SEARCH SCAN: %w", err)
	}

	if len(foundData) == 0 {
		return "", errors.New("SEARCH: empty response stream")
	}

	var rpcResp chatSearchRpcResponse
	if err := json.Unmarshal(foundData, &rpcResp); err != nil {
		return "", fmt.Errorf("SEARCH UNMARSHAL: %w", err)
	}

	if rpcResp.Error != nil {
		return "", fmt.Errorf("SEARCH RPC: %s", rpcResp.Error.Message)
	}

	var results []string
	for _, c := range rpcResp.Result.Content {
		if c.Type == "text" && len(c.Text) > 0 {
			results = append(results, c.Text)
		}
	}

	if len(results) == 0 {
		return "No relevant search results found.", nil
	}

	return strings.Join(results, "\n\n"), nil
}

func ChatToolSearch() goai.Tool {
	return goai.NewTool("web_search", "Search the web for real-time information, recent events, and facts",
		func(ctx context.Context, in ChatSearchInput) (string, error) {
			result, err := ChatSearch(ctx, in.Query)
			if err != nil {
				log.Warn().Err(err).Str("query", in.Query).Msg("SEARCH fail")
				return fmt.Sprintf("Web search was attempted for %q but failed: %v. Please explicitly inform the user that a web search was attempted but failed.", in.Query, err), nil
			}
			return result, nil
		},
	)
}
