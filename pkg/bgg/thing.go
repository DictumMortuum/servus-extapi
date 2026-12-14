package bgg

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

type thingResponse struct {
	Item thingItem `xml:"item"`
}

type thingItem struct {
	ID            int64              `xml:"id,attr"`
	Type          string             `xml:"type,attr"`
	Thumbnail     string             `xml:"thumbnail"`
	Image         string             `xml:"image"`
	Names         []thingName        `xml:"name"`
	YearPublished thingValue         `xml:"yearpublished"`
	MinPlayers    thingValue         `xml:"minplayers"`
	MaxPlayers    thingValue         `xml:"maxplayers"`
	Links         []thingLink        `xml:"link"`
	PollSummaries []thingPollSummary `xml:"poll-summary"`
	Statistics    thingStats         `xml:"statistics"`
}

type thingPollSummary struct {
	Name    string           `xml:"name,attr"`
	Results []thingPollValue `xml:"result"`
}

type thingPollValue struct {
	Name  string `xml:"name,attr"`
	Value string `xml:"value,attr"`
}

type thingName struct {
	Type      string `xml:"type,attr"`
	SortIndex string `xml:"sortindex,attr"`
	Value     string `xml:"value,attr"`
}

type thingValue struct {
	Value string `xml:"value,attr"`
}

type thingLink struct {
	Type  string `xml:"type,attr"`
	ID    string `xml:"id,attr"`
	Value string `xml:"value,attr"`
}

type thingStats struct {
	Ratings thingRatings `xml:"ratings"`
}

type thingRatings struct {
	Average       thingValue `xml:"average"`
	BayesAverage  thingValue `xml:"bayesaverage"`
	AverageWeight thingValue `xml:"averageweight"`
	Ranks         thingRanks `xml:"ranks"`
}

type thingRanks struct {
	Ranks []thingRank `xml:"rank"`
}

type thingRank struct {
	Name  string `xml:"name,attr"`
	Value string `xml:"value,attr"`
}

func (c *Client) GetThing(ctx context.Context, id int64) (map[string]any, error) {
	if c.HTTP == nil {
		c.HTTP = http.DefaultClient
	}
	if c.BaseURL == "" {
		c.BaseURL = "https://boardgamegeek.com/xmlapi2"
	}
	if c.Token == "" {
		return nil, fmt.Errorf("bgg api token is not configured")
	}

	u, err := url.Parse(c.BaseURL + "/thing")
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("id", strconv.FormatInt(id, 10))
	q.Set("stats", "1")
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
		return nil, fmt.Errorf("bgg api returned status %d", resp.StatusCode)
	}

	var parsed thingResponse
	if err := xml.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}

	return thingItemToBGGData(parsed.Item, id)
}

func thingItemToBGGData(item thingItem, id int64) (map[string]any, error) {
	if item.ID == 0 && id == 0 {
		return nil, fmt.Errorf("empty thing item")
	}
	if item.ID == 0 {
		item.ID = id
	}

	name := primaryName(item.Names)
	links := map[string][]map[string]string{}
	for _, link := range item.Links {
		if link.Type == "" {
			continue
		}
		links[link.Type] = append(links[link.Type], map[string]string{
			"objectid": link.ID,
			"name":     link.Value,
		})
	}

	rank := ""
	for _, r := range item.Statistics.Ratings.Ranks.Ranks {
		if r.Name == "boardgame" {
			rank = r.Value
			break
		}
	}

	square200 := square200FromThumbnail(item.Thumbnail)

	data := map[string]any{
		"objectid":      float64(item.ID),
		"name":          name,
		"yearpublished": item.YearPublished.Value,
		"minplayers":    item.MinPlayers.Value,
		"maxplayers":    item.MaxPlayers.Value,
		"rankinfo": []map[string]string{
			{"rank": rank},
		},
		"images": map[string]string{
			"square200": square200,
			"thumbnail": item.Thumbnail,
			"thumb":     item.Thumbnail,
			"image":     item.Image,
		},
		"preview": item.Image,
		"links": links,
		"stats": map[string]string{
			"average":      item.Statistics.Ratings.Average.Value,
			"bayesaverage": item.Statistics.Ratings.BayesAverage.Value,
			"avgweight":    item.Statistics.Ratings.AverageWeight.Value,
		},
		"polls": map[string]any{
			"boardgameweight": map[string]string{
				"averageweight": item.Statistics.Ratings.AverageWeight.Value,
			},
		},
	}

	for _, summary := range item.PollSummaries {
		if summary.Name != "suggested_numplayers" {
			continue
		}
		for _, result := range summary.Results {
			if result.Name == "bestwith" {
				applyUserPlayersBest(data, result.Value)
			}
		}
	}

	return data, nil
}

func applyUserPlayersBest(payload map[string]any, bestWith string) {
	re := regexp.MustCompile(`Best with (\d+)\s*[–-]\s*(\d+)`)
	matches := re.FindStringSubmatch(bestWith)
	if len(matches) != 3 {
		return
	}

	polls, _ := payload["polls"].(map[string]any)
	if polls == nil {
		polls = map[string]any{}
		payload["polls"] = polls
	}
	polls["userplayers"] = map[string]any{
		"best": []map[string]string{
			{"min": matches[1], "max": matches[2]},
		},
	}
}

func primaryName(names []thingName) string {
	for _, n := range names {
		if n.Type == "primary" {
			return n.Value
		}
	}
	if len(names) > 0 {
		return names[0].Value
	}
	return ""
}

func square200FromThumbnail(thumbnail string) string {
	if thumbnail == "" {
		return ""
	}
	if strings.Contains(thumbnail, "__square200/") {
		return thumbnail
	}
	return strings.Replace(thumbnail, "__small/img/", "__square200/img/", 1)
}
