package api

import (
	"strings"
	"testing"

	"github.com/kilimcininkoroglu/google-finance-api/internal/models"
)

// The Google Finance home page asks for movers with NATg1
// [[categories], count, 0]; category 2 is the daily gainers list. The fixture
// is a recorded gainers payload: NGL:NYSE, IONQ:NYSE, MRNA:NASDAQ.
func TestMarketMoversReturnsGainers(t *testing.T) {
	h := useFakeGoogle(t, map[string]answerFunc{
		"NATg1": func(p []any) string {
			if len(p) == 3 && paramsEqual(p[:1], `[[2]]`) && paramsEqual(p[2:], `[0]`) {
				return "natg1-gainers.json"
			}
			return ""
		},
	})

	tests := []struct {
		query string
		want  []string
	}{
		{"category=gainers&count=2", []string{"NGL:NYSE", "IONQ:NYSE"}},
		{"category=gainers&count=2&offset=1", []string{"IONQ:NYSE", "MRNA:NASDAQ"}},
		{"category=gainers&count=5&offset=2", []string{"MRNA:NASDAQ"}},
	}
	for _, tt := range tests {
		var got []models.MarketMover
		getJSON(t, h.getMarketMovers, "/v1/market/movers?"+tt.query, &got)
		var tickers []string
		for _, m := range got {
			tickers = append(tickers, m.Ticker)
		}
		if strings.Join(tickers, ",") != strings.Join(tt.want, ",") {
			t.Errorf("%s: got %v, want %v", tt.query, tickers, tt.want)
		}
	}
}

// The Google Finance home page numbers its mover lists 1 most active,
// 2 gainers, 3 losers; /v1/market/movers defaults to most-active (docs.go).
// The fake answers only the expected list number, so a swapped mapping gets
// an empty payload and no movers.
func TestMarketMoversSendsCategoryListNumber(t *testing.T) {
	cases := map[string]string{
		"":                     `[[1]]`,
		"category=most-active": `[[1]]`,
		"category=gainers":     `[[2]]`,
		"category=losers":      `[[3]]`,
		"category=unknown":     `[[1]]`,
	}
	for query, wantList := range cases {
		h := useFakeGoogle(t, map[string]answerFunc{
			"NATg1": func(p []any) string {
				if len(p) == 3 && paramsEqual(p[:1], wantList) {
					return "natg1-gainers.json"
				}
				return ""
			},
		})
		var got []models.MarketMover
		getJSON(t, h.getMarketMovers, "/v1/market/movers?"+query, &got)
		if len(got) == 0 {
			t.Errorf("%q: no movers, want NATg1 list %s", query, wantList)
		}
	}
}

// The earnings calendar page loads RmdyKd [2,0]. The first recorded event is
// RPM International (RPM:NYSE) on 2027-01-05.
func TestMarketEarningsReturnsCalendar(t *testing.T) {
	h := useFakeGoogle(t, map[string]answerFunc{
		"RmdyKd": func(p []any) string {
			if paramsEqual(p, `[2,0]`) {
				return "rmdykd-earnings.json"
			}
			return ""
		},
	})

	var got []models.EarningsEvent
	getJSON(t, h.getEarnings, "/v1/market/earnings", &got)
	want := models.EarningsEvent{Ticker: "RPM", Exchange: "NYSE", Name: "RPM International", Date: "2027-01-05"}
	if len(got) == 0 || got[0] != want {
		t.Errorf("first event %+v, want %+v", got, want)
	}
}

// The home page loads market news with kA4MVd [2, n]. The first recorded
// story is a MarketWatch article published by News Corp.
func TestMarketHeadlineReturnsTopStory(t *testing.T) {
	h := useFakeGoogle(t, map[string]answerFunc{
		"kA4MVd": func(p []any) string {
			if len(p) == 2 && paramsEqual(p[:1], `[2]`) {
				return "ka4mvd-market-news.json"
			}
			return ""
		},
	})

	var got *models.Headline
	getJSON(t, h.getHeadlines, "/v1/market/headlines", &got)
	if got == nil || !strings.HasPrefix(got.Title, "Net-zero economy? GDP could show no growth") ||
		got.Source != "News Corp" || !strings.HasPrefix(got.URL, "https://www.marketwatch.com/story/net-zero-economy") {
		t.Errorf("headline %+v, want the MarketWatch net-zero economy story", got)
	}
}

// The Google Finance sidebar loads "Equity sectors" with vNewwe
// [null,[null,1],null,null,1]. Each row carries the sector quote at index 19;
// the row's own number at index 2 (1711.12 for Industrials) is not the price
// the page shows, the quote's 1702.34 is.
func TestMarketSectorsReturnsSectorQuotes(t *testing.T) {
	h := useFakeGoogle(t, map[string]answerFunc{
		"vNewwe": func(p []any) string {
			if paramsEqual(p, `[null,[null,1],null,null,1]`) {
				return "vnewwe-sectors.json"
			}
			return ""
		},
	})

	var got []models.MarketIndex
	getJSON(t, h.getMarketSectors, "/v1/market/sectors", &got)
	want := []models.MarketIndex{
		{Ticker: "SIXI:INDEXCBOE", Name: "Industrials", Price: 1702.34, Change: -10.170044, ChangePercent: -0.5938677},
		{Ticker: "SIXE:INDEXCBOE", Name: "Energy", Price: 1327.27, Change: 14.22998, ChangePercent: 1.0837431},
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("sectors %+v, want %+v", got, want)
	}
}
