package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/kilimcininkoroglu/google-finance-api/internal/models"
)

// Every ticker endpoint validates the {ticker} path value before it calls
// Google (AGENTS.md rule 10): a missing, bare, oversized or injected value
// gets 400, and no request reaches Google.
func TestResearchEndpointsRejectBadTickers(t *testing.T) {
	h, fake := useCountingGoogle(t, nil)
	endpoints := map[string]http.HandlerFunc{
		"congress":   h.getCongress,
		"transcript": h.getTranscript,
		"summary":    h.getSummary,
	}
	bad := []string{
		"",
		"AAPL",
		strings.Repeat("A", 21) + ":NASDAQ",
		"GOOGL:" + strings.Repeat("N", 21),
		"GOOGL:NASDAQ<script>",
		"../../etc:passwd",
		"GOOGL:NASDAQ:EXTRA",
		"BTC-USD-EUR",
	}
	for name, handler := range endpoints {
		for _, ticker := range bad {
			w := serve(handler, newTickerRequest("/v1/"+name+"/x", ticker))
			if w.Code != http.StatusBadRequest {
				t.Errorf("%s %q: status %d, want 400", name, ticker, w.Code)
			}
		}
	}
	if fake.calls != 0 {
		t.Errorf("%d requests reached Google, want 0", fake.calls)
	}
}

// The Google Finance quote page loads congressional trades with K5Y6Xb
// [tuple]. data[1] lists the trades; data[0] (annual holdings) and data[4]
// (SEC insider filings) are other datasets and must not appear as trades.
// The names in the fixture are made up.
func TestCongressReturnsDisclosedTrades(t *testing.T) {
	h := useFakeGoogle(t, map[string]answerFunc{
		"K5Y6Xb": func(p []any) string {
			if paramsEqual(p, `[[null,["GOOGL","NASDAQ"]]]`) {
				return "k5y6xb-congress.json"
			}
			return ""
		},
	})

	var got []models.CongressTrade
	getJSONRequest(t, h.getCongress, newTickerRequest("/v1/congress/GOOGL:NASDAQ", "GOOGL:NASDAQ"), &got)
	want := []models.CongressTrade{
		{Member: "Jane Example", Chamber: "House", Party: "democrat", District: "NY-6", Type: "Buy",
			Amount: "$1,001 - $15,000", Owner: "joint", TransactionDate: "2026-11-20", DisclosureDate: "2026-12-16"},
		{Member: "John Sample", Chamber: "Senate", Party: "republican", District: "TX", Type: "Sell",
			Amount: "$15,001 - $50,000", Owner: "undisclosed", TransactionDate: "2026-11-05", DisclosureDate: "2026-11-28"},
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("trades %+v, want %+v", got, want)
	}
}

// Google answers K5Y6Xb with [] for an asset that has no congressional
// trades (recorded for BTC-USD). That is no data, not a decode failure.
func TestCongressWithoutTradesReturnsNone(t *testing.T) {
	h := useFakeGoogle(t, map[string]answerFunc{
		"K5Y6Xb": func([]any) string { return "empty-list.json" },
	})

	var got []models.CongressTrade
	getJSONRequest(t, h.getCongress, newTickerRequest("/v1/congress/BTC-USD", "BTC-USD"), &got)
	if len(got) != 0 {
		t.Errorf("trades %+v, want none", got)
	}
}

// The Google Finance earnings tab loads the latest call with Iaiw6c
// [tuple, null, null, null, null, 1]; each segment is [start, end, text,
// index, speaker, role, company]. The speaker name in the fixture is made up.
func TestTranscriptReturnsTimedSegments(t *testing.T) {
	h := useFakeGoogle(t, map[string]answerFunc{
		"Iaiw6c": func(p []any) string {
			if paramsEqual(p, `[[null,["GOOGL","NASDAQ"]],null,null,null,null,1]`) {
				return "iaiw6c-transcript.json"
			}
			return ""
		},
	})

	var got models.Transcript
	getJSONRequest(t, h.getTranscript, newTickerRequest("/v1/transcript/GOOGL:NASDAQ", "GOOGL:NASDAQ"), &got)
	want := models.TranscriptSegment{Start: 31.76, End: 58.08, Speaker: "Alex Example", Role: "Head of Investor Relations",
		Company: "Alphabet", Text: "Thank you. Good afternoon, everyone, and welcome to the earnings conference call."}
	if got.Ticker != "GOOGL" || got.Exchange != "NASDAQ" || got.Year != 2026 || got.Quarter != 3 ||
		len(got.Segments) != 2 || got.Segments[0].Speaker != "Operator" || got.Segments[1] != want {
		t.Errorf("transcript %+v, want GOOGL:NASDAQ 2026 Q3 with the Operator and %+v", got, want)
	}
}

// Google has two answers for "no transcript": a header with an empty segment
// list (recorded for THYAO:IST) and [] (recorded for BTC-USD). Both are 404.
func TestTranscriptWithoutSegmentsIsNotFound(t *testing.T) {
	for ticker, fixture := range map[string]string{"THYAO:IST": "iaiw6c-no-segments.json", "BTC-USD": "empty-list.json"} {
		h := useFakeGoogle(t, map[string]answerFunc{
			"Iaiw6c": func([]any) string { return fixture },
		})
		w := serve(h.getTranscript, newTickerRequest("/v1/transcript/"+ticker, ticker))
		if w.Code != http.StatusNotFound {
			t.Errorf("%s: status %d, body %s, want 404", ticker, w.Code, w.Body.String())
		}
	}
}

// The Google Finance quote page loads "Perspectives from across the web" with
// Ax3cwd [tuple] and shows data[0][2] as "Bullish view" and data[0][3] as
// "Bearish view". Google writes the text with AI, so every response must say so.
func TestSummaryReturnsBullishAndBearishViews(t *testing.T) {
	h := useFakeGoogle(t, map[string]answerFunc{
		"Ax3cwd": func(p []any) string {
			if paramsEqual(p, `[[null,["GOOGL","NASDAQ"]]]`) {
				return "ax3cwd-summary.json"
			}
			return ""
		},
	})

	var got models.Summary
	getJSONRequest(t, h.getSummary, newTickerRequest("/v1/summary/GOOGL:NASDAQ", "GOOGL:NASDAQ"), &got)
	if !strings.HasPrefix(got.Summary, "Alphabet consolidated near $290") ||
		len(got.Bullish) != 1 || got.Bullish[0].Title != "Surging Google Cloud Growth and Backlog" ||
		len(got.Bearish) != 1 || got.Bearish[0].Title != "Massive AI Capex Dragging Free Cash Flow" ||
		!strings.Contains(got.Disclaimer, "AI content may include mistakes") {
		t.Errorf("summary %+v, want the recorded text, one point per view and the AI disclaimer", got)
	}
}

// Google answers Ax3cwd with [] for an asset without a summary (recorded for
// BTC-USD), which is 404.
func TestSummaryWithoutTextIsNotFound(t *testing.T) {
	h := useFakeGoogle(t, map[string]answerFunc{
		"Ax3cwd": func([]any) string { return "empty-list.json" },
	})
	w := serve(h.getSummary, newTickerRequest("/v1/summary/BTC-USD", "BTC-USD"))
	if w.Code != http.StatusNotFound {
		t.Errorf("status %d, body %s, want 404", w.Code, w.Body.String())
	}
}
