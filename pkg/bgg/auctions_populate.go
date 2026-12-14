package bgg

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"strings"
	"time"

	"github.com/DictumMortuum/servus-extapi/pkg/model"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

var (
	reAuctionEnded = regexp.MustCompile(`(?i)(έληξε|έληξαν|ολοκληρώ|closed|τερματί)`)
	reHTMLTags     = regexp.MustCompile(`<[^>]+>`)
	reWS           = regexp.MustCompile(`\s+`)
)

type PopulateAuctionEventsResult struct {
	PostsScanned   int           `json:"posts_scanned"`
	GeeklistsFound int           `json:"geeklists_found"`
	Created        int           `json:"created"`
	Updated        int           `json:"updated"`
	Events         []model.Event `json:"events"`
	Skipped        []string      `json:"skipped,omitempty"`
}

type geeklistPostContext struct {
	ArticleID int64
	Username  string
	PostDate  time.Time
	Snippet   string
	Body      string
}

// PopulateAuctionEventsFromThread scans the latest posts on a BGG forum thread, discovers geeklist
// auction links, enriches them from the BGG API, and upserts rows into tevents.
func PopulateAuctionEventsFromThread(ctx context.Context, db *gorm.DB, client *Client, threadID int64, latestPosts int) (PopulateAuctionEventsResult, error) {
	res := PopulateAuctionEventsResult{}
	if db == nil {
		return res, fmt.Errorf("db required")
	}
	if client == nil {
		return res, fmt.Errorf("bgg client required")
	}
	if threadID == 0 {
		threadID = DefaultGreekAuctionMetaThreadID
	}
	if latestPosts <= 0 {
		latestPosts = 10
	}

	if err := waitForBGGAPI(ctx); err != nil {
		return res, err
	}
	articles, err := client.GetLatestThreadArticles(ctx, threadID, latestPosts)
	if err != nil {
		return res, err
	}
	res.PostsScanned = len(articles)

	byGeeklist := map[int64]geeklistPostContext{}
	for _, art := range articles {
		ids := ParseGeeklistIDsFromHTML(art.Body)
		bodyPlain := plainPostBody(art.Body)
		for _, gid := range ids {
			prev, exists := byGeeklist[gid]
			if exists && !art.PostDate.After(prev.PostDate) {
				continue
			}
			byGeeklist[gid] = geeklistPostContext{
				ArticleID: art.ID,
				Username:  art.Username,
				PostDate:  art.PostDate,
				Snippet:   trimSnippet(bodyPlain),
				Body:      bodyPlain,
			}
		}
	}
	res.GeeklistsFound = len(byGeeklist)

	metaThreadID := threadID

	for gid, postCtx := range byGeeklist {
		meta := map[string]any{
			"bgg_thread_article_id": postCtx.ArticleID,
			"announcement_author":     postCtx.Username,
		}
		srcPayload, _ := json.Marshal(map[string]any{
			"thread_id":   threadID,
			"article_id":  postCtx.ArticleID,
			"geeklist_id": gid,
		})
		sources := []model.EventSource{
			{Provider: "bgg", ExternalId: fmt.Sprintf("%d", gid)},
			{Provider: "bgg_thread", ExternalId: fmt.Sprintf("%d", postCtx.ArticleID), Payload: datatypes.JSON(srcPayload)},
		}

		ev, created, err := UpsertAuctionEventFromGeeklist(ctx, db, client, gid, AuctionAnnouncement{
			Snippet: postCtx.Snippet,
			Body:    postCtx.Body,
			Meta:    meta,
		}, &metaThreadID, sources)
		if err != nil {
			res.Skipped = append(res.Skipped, fmt.Sprintf("geeklist %d: %v", gid, err))
			continue
		}
		if created {
			res.Created++
		} else {
			res.Updated++
		}
		res.Events = append(res.Events, ev)
	}

	return res, nil
}

func plainPostBody(body string) string {
	body = html.UnescapeString(body)
	body = reHTMLTags.ReplaceAllString(body, " ")
	return strings.TrimSpace(reWS.ReplaceAllString(body, " "))
}

func trimSnippet(s string) string {
	if len(s) <= 280 {
		return s
	}
	return s[:277] + "..."
}

func inferAuctionStatus(startsAt time.Time, endsAt *time.Time, body string) string {
	now := time.Now().UTC()
	plain := strings.ToLower(body)
	if reAuctionEnded.MatchString(plain) {
		return "ended"
	}
	if endsAt != nil && !endsAt.IsZero() && endsAt.Before(now) {
		return "ended"
	}
	if startsAt.After(now) {
		return "scheduled"
	}
	return "live"
}