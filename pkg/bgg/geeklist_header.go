package bgg

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type GeeklistHeader struct {
	ID       int64
	Title    string
	Username string
	PostDate time.Time
	Link     string
}

type geeklistHeaderXML struct {
	XMLName  xml.Name `xml:"geeklist"`
	ID       int64    `xml:"id,attr"`
	Title    string   `xml:"title"`
	Username string   `xml:"username"`
	PostDate string   `xml:"postdate"`
	Link     string   `xml:"link"`
}

func (c *Client) GetGeeklistHeader(ctx context.Context, geeklistID int64) (GeeklistHeader, error) {
	if geeklistID == 0 {
		return GeeklistHeader{}, fmt.Errorf("geeklist id required")
	}
	if c.HTTP == nil {
		c.HTTP = &http.Client{Timeout: 30 * time.Second}
	}
	if c.BaseURL == "" {
		c.BaseURL = "https://boardgamegeek.com/xmlapi2"
	}
	if c.Token == "" {
		return GeeklistHeader{}, fmt.Errorf("bgg api token is not configured")
	}
	if c.MaxRetries <= 0 {
		c.MaxRetries = 6
	}

	u, err := url.Parse(c.BaseURL + "/geeklist/" + strconv.FormatInt(geeklistID, 10))
	if err != nil {
		return GeeklistHeader{}, err
	}
	q := u.Query()
	q.Set("comments", "0")
	u.RawQuery = q.Encode()

	for attempt := 0; attempt <= c.MaxRetries; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
		if err != nil {
			return GeeklistHeader{}, err
		}
		req.Header.Set("User-Agent", "servus-extapi-bgg-geeklist/1.0")
		req.Header.Set("Authorization", "Bearer "+c.Token)

		resp, err := c.HTTP.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return GeeklistHeader{}, ctx.Err()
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
			var parsed geeklistHeaderXML
			if err := xml.Unmarshal(data, &parsed); err != nil {
				return GeeklistHeader{}, fmt.Errorf("unmarshal geeklist xml: %w", err)
			}
			posted, _ := parseBGGThreadTime(parsed.PostDate)
			id := parsed.ID
			if id == 0 {
				id = geeklistID
			}
			link := strings.TrimSpace(parsed.Link)
			if link == "" {
				link = "https://boardgamegeek.com/geeklist/" + strconv.FormatInt(id, 10)
			}
			return GeeklistHeader{
				ID:       id,
				Title:    strings.TrimSpace(parsed.Title),
				Username: strings.TrimSpace(parsed.Username),
				PostDate: posted,
				Link:     link,
			}, nil
		case http.StatusAccepted, http.StatusTooManyRequests:
			sleepWithJitter(attempt)
			continue
		default:
			return GeeklistHeader{}, fmt.Errorf("geeklist api status %d: %s", resp.StatusCode, string(data))
		}
	}

	return GeeklistHeader{}, fmt.Errorf("failed to fetch geeklist after %d retries", c.MaxRetries)
}