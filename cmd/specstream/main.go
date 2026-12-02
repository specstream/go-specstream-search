// Command specstream searches and reads the live web through SpecStream from the terminal.
//
//	go run ./cmd/specstream check                    no key, nothing charged
//	go run ./cmd/specstream search "EU AI Act guidance"
//	go run ./cmd/specstream extract https://example.com/page
//	go run ./cmd/specstream cse|bing|tavily|exa "best crm for startups"
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/specstream/go-specstream-search/specstream"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: specstream check | search <q> | extract <url>... | cse <q> | bing <q> | tavily <q> | exa <q>")
		os.Exit(2)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	c := specstream.NewFromEnv()
	cmd, rest := os.Args[1], os.Args[2:]
	q := strings.Join(rest, " ")
	if err := run(ctx, c, cmd, q, rest); err != nil {
		var apiErr *specstream.APIError
		if errors.As(err, &apiErr) {
			fmt.Fprintln(os.Stderr, apiErr.Error())
		} else {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(1)
	}
}

func run(ctx context.Context, c *specstream.Client, cmd, q string, rest []string) error {
	switch cmd {
	case "check":
		return check(ctx, c)
	case "search":
		res, err := c.WebSearch(ctx, q, 10)
		if err != nil {
			return err
		}
		for i, s := range res.Sources {
			fmt.Printf("%d. %s\n   %s\n", i+1, s.Title, s.URL)
		}
	case "extract":
		pages, err := c.Extract(ctx, rest)
		if err != nil {
			return err
		}
		for _, p := range pages {
			text := p.Text
			if len(text) > 600 {
				text = text[:600]
			}
			fmt.Printf("# %s (%s, %s)\n%s\n\n", p.Title, p.URL, p.Status, text)
		}
	case "cse":
		res, err := c.GoogleCSE(ctx, q, 10)
		if err != nil {
			return err
		}
		for i, it := range res.Items {
			fmt.Printf("%d. %s\n   %s\n", i+1, it.Title, it.Link)
		}
	case "bing":
		res, err := c.Bing(ctx, q, 10)
		if err != nil {
			return err
		}
		for i, it := range res.WebPages.Value {
			fmt.Printf("%d. %s\n   %s\n", i+1, it.Name, it.URL)
		}
	case "tavily":
		res, err := c.Tavily(ctx, q, 5)
		if err != nil {
			return err
		}
		for i, it := range res.Results {
			fmt.Printf("%d. %s\n   %s\n", i+1, it.Title, it.URL)
		}
	case "exa":
		res, err := c.Exa(ctx, q, 10)
		if err != nil {
			return err
		}
		for i, it := range res.Results {
			fmt.Printf("%d. %s\n   %s\n", i+1, it.Title, it.URL)
		}
	default:
		return fmt.Errorf("unknown command %q", cmd)
	}
	return nil
}

// check makes live calls that need no key and cost nothing, then says whether a key is set.
func check(ctx context.Context, c *specstream.Client) error {
	dialects, err := c.Dialects(ctx)
	if err != nil {
		return err
	}
	names := map[string]bool{}
	for _, d := range dialects {
		names[d.Name] = true
	}
	fmt.Printf("API reachable: %d drop-in APIs on %d routes at %s\n", len(names), len(dialects), c.BaseURL)
	for _, d := range dialects {
		switch d.ID {
		case "google", "bing", "tavily", "exa":
			fmt.Printf("  %-32s replaces %s\n", d.Name, d.Replaces)
		}
	}
	lists, err := c.FindLists(ctx, "trucking companies", 3)
	if err != nil {
		return err
	}
	for _, l := range lists {
		fmt.Printf("  ready list: %9d rows  %s\n", l.Rows, l.Page)
	}
	if c.APIKey == "" {
		fmt.Println("SPECSTREAM_API_KEY is not set: search, extract and the drop-in routes need it (Agents & API at https://specstream.ai/workspace)")
	}
	return nil
}
