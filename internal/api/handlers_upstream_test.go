package api

import (
	"testing"

	"github.com/kilimcininkoroglu/google-finance-api/internal/models"
)

// The Google Finance quote page loads ticker news with kA4MVd [5, 12, [tuple]]
// for every asset type, crypto included (captured from the BTC-USD page). The
// news fixture shares that layout; its first story comes from News Corp.
func TestNewsUsesQuotePageRequest(t *testing.T) {
	h := useFakeGoogle(t, map[string]answerFunc{
		"kA4MVd": func(p []any) string {
			if paramsEqual(p, `[5,12,[[null,null,["BTC","USD"]]]]`) {
				return "ka4mvd-market-news.json"
			}
			return ""
		},
	})

	r := newTickerRequest("/v1/news/BTC-USD", "BTC-USD")
	var got []models.NewsItem
	getJSONRequest(t, h.getNews, r, &got)
	if len(got) == 0 || got[0].Source != "News Corp" {
		t.Errorf("news %+v, want the recorded stories", got)
	}
}
