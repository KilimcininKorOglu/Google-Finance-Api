package api

import (
	"bytes"
	"encoding/json"
	"log"
	"strings"
	"testing"

	"github.com/kilimcininkoroglu/google-finance-api/internal/gfrpc"
)

// /v1/full keeps the parts that decode, but a part that fails to decode must
// be reported in the log instead of vanishing without a trace.
func TestDecodeFullQuoteLogsDecodeErrors(t *testing.T) {
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(prev) })

	broken := json.RawMessage(`"not an array"`)
	full := decodeFullQuote(map[string]json.RawMessage{
		gfrpc.MethodQuote:   broken,
		gfrpc.MethodCompany: broken,
		gfrpc.MethodChart:   broken,
		gfrpc.MethodNews:    broken,
	})

	if full.Quote != nil || full.Company != nil || full.Chart != nil || full.News != nil {
		t.Errorf("broken parts were decoded: %+v", full)
	}
	for _, part := range []string{"quote", "company", "chart", "news"} {
		if !strings.Contains(buf.String(), part) {
			t.Errorf("log %q does not report the %s decode error", buf.String(), part)
		}
	}
}
