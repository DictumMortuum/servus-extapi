package adapter

import (
	"context"
	"fmt"
	"strconv"

	"github.com/DictumMortuum/servus-extapi/pkg/bgg"
	"github.com/DictumMortuum/servus-extapi/pkg/config"
	"github.com/DictumMortuum/servus-extapi/pkg/model"
)

// PopulateAuctionEventsFromBGGThread loads the latest posts from a BGG meta-thread and upserts auction events.
func PopulateAuctionEventsFromBGGThread(req *model.Map, res *model.Map) error {
	DB, err := req.GetGorm()
	if err != nil {
		return err
	}

	threadID := bgg.DefaultGreekAuctionMetaThreadID
	if raw, ok := req.Get("thread_id"); ok {
		threadID, _ = strconv.ParseInt(fmt.Sprint(raw), 10, 64)
	}
	posts := 10
	if raw, ok := req.Get("posts"); ok {
		if n, err := strconv.Atoi(fmt.Sprint(raw)); err == nil && n > 0 {
			posts = n
		}
	}
	if posts > 50 {
		posts = 50
	}
	if threadID == 0 {
		threadID = bgg.DefaultGreekAuctionMetaThreadID
	}

	if config.Cfg.BggToken == "" {
		return fmt.Errorf("bgg api token is not configured")
	}

	client := bgg.NewClient(config.Cfg.BggToken)
	out, err := bgg.PopulateAuctionEventsFromThread(context.Background(), DB, client, threadID, posts)
	if err != nil {
		return err
	}

	res.Set("data", out)
	return nil
}