package api

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/kilimcininkoroglu/google-finance-api/internal/decode"
	"github.com/kilimcininkoroglu/google-finance-api/internal/gfrpc"
	"github.com/kilimcininkoroglu/google-finance-api/internal/models"
)

var chartRangeMap = map[string]int{
	"1D":  1,
	"5D":  2,
	"1M":  3,
	"6M":  4,
	"YTD": 5,
	"1Y":  6,
	"5Y":  7,
	"MAX": 8,
}

type handlers struct {
	client *gfrpc.Client
	hub    *liveHub
}

func (h *handlers) getQuote(w http.ResponseWriter, r *http.Request) {
	ticker := r.PathValue("ticker")
	if ticker == "" {
		writeError(w, http.StatusBadRequest, "ticker is required")
		return
	}
	if err := gfrpc.ValidateTicker(ticker); err != nil {
		writeError(w, http.StatusBadRequest, "invalid ticker: "+err.Error())
		return
	}

	tuple := gfrpc.TickerTuple(ticker)
	results, err := h.client.FetchTicker(r.Context(), ticker, []gfrpc.RPCRequest{
		gfrpc.QuoteRequest(tuple),
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	raw, ok := results[gfrpc.MethodQuote]
	if !ok {
		writeError(w, http.StatusNotFound, "no quote data")
		return
	}

	quote, err := decode.Quote(raw)
	if err != nil || quote == nil {
		writeError(w, http.StatusNotFound, "could not decode quote")
		return
	}

	writeJSON(w, http.StatusOK, quote)
}

func (h *handlers) getCompany(w http.ResponseWriter, r *http.Request) {
	ticker := r.PathValue("ticker")
	if ticker == "" {
		writeError(w, http.StatusBadRequest, "ticker is required")
		return
	}
	if err := gfrpc.ValidateTicker(ticker); err != nil {
		writeError(w, http.StatusBadRequest, "invalid ticker: "+err.Error())
		return
	}

	tuple := gfrpc.TickerTuple(ticker)
	results, err := h.client.FetchTicker(r.Context(), ticker, []gfrpc.RPCRequest{
		gfrpc.CompanyRequest(tuple),
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	raw, ok := results[gfrpc.MethodCompany]
	if !ok {
		writeError(w, http.StatusNotFound, "no company data")
		return
	}

	company, err := decode.Company(raw)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, company)
}

func (h *handlers) getChart(w http.ResponseWriter, r *http.Request) {
	ticker := r.PathValue("ticker")
	if ticker == "" {
		writeError(w, http.StatusBadRequest, "ticker is required")
		return
	}
	if err := gfrpc.ValidateTicker(ticker); err != nil {
		writeError(w, http.StatusBadRequest, "invalid ticker: "+err.Error())
		return
	}

	rangeStr := r.URL.Query().Get("range")
	if rangeStr == "" {
		rangeStr = "1M"
	}

	mode, ok := chartRangeMap[rangeStr]
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid range: use 1D, 5D, 1M, 6M, YTD, 1Y, 5Y, MAX")
		return
	}

	tuple := gfrpc.TickerTuple(ticker)
	results, err := h.client.FetchTicker(r.Context(), ticker, []gfrpc.RPCRequest{
		gfrpc.ChartRequest(tuple, mode),
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	raw, ok := results[gfrpc.MethodChart]
	if !ok {
		writeError(w, http.StatusNotFound, "no chart data")
		return
	}

	chart, err := decode.Chart(raw)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, chart)
}

func (h *handlers) getNews(w http.ResponseWriter, r *http.Request) {
	ticker := r.PathValue("ticker")
	if ticker == "" {
		writeError(w, http.StatusBadRequest, "ticker is required")
		return
	}
	if err := gfrpc.ValidateTicker(ticker); err != nil {
		writeError(w, http.StatusBadRequest, "invalid ticker: "+err.Error())
		return
	}

	tuple := gfrpc.TickerTuple(ticker)
	isCrypto := gfrpc.IsCrypto(ticker)
	results, err := h.client.FetchTicker(r.Context(), ticker, []gfrpc.RPCRequest{
		gfrpc.NewsRequest(isCrypto, tuple),
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	raw, ok := results[gfrpc.MethodNews]
	if !ok {
		writeError(w, http.StatusNotFound, "no news data")
		return
	}

	news, err := decode.News(raw)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, news)
}

func (h *handlers) getFinancials(w http.ResponseWriter, r *http.Request) {
	ticker := r.PathValue("ticker")
	if ticker == "" {
		writeError(w, http.StatusBadRequest, "ticker is required")
		return
	}
	if err := gfrpc.ValidateTicker(ticker); err != nil {
		writeError(w, http.StatusBadRequest, "invalid ticker: "+err.Error())
		return
	}

	tuple := gfrpc.TickerTuple(ticker)
	results, err := h.client.FetchTicker(r.Context(), ticker, []gfrpc.RPCRequest{
		gfrpc.FinancialsRequest(tuple),
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	raw, ok := results[gfrpc.MethodFinancials]
	if !ok {
		writeError(w, http.StatusNotFound, "no financial data")
		return
	}

	periods, err := decode.Financials(raw)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	filterType := r.URL.Query().Get("type")
	switch filterType {
	case "annual":
		periods = filterPeriods(periods, true)
	case "quarterly":
		periods = filterPeriods(periods, false)
	}

	writeJSON(w, http.StatusOK, periods)
}

func (h *handlers) getRelated(w http.ResponseWriter, r *http.Request) {
	ticker := r.PathValue("ticker")
	if ticker == "" {
		writeError(w, http.StatusBadRequest, "ticker is required")
		return
	}
	if err := gfrpc.ValidateTicker(ticker); err != nil {
		writeError(w, http.StatusBadRequest, "invalid ticker: "+err.Error())
		return
	}

	tuple := gfrpc.TickerTuple(ticker)
	results, err := h.client.FetchTicker(r.Context(), ticker, []gfrpc.RPCRequest{
		gfrpc.RelatedRequest(tuple),
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	raw, ok := results[gfrpc.MethodRelated]
	if !ok {
		writeError(w, http.StatusNotFound, "no related stocks data")
		return
	}

	stocks, err := decode.Related(raw)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, stocks)
}

func (h *handlers) getClassification(w http.ResponseWriter, r *http.Request) {
	ticker := r.PathValue("ticker")
	if ticker == "" {
		writeError(w, http.StatusBadRequest, "ticker is required")
		return
	}
	if err := gfrpc.ValidateTicker(ticker); err != nil {
		writeError(w, http.StatusBadRequest, "invalid ticker: "+err.Error())
		return
	}

	tuple := gfrpc.TickerTuple(ticker)
	results, err := h.client.FetchTicker(r.Context(), ticker, []gfrpc.RPCRequest{
		gfrpc.ClassificationRequest(tuple),
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	raw, ok := results[gfrpc.MethodClassification]
	if !ok {
		writeError(w, http.StatusNotFound, "no classification data")
		return
	}

	labels, err := decode.Classification(raw)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, labels)
}

func (h *handlers) getAnalyst(w http.ResponseWriter, r *http.Request) {
	ticker := r.PathValue("ticker")
	if ticker == "" {
		writeError(w, http.StatusBadRequest, "ticker is required")
		return
	}
	if err := gfrpc.ValidateTicker(ticker); err != nil {
		writeError(w, http.StatusBadRequest, "invalid ticker: "+err.Error())
		return
	}

	tuple := gfrpc.TickerTuple(ticker)
	results, err := h.client.FetchTicker(r.Context(), ticker, []gfrpc.RPCRequest{
		gfrpc.AnalystRequest(tuple),
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	raw, ok := results[gfrpc.MethodAnalyst]
	if !ok {
		writeError(w, http.StatusNotFound, "no analyst data")
		return
	}

	news, err := decode.Analyst(raw)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, news)
}

func (h *handlers) getContext(w http.ResponseWriter, r *http.Request) {
	ticker := r.PathValue("ticker")
	if ticker == "" {
		writeError(w, http.StatusBadRequest, "ticker is required")
		return
	}
	if err := gfrpc.ValidateTicker(ticker); err != nil {
		writeError(w, http.StatusBadRequest, "invalid ticker: "+err.Error())
		return
	}

	symbol := gfrpc.TickerSymbol(ticker)
	results, err := h.client.FetchTicker(r.Context(), ticker, []gfrpc.RPCRequest{
		gfrpc.StockContextRequest(symbol),
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	raw, ok := results[gfrpc.MethodStockContext]
	if !ok {
		writeError(w, http.StatusNotFound, "no context data")
		return
	}

	listings, err := decode.StockContext(raw)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, listings)
}

func (h *handlers) getFull(w http.ResponseWriter, r *http.Request) {
	ticker := r.PathValue("ticker")
	if ticker == "" {
		writeError(w, http.StatusBadRequest, "ticker is required")
		return
	}
	if err := gfrpc.ValidateTicker(ticker); err != nil {
		writeError(w, http.StatusBadRequest, "invalid ticker: "+err.Error())
		return
	}

	rangeStr := r.URL.Query().Get("range")
	if rangeStr == "" {
		rangeStr = "1M"
	}
	mode, ok := chartRangeMap[rangeStr]
	if !ok {
		mode = 3
	}

	tuple := gfrpc.TickerTuple(ticker)
	isCrypto := gfrpc.IsCrypto(ticker)

	results, err := h.client.FetchTicker(r.Context(), ticker, []gfrpc.RPCRequest{
		gfrpc.QuoteRequest(tuple),
		gfrpc.CompanyRequest(tuple),
		gfrpc.ChartRequest(tuple, mode),
		gfrpc.NewsRequest(isCrypto, tuple),
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	full := decodeFullQuote(results)
	if full.Quote == nil {
		writeError(w, http.StatusNotFound, "no data for ticker")
		return
	}

	writeJSON(w, http.StatusOK, full)
}

// decodeFullQuote decodes each part of a /v1/full batch. A missing or broken
// part stays empty, so the response carries every part that did decode; a
// decode error is logged.
func decodeFullQuote(results map[string]json.RawMessage) *models.FullQuote {
	full := &models.FullQuote{}
	var err error
	if raw, ok := results[gfrpc.MethodQuote]; ok {
		full.Quote, err = decode.Quote(raw)
		logPartError("quote", err)
	}
	if raw, ok := results[gfrpc.MethodCompany]; ok {
		full.Company, err = decode.Company(raw)
		logPartError("company", err)
	}
	if raw, ok := results[gfrpc.MethodChart]; ok {
		full.Chart, err = decode.Chart(raw)
		logPartError("chart", err)
	}
	if raw, ok := results[gfrpc.MethodNews]; ok {
		full.News, err = decode.News(raw)
		logPartError("news", err)
	}
	return full
}

func logPartError(part string, err error) {
	if err != nil {
		log.Printf("full: decode %s error: %v", part, err)
	}
}

func filterPeriods(periods []models.FinancialPeriod, annual bool) []models.FinancialPeriod {
	var filtered []models.FinancialPeriod
	for _, p := range periods {
		if p.IsAnnual == annual {
			filtered = append(filtered, p)
		}
	}
	return filtered
}
