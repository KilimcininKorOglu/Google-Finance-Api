package decode

import (
	"encoding/json"

	"github.com/kilimcininkoroglu/google-finance-api/internal/models"
)

// Analyst decodes the o6pODe payload. The structure is data[0] = a list of
// groups, each group = [tag, [articles]], where an article shares the news
// item layout [url, title, source, image, timestamp, ...]. Groups are
// flattened into a single de-duplicated news list.
func Analyst(raw json.RawMessage) ([]models.NewsItem, error) {
	arr, err := unmarshalNested(raw)
	if err != nil {
		return nil, err
	}

	groups := atSlice(arr, 0)
	if groups == nil {
		return nil, nil
	}

	seen := make(map[string]bool)
	var news []models.NewsItem
	for _, group := range groups {
		g, _ := group.([]any)
		for _, item := range atSlice(g, 1) {
			n, ok := decodeAnalystArticle(item)
			if !ok || seen[n.URL] {
				continue
			}
			seen[n.URL] = true
			news = append(news, n)
		}
	}

	return news, nil
}

// decodeAnalystArticle decodes one [url, title, source, image, timestamp, ...]
// article. It reports false for a short entry or an entry without a title.
func decodeAnalystArticle(item any) (models.NewsItem, bool) {
	a, _ := item.([]any)
	title := atString(a, 1)
	if len(a) < 3 || title == "" {
		return models.NewsItem{}, false
	}
	return models.NewsItem{
		URL:       atString(a, 0),
		Title:     title,
		Source:    atString(a, 2),
		Timestamp: atInt64(a, 4),
	}, true
}
