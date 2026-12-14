package bgg

import (
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const DefaultGreekAuctionMetaThreadID int64 = 519589

var reGeeklistID = regexp.MustCompile(`(?i)boardgamegeek\.com/geeklist/(\d+)`)

type ThreadArticle struct {
	ID       int64
	Username string
	Link     string
	PostDate time.Time
	Subject  string
	Body     string
}

type threadXML struct {
	Articles struct {
		Article []threadArticleXML `xml:"article"`
	} `xml:"articles"`
}

type threadArticleXML struct {
	ID       int64  `xml:"id,attr"`
	Username string `xml:"username,attr"`
	Link     string `xml:"link,attr"`
	PostDate string `xml:"postdate,attr"`
	Subject  string `xml:"subject"`
	Body     string `xml:"body"`
}

func ParseGeeklistIDsFromHTML(body string) []int64 {
	body = html.UnescapeString(body)
	seen := map[int64]struct{}{}
	var out []int64
	for _, m := range reGeeklistID.FindAllStringSubmatch(body, -1) {
		if len(m) < 2 {
			continue
		}
		id, err := strconv.ParseInt(m[1], 10, 64)
		if err != nil || id == 0 {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func parseBGGThreadTime(raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, fmt.Errorf("empty time")
	}
	layouts := []string{
		time.RFC3339,
		"2006-01-02T15:04:05-07:00",
		time.RFC1123,
		time.RFC1123Z,
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, raw); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("unparseable time %q", raw)
}

func (c *Client) fetchThreadXML(ctx context.Context, threadID int64, q url.Values) ([]ThreadArticle, error) {
	if c.HTTP == nil {
		c.HTTP = &http.Client{Timeout: 30 * time.Second}
	}
	if c.BaseURL == "" {
		c.BaseURL = "https://boardgamegeek.com/xmlapi2"
	}
	if c.Token == "" {
		return nil, fmt.Errorf("bgg api token is not configured")
	}
	if c.MaxRetries <= 0 {
		c.MaxRetries = 6
	}

	q.Set("id", strconv.FormatInt(threadID, 10))
	u, err := url.Parse(c.BaseURL + "/thread")
	if err != nil {
		return nil, err
	}
	u.RawQuery = q.Encode()

	for attempt := 0; attempt <= c.MaxRetries; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", "servus-extapi-bgg-thread/1.0")
		req.Header.Set("Authorization", "Bearer "+c.Token)

		resp, err := c.HTTP.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			sleepWithJitter(attempt)
			continue
		}

		data, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			sleepWithJitter(attempt)
			continue
		}

		switch resp.StatusCode {
		case http.StatusOK:
			var parsed threadXML
			if err := xml.Unmarshal(data, &parsed); err != nil {
				return nil, fmt.Errorf("unmarshal thread xml: %w", err)
			}
			out := make([]ThreadArticle, 0, len(parsed.Articles.Article))
			for _, a := range parsed.Articles.Article {
				posted, err := parseBGGThreadTime(a.PostDate)
				if err != nil {
					posted = time.Time{}
				}
				out = append(out, ThreadArticle{
					ID:       a.ID,
					Username: a.Username,
					Link:     a.Link,
					PostDate: posted,
					Subject:  strings.TrimSpace(a.Subject),
					Body:     a.Body,
				})
			}
			return out, nil
		case http.StatusAccepted, http.StatusTooManyRequests:
			sleepWithJitter(attempt)
			continue
		default:
			return nil, fmt.Errorf("thread api status %d: %s", resp.StatusCode, string(data))
		}
	}

	return nil, fmt.Errorf("failed to fetch thread after %d retries", c.MaxRetries)
}

// GetLatestThreadArticles loads recent thread posts and returns the latest limit articles by post time.
func (c *Client) GetLatestThreadArticles(ctx context.Context, threadID int64, limit int) ([]ThreadArticle, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 1000 {
		limit = 1000
	}

	since := time.Now().UTC().AddDate(-1, 0, 0).Format("2006-01-02")
	q := url.Values{}
	q.Set("count", "500")
	q.Set("minarticledate", since)

	articles, err := c.fetchThreadXML(ctx, threadID, q)
	if err != nil {
		return nil, err
	}
	if len(articles) == 0 {
		q.Set("count", strconv.Itoa(limit))
		q.Del("minarticledate")
		articles, err = c.fetchThreadXML(ctx, threadID, q)
		if err != nil {
			return nil, err
		}
	}

	sort.SliceStable(articles, func(i, j int) bool {
		if articles[i].PostDate.Equal(articles[j].PostDate) {
			return articles[i].ID < articles[j].ID
		}
		return articles[i].PostDate.Before(articles[j].PostDate)
	})

	if len(articles) <= limit {
		return articles, nil
	}
	return articles[len(articles)-limit:], nil
}