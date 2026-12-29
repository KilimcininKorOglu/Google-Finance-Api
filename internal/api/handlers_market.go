package api

import (
	"net/http"
	"net/url"
	"strconv"

	"github.com/kilimcininkoroglu/google-finance-api/internal/decode"
	"github.com/kilimcininkoroglu/google-finance-api/internal/gfrpc"
)

func (h *handlers) getMarketIndices(w http.ResponseWriter, r *http.Request) {
	results, err := h.client.FetchMarket(r.Context(), []gfrpc.RPCRequest{
		gfrpc.MarketIndicesRequest(),
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	raw, ok := results[gfrpc.MethodMarketIndices]
	if !ok {
		writeError(w, http.StatusNotFound, "no indices data")
		return
	}

	indices, err := decode.MarketIndices(raw)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, indices)
}

var moverCategories = map[string]bool{"most-active": true, "gainers": true, "losers": true}

// moversQuery reads the category, count and offset parameters of
// /v1/market/movers. Every invalid value falls back to its default
// (most-active, 10, 0), so the endpoint never rejects a request.
func moversQuery(q url.Values) (string, int, int) {
	category := q.Get("category")
	if !moverCategories[category] {
		category = "most-active"
	}

	count := 10
	if parsed, err := strconv.Atoi(q.Get("count")); err == nil && parsed > 0 && parsed <= 100 {
		count = parsed
	}

	offset := 0
	if parsed, err := strconv.Atoi(q.Get("offset")); err == nil && parsed >= 0 {
		offset = parsed
	}

	return category, count, offset
}

func (h *handlers) getMarketMovers(w http.ResponseWriter, r *http.Request) {
	category, count, offset := moversQuery(r.URL.Query())

	results, err := h.client.FetchMarket(r.Context(), []gfrpc.RPCRequest{
		gfrpc.MarketMoversRequest([]string{category}, count, offset),
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	raw, ok := results[gfrpc.MethodMarketMovers]
	if !ok {
		writeError(w, http.StatusNotFound, "no movers data")
		return
	}

	movers, err := decode.MarketMovers(raw)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, movers)
}

func (h *handlers) getTrending(w http.ResponseWriter, r *http.Request) {
	results, err := h.client.FetchMarket(r.Context(), []gfrpc.RPCRequest{
		gfrpc.TrendingRequest(),
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	raw, ok := results[gfrpc.MethodTrending]
	if !ok {
		writeError(w, http.StatusNotFound, "no trending data")
		return
	}

	trending, err := decode.Trending(raw)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, trending)
}

func (h *handlers) getEarnings(w http.ResponseWriter, r *http.Request) {
	results, err := h.client.FetchMarket(r.Context(), []gfrpc.RPCRequest{
		gfrpc.EarningsRequest(),
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	raw, ok := results[gfrpc.MethodEarnings]
	if !ok {
		writeError(w, http.StatusNotFound, "no earnings data")
		return
	}

	events, err := decode.Earnings(raw)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, events)
}

func (h *handlers) getHeadlines(w http.ResponseWriter, r *http.Request) {
	results, err := h.client.FetchMarket(r.Context(), []gfrpc.RPCRequest{
		gfrpc.TopHeadlineRequest(),
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	raw, ok := results[gfrpc.MethodTopHeadline]
	if !ok {
		writeError(w, http.StatusNotFound, "no headline data")
		return
	}

	headline, err := decode.TopHeadline(raw)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, headline)
}
