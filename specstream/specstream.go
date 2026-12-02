// Package specstream is a client for SpecStream, the live web data engine, written on the Go standard library.
//
// One key answers SpecStream's own Search and Extract APIs and the drop-in routes that speak Google Custom
// Search, Bing Web Search v7, Tavily and Exa in their own request and reply shapes:
//
//	c := specstream.NewFromEnv()                         // reads SPECSTREAM_API_KEY
//	res, err := c.WebSearch(ctx, "EU AI Act guidance", 10) // GET  /v1/web-search, fast tier
//	pages, err := c.Extract(ctx, []string{"https://..."})  // POST /v1/extract, Markdown
//	cse, err := c.GoogleCSE(ctx, "best crm", 10)            // GET  /customsearch/v1
//	bing, err := c.Bing(ctx, "best crm", 10)                // GET  /v7.0/search
//	tav, err := c.Tavily(ctx, "best crm", 5)                // POST /tavily/search
//	exa, err := c.Exa(ctx, "best crm", 10)                  // POST /exa/search
//
// Dialects and FindLists need no key and cost nothing.
package specstream

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"
)

// DefaultBaseURL is SpecStream's API address. Every route below hangs off it.
const DefaultBaseURL = "https://api.specstream.ai"

const userAgent = "go-specstream-search/1.0"

// Client calls SpecStream. The zero value is not usable: build one with New or NewFromEnv.
type Client struct {
	APIKey  string
	BaseURL string
	HTTP    *http.Client
}

// New returns a client for the given key, with a 90 second timeout.
func New(apiKey string) *Client {
	return &Client{APIKey: apiKey, BaseURL: DefaultBaseURL, HTTP: &http.Client{Timeout: 90 * time.Second}}
}

// NewFromEnv reads SPECSTREAM_API_KEY. Create a key under Agents & API at https://specstream.ai/workspace.
func NewFromEnv() *Client { return New(os.Getenv("SPECSTREAM_API_KEY")) }

// ErrNoKey is returned by a keyed call when the client has no key.
var ErrNoKey = errors.New("set SPECSTREAM_API_KEY: create a key under Agents & API at https://specstream.ai/workspace")

// APIError is any reply outside 2xx. Body holds the reply as the route sent it, in that route's own error shape.
type APIError struct {
	Status int
	Body   string
}

func (e *APIError) Error() string {
	body := e.Body
	if len(body) > 300 {
		body = body[:300]
	}
	return fmt.Sprintf("HTTP %d: %s", e.Status, body)
}

func (c *Client) do(ctx context.Context, method, path string, query url.Values, headers map[string]string, body, out any) error {
	target := c.BaseURL + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return &APIError{Status: resp.StatusCode, Body: string(raw)}
	}
	return json.Unmarshal(raw, out)
}

func (c *Client) key() (string, error) {
	if c.APIKey == "" {
		return "", ErrNoKey
	}
	return c.APIKey, nil
}

func (c *Client) bearer() (map[string]string, error) {
	k, err := c.key()
	if err != nil {
		return nil, err
	}
	return map[string]string{"Authorization": "Bearer " + k}, nil
}

// Source is one result of the native Search API.
type Source struct {
	Title     string `json:"title"`
	URL       string `json:"url"`
	Snippet   string `json:"snippet"`
	Excerpt   string `json:"excerpt,omitempty"`
	Published string `json:"published,omitempty"`
}

// SearchResult is the data of GET /v1/web-search.
type SearchResult struct {
	Sources []Source `json:"sources"`
}

// WebSearch runs GET /v1/web-search on the fast tier: $1 per 1,000 searches of up to num results.
func (c *Client) WebSearch(ctx context.Context, q string, num int) (*SearchResult, error) {
	h, err := c.bearer()
	if err != nil {
		return nil, err
	}
	var out struct {
		Data SearchResult `json:"data"`
	}
	query := url.Values{"q": {q}, "num": {strconv.Itoa(num)}, "speed": {"fast"}}
	if err := c.do(ctx, http.MethodGet, "/v1/web-search", query, h, nil, &out); err != nil {
		return nil, err
	}
	return &out.Data, nil
}

// Page is one page read by the Extract API.
type Page struct {
	URL       string `json:"url"`
	Status    string `json:"status"`
	Title     string `json:"title"`
	Published string `json:"published,omitempty"`
	Text      string `json:"text"`
}

// Extract runs POST /v1/extract: the main text of 1 to 20 pages, PDFs and Office files as Markdown,
// $0.80 per 1,000 pages. A page with no text is not charged.
func (c *Client) Extract(ctx context.Context, urls []string) ([]Page, error) {
	h, err := c.bearer()
	if err != nil {
		return nil, err
	}
	if len(urls) > 20 {
		urls = urls[:20]
	}
	var out struct {
		Data struct {
			Results []Page `json:"results"`
		} `json:"data"`
	}
	body := map[string]any{"urls": urls, "format": "markdown"}
	if err := c.do(ctx, http.MethodPost, "/v1/extract", nil, h, body, &out); err != nil {
		return nil, err
	}
	return out.Data.Results, nil
}

// CSEResponse is the Google Custom Search JSON API reply, as Google's own clients read it.
type CSEResponse struct {
	SearchInformation struct {
		TotalResults string `json:"totalResults"`
	} `json:"searchInformation"`
	Items []struct {
		Title       string `json:"title"`
		Link        string `json:"link"`
		DisplayLink string `json:"displayLink"`
		Snippet     string `json:"snippet"`
	} `json:"items"`
}

// GoogleCSE answers GET /customsearch/v1 with key= in the address, as Google did.
// Google ends the Custom Search JSON API on January 1, 2027; this is the same request on SpecStream.
func (c *Client) GoogleCSE(ctx context.Context, q string, num int) (*CSEResponse, error) {
	k, err := c.key()
	if err != nil {
		return nil, err
	}
	var out CSEResponse
	query := url.Values{"key": {k}, "q": {q}, "num": {strconv.Itoa(num)}}
	if err := c.do(ctx, http.MethodGet, "/customsearch/v1", query, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BingResponse is the Bing Web Search API v7 reply.
type BingResponse struct {
	WebPages struct {
		TotalEstimatedMatches int `json:"totalEstimatedMatches"`
		Value                 []struct {
			Name    string `json:"name"`
			URL     string `json:"url"`
			Snippet string `json:"snippet"`
		} `json:"value"`
	} `json:"webPages"`
}

// Bing answers GET /v7.0/search with the Ocp-Apim-Subscription-Key header, as Bing did before it retired the API.
func (c *Client) Bing(ctx context.Context, q string, count int) (*BingResponse, error) {
	k, err := c.key()
	if err != nil {
		return nil, err
	}
	var out BingResponse
	query := url.Values{"q": {q}, "count": {strconv.Itoa(count)}}
	if err := c.do(ctx, http.MethodGet, "/v7.0/search", query, map[string]string{"Ocp-Apim-Subscription-Key": k}, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// TavilyResponse is the Tavily /search reply.
type TavilyResponse struct {
	Query   string `json:"query"`
	Results []struct {
		Title   string  `json:"title"`
		URL     string  `json:"url"`
		Content string  `json:"content"`
		Score   float64 `json:"score"`
	} `json:"results"`
	ResponseTime float64 `json:"response_time"`
}

// Tavily answers POST /tavily/search with a Bearer key, as api.tavily.com does.
func (c *Client) Tavily(ctx context.Context, q string, maxResults int) (*TavilyResponse, error) {
	h, err := c.bearer()
	if err != nil {
		return nil, err
	}
	var out TavilyResponse
	body := map[string]any{"query": q, "max_results": maxResults}
	if err := c.do(ctx, http.MethodPost, "/tavily/search", nil, h, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ExaResponse is the Exa /search reply.
type ExaResponse struct {
	RequestID string `json:"requestId"`
	Results   []struct {
		ID            string `json:"id"`
		URL           string `json:"url"`
		Title         string `json:"title"`
		PublishedDate string `json:"publishedDate"`
		Text          string `json:"text,omitempty"`
	} `json:"results"`
}

// Exa answers POST /exa/search with the x-api-key header, as api.exa.ai does.
func (c *Client) Exa(ctx context.Context, q string, numResults int) (*ExaResponse, error) {
	k, err := c.key()
	if err != nil {
		return nil, err
	}
	var out ExaResponse
	body := map[string]any{"query": q, "numResults": numResults}
	if err := c.do(ctx, http.MethodPost, "/exa/search", nil, map[string]string{"x-api-key": k}, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Dialect is one drop-in API SpecStream answers: its name, the address it replaces and a cURL example.
type Dialect struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Replaces string `json:"replaces"`
	Curl     string `json:"curl"`
}

// Dialects lists every drop-in route, live. No key, nothing charged.
func (c *Client) Dialects(ctx context.Context) ([]Dialect, error) {
	var out struct {
		Data struct {
			Dialects []Dialect `json:"dialects"`
		} `json:"data"`
	}
	if err := c.do(ctx, http.MethodGet, "/v1/search-dialects", nil, nil, nil, &out); err != nil {
		return nil, err
	}
	return out.Data.Dialects, nil
}

// List is one ready data list: its page on specstream.ai, title, row count and price of the whole list.
type List struct {
	Page     string  `json:"page"`
	Title    string  `json:"title"`
	Rows     int     `json:"rows"`
	PriceUSD float64 `json:"price_usd"`
}

// FindLists searches the ready data lists by words, largest first. No key, nothing charged.
func (c *Client) FindLists(ctx context.Context, q string, limit int) ([]List, error) {
	var out struct {
		Lists []List `json:"lists"`
	}
	query := url.Values{"q": {q}, "limit": {strconv.Itoa(limit)}}
	if err := c.do(ctx, http.MethodGet, "/v1/data/lists/search", query, nil, nil, &out); err != nil {
		return nil, err
	}
	return out.Lists, nil
}
