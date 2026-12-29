package decode

import (
	"encoding/json"

	"github.com/kilimcininkoroglu/google-finance-api/internal/models"
)

// Transcript decodes an Iaiw6c payload. data[0][0] is [[ticker, exchange],
// year, quarter, [[segment, ...]], reports, recordings...], and each segment
// is [start, end, text, index, speaker, role, company]. Google sends [] or a
// header without segments when it has no transcript; both decode to nil.
func Transcript(raw json.RawMessage) (*models.Transcript, error) {
	arr, err := unmarshalNested(raw)
	if err != nil {
		return nil, err
	}

	call := atSlice(atSlice(arr, 0), 0)
	var segments []models.TranscriptSegment
	for _, item := range atSlice(atSlice(call, 3), 0) {
		if seg, ok := decodeTranscriptSegment(item); ok {
			segments = append(segments, seg)
		}
	}
	if len(segments) == 0 {
		return nil, nil
	}

	tickerArr := atSlice(call, 0)
	return &models.Transcript{
		Ticker:   atString(tickerArr, 0),
		Exchange: atString(tickerArr, 1),
		Year:     int(atFloat(call, 1)),
		Quarter:  int(atFloat(call, 2)),
		Segments: segments,
	}, nil
}

// decodeTranscriptSegment decodes one segment. It reports false when the
// segment has no text.
func decodeTranscriptSegment(item any) (models.TranscriptSegment, bool) {
	s, ok := item.([]any)
	text := atString(s, 2)
	if !ok || text == "" {
		return models.TranscriptSegment{}, false
	}
	return models.TranscriptSegment{
		Start:   atFloat(s, 0),
		End:     atFloat(s, 1),
		Speaker: atString(s, 4),
		Role:    atString(s, 5),
		Company: atString(s, 6),
		Text:    text,
	}, true
}
