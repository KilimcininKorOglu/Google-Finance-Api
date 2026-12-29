package decode

import (
	"encoding/json"
	"fmt"

	"github.com/kilimcininkoroglu/google-finance-api/internal/models"
)

func Financials(raw json.RawMessage) ([]models.FinancialPeriod, error) {
	arr, err := unmarshalNested(raw)
	if err != nil {
		return nil, err
	}

	root := drillDown(arr, 0, 0)
	if root == nil {
		return nil, nil
	}

	periods := decodePeriods(atSlice(root, 0), false)
	return append(periods, decodePeriods(atSlice(root, 1), true)...), nil
}

// decodePeriods decodes quarterly entries [year, quarter, [data...]] or annual
// entries [year, [data...]]. FiscalEnd is the period label: "2025-Q3" for a
// quarter, "2025" for a year.
func decodePeriods(entries []any, isAnnual bool) []models.FinancialPeriod {
	dataIdx := 2
	if isAnnual {
		dataIdx = 1
	}

	var periods []models.FinancialPeriod
	for _, entry := range entries {
		e, ok := entry.([]any)
		data := atSlice(e, dataIdx)
		if !ok || data == nil {
			continue
		}
		fp := decodeFinancialData(data, isAnnual)
		fp.FiscalEnd = fmt.Sprintf("%d", int(atFloat(e, 0)))
		if !isAnnual {
			fp.FiscalEnd += fmt.Sprintf("-Q%d", int(atFloat(e, 1)))
		}
		periods = append(periods, fp)
	}
	return periods
}

// decodeFinancialData maps one period's data array. The bounds-safe helpers
// return the zero value for an index the array does not have.
func decodeFinancialData(d []any, isAnnual bool) models.FinancialPeriod {
	return models.FinancialPeriod{
		IsAnnual:          isAnnual,
		Revenue:           atFloat(d, 0),
		NetIncome:         atFloat(d, 1),
		EPS:               atFloat(d, 2),
		OperatingMargin:   atFloat(d, 3),
		OperatingIncome:   atFloat(d, 4),
		EBITDA:            atFloat(d, 7),
		SharesOutstanding: atFloat(d, 8),
		EPSDiluted:        atFloat(d, 9),
		RevenueGrowthYoY:  atFloat(d, 11),
		Currency:          atString(d, 16),
		PERatio:           atFloat(d, 18),
		TotalAssets:       atFloat(d, 19),
		TotalLiabilities:  atFloat(d, 20),
		TotalEquity:       atFloat(d, 21),
		OperatingCashFlow: atFloat(d, 24),
		ProfitMargin:      atFloat(d, 29),
		FreeCashFlow:      atFloat(d, 32),
		CapEx:             atFloat(d, 34),
	}
}
