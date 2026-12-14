package bgg

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
)

// BoardgameSearchHit is a boardgame row from the BGG XML search API (not persisted).
type BoardgameSearchHit struct {
	Id   int64
	Name string
	Year int64
}

type xmlSearchItems struct {
	Items []xmlSearchItem `xml:"item"`
}

type xmlSearchItem struct {
	Type          string            `xml:"type,attr"`
	Id            int64             `xml:"id,attr"`
	Names         []xmlSearchName   `xml:"name"`
	YearPublished xmlSearchYear     `xml:"yearpublished"`
}

type xmlSearchName struct {
	Type  string `xml:"type,attr"`
	Value string `xml:"value,attr"`
}

type xmlSearchYear struct {
	Value string `xml:"value,attr"`
}

// SearchBoardgamesByName queries BGG XML API2 for boardgames only (no accessories/expansions).
func SearchBoardgamesByName(ctx context.Context, token, term string) ([]BoardgameSearchHit, error) {
	return NewClient(token).SearchBoardgames(ctx, term)
}

// SearchBoardgames runs a authenticated BGG search (same Bearer token as /thing).
func (c *Client) SearchBoardgames(ctx context.Context, term string) ([]BoardgameSearchHit, error) {
	term = strings.TrimSpace(term)
	if term == "" {
		return nil, nil
	}
	if c.Token == "" {
		return nil, fmt.Errorf("bgg api token is not configured")
	}

	if err := waitForBGGAPI(ctx); err != nil {
		return nil, err
	}

	if c.HTTP == nil {
		c.HTTP = http.DefaultClient
	}
	if c.BaseURL == "" {
		c.BaseURL = "https://boardgamegeek.com/xmlapi2"
	}

	u, err := url.Parse(c.BaseURL + "/search")
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("query", term)
	q.Set("type", "boardgame")
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusUnauthorized {
		return nil, fmt.Errorf("bgg api unauthorized")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bgg search: HTTP %d", resp.StatusCode)
	}

	return ParseBoardgameSearchXML(body)
}

// ParseBoardgameSearchXML turns BGG search XML into boardgame hits (no accessories).
func ParseBoardgameSearchXML(body []byte) ([]BoardgameSearchHit, error) {
	var parsed xmlSearchItems
	if err := xml.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}
	return hitsFromXMLItems(parsed.Items), nil
}

func hitsFromXMLItems(items []xmlSearchItem) []BoardgameSearchHit {
	byID := map[int64]BoardgameSearchHit{}
	for _, item := range items {
		if item.Type != "" && item.Type != "boardgame" {
			continue
		}
		if item.Id == 0 {
			continue
		}
		name := primarySearchName(item.Names)
		if name == "" {
			continue
		}
		var year int64
		if item.YearPublished.Value != "" {
			year, _ = strconv.ParseInt(item.YearPublished.Value, 10, 64)
		}
		byID[item.Id] = BoardgameSearchHit{
			Id:   item.Id,
			Name: name,
			Year: year,
		}
	}

	out := make([]BoardgameSearchHit, 0, len(byID))
	for _, h := range byID {
		out = append(out, h)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name == out[j].Name {
			return out[i].Id < out[j].Id
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out
}

func primarySearchName(names []xmlSearchName) string {
	for _, n := range names {
		if n.Type == "primary" && n.Value != "" {
			return n.Value
		}
	}
	for _, n := range names {
		if n.Value != "" {
			return n.Value
		}
	}
	return ""
}