package decode

import (
	"encoding/json"

	"github.com/kilimcininkoroglu/google-finance-api/internal/models"
)

// CongressTrades decodes the trade list of a K5Y6Xb payload. data[1] holds the
// latest trades (Google sends up to 10), each [id, transactionDate, ticker,
// type, amount, disclosureDate, title and name, name, chamber, party,
// district, owner]. data[0] (annual holdings) and data[4] (SEC insider
// filings) are other datasets, so they are not read.
func CongressTrades(raw json.RawMessage) ([]models.CongressTrade, error) {
	arr, err := unmarshalNested(raw)
	if err != nil {
		return nil, err
	}

	var trades []models.CongressTrade
	for _, item := range atSlice(arr, 1) {
		t, ok := item.([]any)
		if !ok || atString(t, 7) == "" {
			continue
		}
		trades = append(trades, models.CongressTrade{
			Member:          atString(t, 7),
			Chamber:         atString(t, 8),
			Party:           atString(t, 9),
			District:        atString(t, 10),
			Type:            atString(t, 3),
			Amount:          atString(t, 4),
			Owner:           atString(t, 11),
			TransactionDate: atString(t, 1),
			DisclosureDate:  atString(t, 5),
		})
	}
	return trades, nil
}
