# Google Finance API

Google Finance'ın dahili RPC endpoint'ini sarmalayan, sıfır bağımlılıklı Go REST API.

API anahtarı gerektirmez. Tek bir HTTP isteği ile fiyat, şirket bilgisi, grafik, haber, finansal tablo ve piyasa verileri getirir.

[English README](README.en.md)

## Demo

**https://finance.hermestech.uk**

2000'ler web portalı tarzındaki ana sayfa, canlı fiyat akışı, interaktif API explorer ve OpenAPI dokümantasyonu sunar.

## Kurulum

```bash
go build -o google-finance-api ./cmd/server
```

## Çalıştırma

```bash
./google-finance-api
```

Varsayılan port: `8080`. Değiştirmek için:

```bash
PORT=3000 ./google-finance-api
```

## Docker

```bash
docker compose up -d
```

Compose yığını host portu `8190` üzerinden erişilir (konteyner içi `8080`): `http://localhost:8190`

Durdurma ve loglar:

```bash
docker compose logs -f
docker compose down
```

## Ticker Formatı

| Tür    | Format        | Örnek         |
|--------|---------------|---------------|
| Hisse  | SEMBOL:BORSA  | THYAO:IST     |
| Endeks | .SEMBOL:BORSA | .DJI:INDEXDJX |
| Kripto | BAZ-KARŞI     | BTC-USD       |
| Döviz  | BAZ-KARŞI     | EUR-USD       |
| ETF    | SEMBOL:BORSA  | SPY:NYSEARCA  |

## API Endpoint'leri

### Ticker Bazlı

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

`/v1/classification` sınıflandırma etiketlerini (örn. Most active, Stock, US listed security) döndürür. `/v1/analyst` seçilmiş haber ve analiz makalelerini döndürür. `/v1/context` aynı enstrümanın farklı borsalardaki listelemelerini döndürür.

`/v1/congress` ABD Kongre üyelerinin hissede bildirdiği son işlemleri (en fazla 10) döndürür: üye, meclis, parti, işlem türü, tutar aralığı, işlem ve bildirim tarihi. `/v1/transcript` son bilanço görüşmesinin (earnings call) metnini döndürür. Her bölümde başlangıç ve bitiş saniyesi, konuşmacı, unvan ve şirket bulunur.

`/v1/summary` Google'ın yapay zeka ile ürettiği özeti, olumlu (`bullish`) ve olumsuz (`bearish`) görüşleri döndürür. Yanıttaki `disclaimer` alanı, metnin yapay zeka ile üretildiğini ve hata içerebileceğini belirtir.

Google bu üç veriyi en çok ABD hisseleri için sağlar. `THYAO:IST` için `/v1/summary` veri döndürür. Ancak `/v1/congress` boş yanıt (`null`), `/v1/transcript` ise 404 döndürür.

### Piyasa

```
GET /v1/market/indices
GET /v1/market/movers?category=most-active&count=10&offset=0
GET /v1/market/trending
GET /v1/market/earnings
GET /v1/market/headlines
GET /v1/market/sectors
```

`/v1/market/earnings` yaklaşan bilanço açıklamalarını gün tarihiyle (`2027-01-05`) döndürür. `/v1/market/sectors` ABD hisse sektör endekslerini (Technology, Energy, Health care ve diğerleri) döndürür.

### Canlı Veri

```
GET /v1/live              SSE canlı fiyat akışı (15 saniye aralık)
GET /v1/live/snapshot     Anlık fiyat JSON
```

Canlı akış 8 ticker izler: GOOGL, AAPL, MSFT, BTC-USD, THYAO:IST, USD-TRY, EUR-TRY, EUR-USD.

### Sistem

```
GET /healthz              Sağlık kontrolü + versiyon bilgisi
GET /openapi.json         OpenAPI 3.1 spesifikasyonu
GET /index.html.md        Ana sayfanın Markdown karşılığı (LLM'ler için)
GET /llms.txt             llmstxt.org giriş noktası
GET /sitemap.xml          Taranabilir sayfa listesi
GET /robots.txt           Crawler kuralları
```

Bu beş doküman dosya değildir. Her istekte endpoint kataloğundan üretilir, bu yüzden sunucunun servis etmediği bir endpoint'i asla listeleyemezler.

## Örnekler

Hisse fiyatı:

```bash
curl https://finance.hermestech.uk/v1/quote/THYAO:IST
```

```json
{
  "ticker": "THYAO",
  "exchange": "IST",
  "name": "Turk Hava Yollari AO",
  "type": "stock",
  "currency": "TRY",
  "timezone": "Europe/Istanbul",
  "price": 325.00,
  "change": 1.50,
  "changePercent": 0.46,
  "previousClose": 323.50
}
```

Şirket bilgisi:

```bash
curl https://finance.hermestech.uk/v1/company/GARAN:IST
```

```json
{
  "description": "Garanti BBVA is a Turkish financial services company...",
  "ceo": "Mahmut Akten",
  "employees": 23152,
  "marketCap": 579600000000,
  "open": 138.80,
  "high": 139.90,
  "low": 136.40,
  "fiftyTwoWeekHigh": 169.70,
  "fiftyTwoWeekLow": 98.75,
  "peRatio": 5.28,
  "volume": 28709397,
  "sector": "Bank"
}
```

Tam veri (fiyat + şirket + grafik + haber):

```bash
curl https://finance.hermestech.uk/v1/full/ASELS:IST?range=1Y
```

Finansal tablolar (yıllık):

```bash
curl https://finance.hermestech.uk/v1/financials/KCHOL:IST?type=annual
```

```json
[
  {
    "fiscalEnd": "2025",
    "isAnnual": true,
    "currency": "TRY",
    "revenue": 2757295000000,
    "netIncome": 22001000000,
    "epsDiluted": 8.68,
    "peRatio": 2.84
  }
]
```

Kripto:

```bash
curl https://finance.hermestech.uk/v1/quote/BTC-USD
```

Yapay zeka özeti:

```bash
curl https://finance.hermestech.uk/v1/summary/THYAO:IST
```

```json
{
  "summary": "Turk Hava Yollari AO advanced over the past month, supported by higher load factors and strong cargo demand...",
  "bullish": [
    { "title": "Expanding Load Factors and Cargo Growth", "text": "..." }
  ],
  "bearish": [
    { "title": "November Passenger Traffic Decline", "text": "..." }
  ],
  "disclaimer": "Generated by Google with AI from web sources. AI content may include mistakes."
}
```

Piyasa endeksleri:

```bash
curl https://finance.hermestech.uk/v1/market/indices
```

Sektör endeksleri:

```bash
curl https://finance.hermestech.uk/v1/market/sectors
```

## Grafik Aralıkları

| Değer | Anlam        |
|-------|--------------|
| 1D    | 1 gün        |
| 5D    | 5 gün        |
| 1M    | 1 ay         |
| 6M    | 6 ay         |
| YTD   | Yıl başı     |
| 1Y    | 1 yıl        |
| 5Y    | 5 yıl        |
| MAX   | Tüm zamanlar |

## Yapı

```
cmd/server/main.go                Giriş noktası, graceful shutdown
internal/gfrpc/client.go          Google Finance RPC istemcisi
internal/gfrpc/codec.go           batchexecute istek/yanıt kodlayıcı
internal/gfrpc/tuple.go           Ticker tuple dönüştürme
internal/gfrpc/methods.go         RPC metot tanımları
internal/decode/                  Pozisyonel dizi çözücüleri
internal/api/server.go            Route kaydı (endpoint kataloğu üzerinden)
internal/api/docs.go              Endpoint kataloğu; llms.txt, index.html.md, sitemap.xml, robots.txt üreticileri
internal/api/openapi.go           OpenAPI 3.1 spesifikasyon üreticisi
internal/api/handlers.go          Ticker bazlı handler'lar
internal/api/handlers_research.go Congress, transcript ve özet handler'ları
internal/api/handlers_market.go   Piyasa endpoint handler'ları
internal/api/handlers_sse.go      SSE canlı fiyat akışı
internal/api/handlers_web.go      Base URL çözümleme ve doküman servisi
internal/api/middleware.go        CORS, logging, recovery
internal/models/                  Veri modelleri
web/index.html                    Retro portal tarzı ana sayfa
```

## Lisans

MIT
