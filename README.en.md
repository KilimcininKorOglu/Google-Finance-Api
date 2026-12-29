# Google Finance API

Zero-dependency Go REST API that wraps Google Finance's internal RPC endpoint.

No API key required. Fetches price quotes, company info, charts, news, financial statements and market data in a single HTTP request.

[Turkce README](README.md)

## Demo

**https://finance.hermestech.uk**

A landing page in the style of a 2000-era web portal, with a live price feed, an interactive API explorer, and OpenAPI documentation.

## Installation

```bash
go build -o google-finance-api ./cmd/server
```

## Usage

```bash
./google-finance-api
```

Default port: `8080`. To change:

```bash
PORT=3000 ./google-finance-api
```

## Docker

```bash
docker compose up -d
```

The Compose stack is reachable on host port `8190` (container port `8080`): `http://localhost:8190`

Logs and shutdown:

```bash
docker compose logs -f
docker compose down
```

## Ticker Format

| Type   | Format           | Example       |
|--------|------------------|---------------|
| Stock  | SYMBOL:EXCHANGE  | GOOGL:NASDAQ  |
| Index  | .SYMBOL:EXCHANGE | .DJI:INDEXDJX |
| Crypto | BASE-QUOTE       | BTC-USD       |
| Forex  | BASE-QUOTE       | EUR-USD       |
| ETF    | SYMBOL:EXCHANGE  | SPY:NYSEARCA  |

## API Endpoints

### Ticker-Based

```
GET /v1/quote/{ticker}
GET /v1/company/{ticker}
GET /v1/chart/{ticker}?range=1M
GET /v1/news/{ticker}
GET /v1/financials/{ticker}?type=quarterly
GET /v1/related/{ticker}
GET /v1/classification/{ticker}
GET /v1/analyst/{ticker}
GET /v1/context/{ticker}
GET /v1/congress/{ticker}
GET /v1/transcript/{ticker}
GET /v1/summary/{ticker}
GET /v1/full/{ticker}?range=1M
```

`/v1/classification` returns descriptive labels (e.g. Most active, Stock, US listed security). `/v1/analyst` returns curated news and analysis articles. `/v1/context` returns the same instrument listed across different exchanges.

`/v1/congress` returns the latest trades (up to 10) that members of the US Congress disclosed for the stock: member, chamber, party, trade type, amount range, and the trade and disclosure dates. `/v1/transcript` returns the transcript of the latest earnings call. Each passage has its start and end second, speaker, role, and company.

`/v1/summary` returns the summary that Google generates with AI, with its bullish and bearish points. The `disclaimer` field of the response says that AI generated the text and that it may include mistakes.

Google supplies these three mostly for US stocks. When it has no data, `/v1/transcript` and `/v1/summary` return 404 and `/v1/congress` returns `null`.

### Market

```
GET /v1/market/indices
GET /v1/market/movers?category=most-active&count=10&offset=0
GET /v1/market/trending
GET /v1/market/earnings
GET /v1/market/headlines
GET /v1/market/sectors
```

`/v1/market/earnings` returns upcoming earnings announcements with their day (`2027-01-05`). `/v1/market/sectors` returns the US equity sector indices (Technology, Energy, Health care, and others).

### Live Data

```
GET /v1/live              SSE live price stream (15 second interval)
GET /v1/live/snapshot     Instant price JSON
```

Live feed tracks 8 tickers: GOOGL, AAPL, MSFT, BTC-USD, THYAO:IST, USD-TRY, EUR-TRY, EUR-USD.

### System

```
GET /healthz              Health check + version info
GET /openapi.json         OpenAPI 3.1 specification
GET /index.html.md        Markdown twin of the landing page (for LLMs)
GET /llms.txt             llmstxt.org entry point
GET /sitemap.xml          Crawlable page list
GET /robots.txt           Crawler rules
```

None of these five documents is a file. Each is rendered from the endpoint catalog per request, so they can never list an endpoint the server does not serve.

## Examples

Stock quote:

```bash
curl https://finance.hermestech.uk/v1/quote/GOOGL:NASDAQ
```

```json
{
  "ticker": "GOOGL",
  "exchange": "NASDAQ",
  "name": "Alphabet Inc Class A",
  "type": "stock",
  "currency": "USD",
  "timezone": "America/New_York",
  "price": 344.40,
  "change": 5.51,
  "changePercent": 1.63,
  "previousClose": 338.89,
  "afterHours": {
    "price": 343.59,
    "change": -0.81,
    "changePercent": -0.24
  }
}
```

Company info:

```bash
curl https://finance.hermestech.uk/v1/company/AAPL:NASDAQ
```

```json
{
  "description": "Apple Inc. is an American multinational technology company...",
  "ceo": "Tim Cook",
  "employees": 166000,
  "marketCap": 3979467061957,
  "open": 272.76,
  "high": 273.06,
  "low": 269.65,
  "fiftyTwoWeekHigh": 288.61,
  "fiftyTwoWeekLow": 193.25,
  "peRatio": 34.29,
  "volume": 41339643,
  "sector": "Computers, Peripherals, and Software"
}
```

Full data (quote + company + chart + news):

```bash
curl https://finance.hermestech.uk/v1/full/AAPL:NASDAQ?range=1Y
```

Financial statements (annual):

```bash
curl https://finance.hermestech.uk/v1/financials/MSFT:NASDAQ?type=annual
```

```json
[
  {
    "fiscalEnd": "2025",
    "isAnnual": true,
    "currency": "USD",
    "revenue": 281724000000,
    "netIncome": 101832000000,
    "eps": 13.64,
    "peRatio": 19.55
  }
]
```

Crypto:

```bash
curl https://finance.hermestech.uk/v1/quote/BTC-USD
```

```json
{
  "ticker": "BTC-USD",
  "name": "Bitcoin (BTC / USD)",
  "type": "crypto",
  "price": 74039.75,
  "change": -142.28,
  "changePercent": -0.19,
  "previousClose": 74182.03
}
```

Earnings call transcript:

```bash
curl https://finance.hermestech.uk/v1/transcript/GOOGL:NASDAQ
```

```json
{
  "ticker": "GOOGL",
  "exchange": "NASDAQ",
  "year": 2026,
  "quarter": 3,
  "segments": [
    {
      "start": 0.02,
      "end": 30.32,
      "speaker": "Operator",
      "text": "Welcome, everyone. Thank you for standing by for the Alphabet Third Quarter 2026 earnings conference call..."
    }
  ]
}
```

Market indices:

```bash
curl https://finance.hermestech.uk/v1/market/indices
```

Sector indices:

```bash
curl https://finance.hermestech.uk/v1/market/sectors
```

## Chart Ranges

| Value | Period       |
|-------|--------------|
| 1D    | 1 day        |
| 5D    | 5 days       |
| 1M    | 1 month      |
| 6M    | 6 months     |
| YTD   | Year to date |
| 1Y    | 1 year       |
| 5Y    | 5 years      |
| MAX   | All time     |

## Project Structure

```
cmd/server/main.go                Entry point, graceful shutdown
internal/gfrpc/client.go          Google Finance RPC client
internal/gfrpc/codec.go           batchexecute request/response codec
internal/gfrpc/tuple.go           Ticker tuple conversion
internal/gfrpc/methods.go         RPC method definitions
internal/decode/                  Positional array decoders
internal/api/server.go            Route registration (driven by the endpoint catalog)
internal/api/docs.go              Endpoint catalog; llms.txt, index.html.md, sitemap.xml, robots.txt renderers
internal/api/openapi.go           OpenAPI 3.1 specification renderer
internal/api/handlers.go          Ticker-based handlers
internal/api/handlers_research.go Congress, transcript and summary handlers
internal/api/handlers_market.go   Market endpoint handlers
internal/api/handlers_sse.go      SSE live price stream
internal/api/handlers_web.go      Base URL resolution and document serving
internal/api/middleware.go        CORS, logging, recovery
internal/models/                  Data models
web/index.html                    Retro portal landing page
```

## License

MIT
