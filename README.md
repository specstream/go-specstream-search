# Go client for live web search, page extraction and the Google CSE, Bing, Tavily and Exa APIs

A Go package on the standard library (`net/http`, no dependencies) for [SpecStream](https://specstream.ai/search-api?src=gh-go), the live web data engine. One key answers SpecStream's own Search and Extract APIs and the drop-in routes that speak Google Custom Search, Bing Web Search v7, Tavily and Exa in their own request and reply shapes, so the structs your code already decodes keep working.

| Method | Route on `https://api.specstream.ai` | Key goes | Reply you read |
|---|---|---|---|
| `WebSearch` | `GET /v1/web-search` | `Authorization: Bearer` | `data.sources[]` |
| `Extract` | `POST /v1/extract` | `Authorization: Bearer` | `data.results[]`, page text as Markdown |
| `GoogleCSE` | `GET /customsearch/v1` | `key=` in the address | `items[]` |
| `Bing` | `GET /v7.0/search` | `Ocp-Apim-Subscription-Key` | `webPages.value[]` |
| `Tavily` | `POST /tavily/search` | `Authorization: Bearer` | `results[]` |
| `Exa` | `POST /exa/search` | `x-api-key` | `results[]` |

Every search runs on the fast tier: $1 per 1,000 searches, 937 ms median over 6,548 live calls in the 7 days to December 1, 2026. Google ends the Custom Search JSON API on January 1, 2027, and Microsoft retired the Bing Search APIs in August 2025; both requests answer here unchanged.

## Run

```bash
git clone https://github.com/specstream/go-specstream-search
cd go-specstream-search
go run ./cmd/specstream check          # live, free, no key
```

```
API reachable: 70 drop-in APIs on 78 routes at https://api.specstream.ai
  Google Custom Search JSON API    replaces https://www.googleapis.com
  Tavily                           replaces https://api.tavily.com
  Exa                              replaces https://api.exa.ai
  Bing Web Search API v7           replaces https://api.bing.microsoft.com/v7.0/search
```

Get a key under Agents & API at [specstream.ai/workspace](https://specstream.ai/workspace). A new account gets $2 of credit with no card, which is 2,000 fast searches.

```bash
export SPECSTREAM_API_KEY=your_key
go run ./cmd/specstream search "EU AI Act guidance for general purpose models"
go run ./cmd/specstream extract https://go.dev/doc/go1.22
go run ./cmd/specstream cse "best crm for startups"
go run ./cmd/specstream bing "best crm for startups"
go run ./cmd/specstream tavily "best crm for startups"
go run ./cmd/specstream exa "best crm for startups"
```

## In your code

```bash
go get github.com/specstream/go-specstream-search/specstream
```

```go
c := specstream.NewFromEnv() // reads SPECSTREAM_API_KEY

res, err := c.WebSearch(ctx, "latest PostgreSQL release notes", 10)
for _, s := range res.Sources {
	fmt.Println(s.Title, s.URL)
}

pages, err := c.Extract(ctx, []string{"https://www.postgresql.org/docs/release/"})
fmt.Println(pages[0].Text) // Markdown, also from PDFs and Office files
```

A reply outside 2xx comes back as `*specstream.APIError` with the status and the body in that route's own error shape, so a Bing caller still reads `InvalidAuthorization` and a Tavily caller still reads `detail.error`.

## Moving code you already have

Keep your client and change the base address:

```diff
- https://www.googleapis.com/customsearch/v1?key=GOOGLE_KEY&cx=CX&q=...
+ https://api.specstream.ai/customsearch/v1?key=SPECSTREAM_KEY&q=...
- https://api.bing.microsoft.com/v7.0/search
+ https://api.specstream.ai/v7.0/search
- https://api.tavily.com/search
+ https://api.specstream.ai/tavily/search
- https://api.exa.ai/search
+ https://api.specstream.ai/exa/search
```

`c.Dialects(ctx)` lists all 70 APIs SpecStream answers, live, each with the address it replaces and a cURL line. SerpApi, Serper, Brave, Firecrawl and Jina Reader are among them.

## Prices

| | Price |
|---|---|
| Free credit when you sign up | $2, which is 2,000 fast searches, no card |
| Fast search, every drop-in route | $1 per 1,000 |
| Extract API, page text as Markdown | $0.80 per 1,000 pages |
| [Monthly Pro Pass](https://specstream.ai/v1/billing/credit-plans/checkout?plan=starter) | $49 a month: 5,000 ready list rows a month and $49 of API credit |

## Links

* Search API: [specstream.ai/search-api](https://specstream.ai/search-api)
* Extract API: [specstream.ai/extract-api](https://specstream.ai/extract-api)
* Moving from Google Custom Search: [specstream.ai/migrate/google-cse](https://specstream.ai/migrate/google-cse)
* Moving from Bing Web Search v7: [specstream.ai/migrate/bing-web-search-v7](https://specstream.ai/migrate/bing-web-search-v7)
* Every drop-in API: [specstream.ai/migrate](https://specstream.ai/migrate)
* Prices: [specstream.ai/pricing](https://specstream.ai/pricing)

## Compare and switch

* Side by side: [SerpApi alternative](https://specstream.ai/alternatives/serpapi), [Exa alternative](https://specstream.ai/alternatives/exa), [Tavily alternative](https://specstream.ai/alternatives/tavily), [Firecrawl alternative](https://specstream.ai/alternatives/firecrawl)
* Every request ready to run in Postman: [SpecStream API collection](https://www.postman.com/specstream-9463290/specstream/collection/b1o0cmn/specstream-api)
* EU compliance data on the same key: [DORA Register of Information template](https://specstream.ai/dora-register-of-information-template), [NIS2 vendor monitoring](https://specstream.ai/nis2-vendor-monitoring), [EU AI Act vendor inventory](https://specstream.ai/eu-ai-act-vendor-inventory) and [due diligence answers](https://specstream.ai/compliance-ddq)
* Live web search and page text inside Clay tables: [specstream.ai/integrations/clay](https://specstream.ai/integrations/clay)
* Ready datasets searched in plain words: [dataset finder](https://specstream.ai/tools/dataset-finder), and the client tools with a DOI: [SpecStream tools](https://zenodo.org/records/23904369)
* Current offers: [specstream.ai/deals](https://specstream.ai/deals)
* Monthly plans: Starter $49, Growth $199 and Scale $499, each fee paid back as API credit; Enterprise from $2,500 a month. Every new account starts with $2 of credit, no card: [specstream.ai/pricing](https://specstream.ai/pricing)

## License

MIT
