package decode

import (
	"encoding/json"
	"fmt"

	"github.com/kilimcininkoroglu/google-finance-api/internal/models"
)

func Chart(raw json.RawMessage) (*models.ChartData, error) {
	arr, err := unmarshalNested(raw)
	if err != nil {
		return nil, err
	}

	chartRoot := drillDown(arr, 0, 0)
	if chartRoot == nil {
		return nil, nil
	}

	chart := &models.ChartData{
		PreviousClose: atFloat(chartRoot, 6),
	}

	periods := atSlice(chartRoot, 3)
	if periods == nil {
		return chart, nil
	}

	for _, p := range periods {
		period, _ := p.([]any)
		for _, pt := range atSlice(period, 1) {
			if cp, ok := decodeChartPoint(pt); ok {
				chart.Points = append(chart.Points, cp)
			}
		}
	}

	return chart, nil
}

// decodeChartPoint decodes one [[year, month, day, ...], [price, ...], volume]
// entry. It reports false when the date or the price array is missing.
func decodeChartPoint(pt any) (models.ChartPoint, bool) {
	point, _ := pt.([]any)
	dateArr := atSlice(point, 0)
	priceArr := atSlice(point, 1)
	if dateArr == nil || priceArr == nil {
		return models.ChartPoint{}, false
	}

	y := int(atFloat(dateArr, 0))
	m := int(atFloat(dateArr, 1))
	d := int(atFloat(dateArr, 2))
	cp := models.ChartPoint{
		Date:  fmt.Sprintf("%d-%02d-%02d", y, m, d),
		Price: atFloat(priceArr, 0),
	}
	if at(point, 2) != nil {
		vol := int64(atFloat(point, 2))
		cp.Volume = &vol
	}
	return cp, true
}
