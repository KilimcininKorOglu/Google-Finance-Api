package gfrpc

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

type RPCRequest struct {
	ID     string
	Params []any
}

type RPCResult struct {
	ID   string
	Data json.RawMessage
}

func BuildBody(requests []RPCRequest) (string, error) {
	arr := make([][]any, len(requests))
	for i, r := range requests {
		paramJSON, err := json.Marshal(r.Params)
		if err != nil {
			return "", fmt.Errorf("encode params of %s: %w", r.ID, err)
		}
		arr[i] = []any{r.ID, string(paramJSON), nil, fmt.Sprintf("%d", i+1)}
	}
	outer, err := json.Marshal([]any{arr})
	if err != nil {
		return "", fmt.Errorf("encode body: %w", err)
	}
	return "f.req=" + url.QueryEscape(string(outer)), nil
}

var hexLinePattern = regexp.MustCompile(`^[0-9a-fA-F]+$`)

func ParseResponse(raw string) ([]RPCResult, error) {
	stripped := strings.TrimPrefix(raw, ")]}'\n\n")
	stripped = strings.TrimPrefix(stripped, ")]}'\n")

	var results []RPCResult
	lines := strings.Split(stripped, "\n")

	for i := 0; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if !hexLinePattern.MatchString(trimmed) || i+1 >= len(lines) {
			continue
		}

		var entries []json.RawMessage
		if err := json.Unmarshal([]byte(lines[i+1]), &entries); err != nil {
			i++
			continue
		}

		for _, entry := range entries {
			if result, ok := parseEntry(entry); ok {
				results = append(results, result)
			}
		}

		i++
	}

	return results, nil
}

// parseEntry decodes one "wrb.fr" row into an RPC result. It reports false for
// every other row type. The payload is usually a JSON-encoded string and is
// then decoded a second time; any other payload is kept as is.
func parseEntry(entry json.RawMessage) (RPCResult, bool) {
	var row []json.RawMessage
	if err := json.Unmarshal(entry, &row); err != nil || len(row) < 3 {
		return RPCResult{}, false
	}

	var marker string
	if err := json.Unmarshal(row[0], &marker); err != nil || marker != "wrb.fr" {
		return RPCResult{}, false
	}

	var rpcID string
	if err := json.Unmarshal(row[1], &rpcID); err != nil {
		return RPCResult{}, false
	}

	var dataStr string
	if err := json.Unmarshal(row[2], &dataStr); err != nil {
		return RPCResult{ID: rpcID, Data: row[2]}, true
	}
	return RPCResult{ID: rpcID, Data: json.RawMessage(dataStr)}, true
}
