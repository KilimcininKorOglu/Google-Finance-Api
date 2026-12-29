package gfrpc

const (
	MethodQuote          = "gCvqoe"
	MethodCompany        = "HqGpWd"
	MethodClassification = "uwlMvd"
	MethodFinancials     = "Pr8h2e"
	MethodChart          = "AiCwsd"
	MethodNews           = "nBEQBc"
	MethodAnalyst        = "o6pODe"
	MethodRelated        = "SICF5d"
	MethodStockContext   = "mKsvE"
	MethodMarketIndices  = "Xhdx2e"
	MethodMarketMovers   = "NATg1"
	MethodTrending       = "lvVhof"
	MethodEarnings       = "RmdyKd"
	MethodTopHeadline    = "kA4MVd"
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

func NewsRequest(isCrypto bool, tuple []any) RPCRequest {
	newsType := 5
	if isCrypto {
		newsType = 6
	}
	return RPCRequest{ID: MethodNews, Params: []any{newsType, 3, []any{tuple}}}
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
	return RPCRequest{ID: MethodMarketIndices, Params: []any{nil, 1}}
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
