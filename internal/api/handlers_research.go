package api

import (
	"encoding/json"
	"net/http"

	"github.com/kilimcininkoroglu/google-finance-api/internal/decode"
	"github.com/kilimcininkoroglu/google-finance-api/internal/gfrpc"
)

// fetchTickerPayload validates the {ticker} path value, sends the one RPC that
// build makes for it and returns that RPC's payload. On failure it writes the
// error response and returns false; what names the data in the 404 message.
func (h *handlers) fetchTickerPayload(w http.ResponseWriter, r *http.Request, build func([]any) gfrpc.RPCRequest, what string) (json.RawMessage, bool) {
	ticker := r.PathValue("ticker")
	if ticker == "" {
		writeError(w, http.StatusBadRequest, "ticker is required")
		return nil, false
	}
	if err := gfrpc.ValidateTicker(ticker); err != nil {
		writeError(w, http.StatusBadRequest, "invalid ticker: "+err.Error())
		return nil, false
	}

	req := build(gfrpc.TickerTuple(ticker))
	results, err := h.client.FetchTicker(r.Context(), ticker, []gfrpc.RPCRequest{req})
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return nil, false
	}

	raw, ok := results[req.ID]
	if !ok {
		writeError(w, http.StatusNotFound, "no "+what+" data")
		return nil, false
	}
	return raw, true
}

func (h *handlers) getCongress(w http.ResponseWriter, r *http.Request) {
	raw, ok := h.fetchTickerPayload(w, r, gfrpc.CongressRequest, "congress")
	if !ok {
		return
	}

	trades, err := decode.CongressTrades(raw)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, trades)
}

func (h *handlers) getTranscript(w http.ResponseWriter, r *http.Request) {
	raw, ok := h.fetchTickerPayload(w, r, gfrpc.TranscriptRequest, "transcript")
	if !ok {
		return
	}

	transcript, err := decode.Transcript(raw)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if transcript == nil {
		writeError(w, http.StatusNotFound, "no transcript data")
		return
	}

	writeJSON(w, http.StatusOK, transcript)
}

func (h *handlers) getSummary(w http.ResponseWriter, r *http.Request) {
	raw, ok := h.fetchTickerPayload(w, r, gfrpc.SummaryRequest, "summary")
	if !ok {
		return
	}

	summary, err := decode.Summary(raw)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if summary == nil {
		writeError(w, http.StatusNotFound, "no summary data")
		return
	}

	writeJSON(w, http.StatusOK, summary)
}
