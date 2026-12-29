package gfrpc

const (
	MethodQuote          = "gCvqoe"
	MethodCompany        = "JL8oKc"
	MethodClassification = "uwlMvd"
	MethodFinancials     = "Pr8h2e"
	MethodChart          = "c2u4wc"
	MethodNews           = "kA4MVd"
	MethodAnalyst        = "o6pODe"
	MethodRelated        = "SICF5d"
	MethodStockContext   = "mKsvE"
	MethodMarketIndices  = "hgueg"
	MethodMarketMovers   = "NATg1"
	MethodTrending       = "lvVhof"
	MethodEarnings       = "RmdyKd"
	MethodTopHeadline    = "kA4MVd"
	MethodSectors        = "vNewwe"
	MethodCongress       = "K5Y6Xb"
	MethodTranscript     = "Iaiw6c"
	MethodSummary        = "Ax3cwd"
)

func QuoteRequest(tuple []any) RPCRequest {
	return RPCRequest{ID: MethodQuote, Params: []any{[]any{tuple}, 1}}
}

func CompanyRequest(tuple []any) RPCRequest {
	return RPCRequest{ID: MethodCompany, Params: []any{[]any{tuple}}}
}

func FinancialsRequest(tuple []any) RPCRequest {
	return RPCRequest{ID: MethodFinancials, Params: []any{[]any{tuple}}}
}

func ChartRequest(tuple []any, mode int) RPCRequest {
	return RPCRequest{ID: MethodChart, Params: []any{[]any{tuple}, mode}}
}

// NewsRequest asks for the news of one ticker (list 5), with the parameters
// the Google Finance quote page sends for every asset type. Google can send
// more stories than the 12 asked for.
func NewsRequest(tuple []any) RPCRequest {
	return RPCRequest{ID: MethodNews, Params: []any{5, 12, []any{tuple}}}
}

func RelatedRequest(tuple []any) RPCRequest {
	return RPCRequest{ID: MethodRelated, Params: []any{tuple, 18}}
}

func ClassificationRequest(tuple []any) RPCRequest {
	return RPCRequest{ID: MethodClassification, Params: []any{[]any{tuple}}}
}

func AnalystRequest(tuple []any) RPCRequest {
	return RPCRequest{ID: MethodAnalyst, Params: []any{tuple}}
}

func StockContextRequest(symbol string) RPCRequest {
	return RPCRequest{ID: MethodStockContext, Params: []any{symbol}}
}

func MarketIndicesRequest() RPCRequest {
	return RPCRequest{ID: MethodMarketIndices, Params: []any{1}}
}

// MarketMoversRequest asks for the first count items of one mover list
// (1 most active, 2 gainers, 3 losers). The RPC has no offset: a non-zero third
// parameter adds a second copy of every item, so it stays 0.
func MarketMoversRequest(category, count int) RPCRequest {
	return RPCRequest{ID: MethodMarketMovers, Params: []any{[]int{category}, count, 0}}
}

func TrendingRequest() RPCRequest {
	return RPCRequest{ID: MethodTrending, Params: []any{18}}
}

// EarningsRequest asks for the upcoming earnings calendar, with the parameters
// the Google Finance earnings page sends.
func EarningsRequest() RPCRequest {
	return RPCRequest{ID: MethodEarnings, Params: []any{2, 0}}
}

// TopHeadlineRequest asks for the market news list of the Google Finance home
// page; its first story is the top headline.
func TopHeadlineRequest() RPCRequest {
	return RPCRequest{ID: MethodTopHeadline, Params: []any{2, 20}}
}

// SectorsRequest asks for the equity sector indices, with the parameters the
// Google Finance sidebar sends.
func SectorsRequest() RPCRequest {
	return RPCRequest{ID: MethodSectors, Params: []any{nil, []any{nil, 1}, nil, nil, 1}}
}

// CongressRequest asks for the trades that members of the US Congress
// disclosed for one ticker, as the Google Finance quote page does.
func CongressRequest(tuple []any) RPCRequest {
	return RPCRequest{ID: MethodCongress, Params: []any{tuple}}
}

// TranscriptRequest asks for the transcript of the latest earnings call, with
// the parameters the Google Finance earnings tab sends.
func TranscriptRequest(tuple []any) RPCRequest {
	return RPCRequest{ID: MethodTranscript, Params: []any{tuple, nil, nil, nil, nil, 1}}
}

// SummaryRequest asks for the AI-generated outlook that the Google Finance
// quote page shows as "Perspectives from across the web".
func SummaryRequest(tuple []any) RPCRequest {
	return RPCRequest{ID: MethodSummary, Params: []any{tuple}}
}
