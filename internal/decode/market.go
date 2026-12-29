package decode

import (
	"encoding/json"
	"fmt"

	"github.com/kilimcininkoroglu/google-finance-api/internal/models"
)

func MarketIndices(raw json.RawMessage) ([]models.MarketIndex, error) {
	arr, err := unmarshalNested(raw)
	if err != nil {
		return nil, err
	}

	var indices []models.MarketIndex
	findQuotableItems(arr, func(a []any) {
		mi := extractMarketItem(a)
		indices = append(indices, models.MarketIndex{
			Ticker:        mi.ticker,
			Name:          mi.name,
			Price:         mi.price,
			Change:        mi.change,
			ChangePercent: mi.changePercent,
		})
	})

	return indices, nil
}

func isQuotableItem(a []any) bool {
	if len(a) < 6 {
		return false
	}
	tickerArr, ok1 := a[1].([]any)
	priceArr, ok2 := a[5].([]any)
	if !ok1 || !ok2 || len(tickerArr) < 2 || len(priceArr) < 1 {
		return false
	}
	_, isStr := tickerArr[0].(string)
	return isStr
}

func findQuotableItems(obj []any, fn func([]any)) {
	if isQuotableItem(obj) {
		fn(obj)
		return
	}
	for _, item := range obj {
		if child, ok := item.([]any); ok {
			findQuotableItems(child, fn)
		}
	}
}

func MarketMovers(raw json.RawMessage) ([]models.MarketMover, error) {
	arr, err := unmarshalNested(raw)
	if err != nil {
		return nil, err
	}

	var movers []models.MarketMover
	findQuotableItems(arr, func(a []any) {
		mi := extractMarketItem(a)
		movers = append(movers, models.MarketMover{
			Ticker:        mi.ticker,
			Name:          mi.name,
			Price:         mi.price,
			Change:        mi.change,
			ChangePercent: mi.changePercent,
		})
	})

	return movers, nil
}

func Trending(raw json.RawMessage) ([]models.MarketMover, error) {
	return MarketMovers(raw)
}

// Sectors decodes the vNewwe sector list. Each row holds the sector quote at
// index 19 in the layout findQuotableItems knows; the row's own number at
// index 2 is not the displayed price, so only the nested quote is read.
func Sectors(raw json.RawMessage) ([]models.MarketIndex, error) {
	return MarketIndices(raw)
}

// Earnings decodes the RmdyKd calendar. data[5] lists the events, each
// [[ticker, exchange], [year, month, day], title, [quote...], ...], where the
// quote holds the company name at index 2.
func Earnings(raw json.RawMessage) ([]models.EarningsEvent, error) {
	arr, err := unmarshalNested(raw)
	if err != nil {
		return nil, err
	}

	var events []models.EarningsEvent
	for _, item := range atSlice(arr, 5) {
		if ev, ok := decodeEarningsEvent(item); ok {
			events = append(events, ev)
		}
	}
	return events, nil
}

// decodeEarningsEvent decodes one calendar entry. It reports false when the
// entry has no [ticker, exchange] pair.
func decodeEarningsEvent(item any) (models.EarningsEvent, bool) {
	e, _ := item.([]any)
	tickerArr := atSlice(e, 0)
	if len(tickerArr) < 2 {
		return models.EarningsEvent{}, false
	}

	ev := models.EarningsEvent{
		Ticker:   atString(tickerArr, 0),
		Exchange: atString(tickerArr, 1),
		Name:     atString(atSlice(e, 3), 2),
	}
	if d := atSlice(e, 1); len(d) >= 3 {
		ev.Date = fmt.Sprintf("%d-%02d-%02d", int(atFloat(d, 0)), int(atFloat(d, 1)), int(atFloat(d, 2)))
	}
	return ev, true
}

// TopHeadline returns the first story of a market news payload, which shares
// the news item layout.
func TopHeadline(raw json.RawMessage) (*models.Headline, error) {
	news, err := News(raw)
	if err != nil || len(news) == 0 {
		return nil, err
	}
	return &models.Headline{Title: news[0].Title, URL: news[0].URL, Source: news[0].Source}, nil
}

func Related(raw json.RawMessage) ([]models.RelatedStock, error) {
	arr, err := unmarshalNested(raw)
	if err != nil {
		return nil, err
	}

	var stocks []models.RelatedStock
	findQuotableItems(arr, func(a []any) {
		mi := extractMarketItem(a)
		stocks = append(stocks, models.RelatedStock{
			Ticker:        mi.ticker,
			Name:          mi.name,
			Price:         mi.price,
			Change:        mi.change,
			ChangePercent: mi.changePercent,
		})
	})

	return stocks, nil
}

type marketItem struct {
	ticker, name                 string
	price, change, changePercent float64
}

func extractMarketItem(a []any) marketItem {
	mi := marketItem{
		name: atString(a, 2),
	}

	tickerArr := atSlice(a, 1)
	if len(tickerArr) >= 2 {
		mi.ticker = atString(tickerArr, 0) + ":" + atString(tickerArr, 1)
	}

	priceArr := atSlice(a, 5)
	if priceArr != nil {
		mi.price = atFloat(priceArr, 0)
		mi.change = atFloat(priceArr, 1)
		mi.changePercent = atFloat(priceArr, 2)
	}

	return mi
}
