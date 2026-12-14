package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/DictumMortuum/servus-extapi/pkg/bgg"
	"github.com/DictumMortuum/servus-extapi/pkg/config"
	"github.com/DictumMortuum/servus-extapi/pkg/db"
	"github.com/urfave/cli/v2"
)

func populateAuctions(c *cli.Context) error {
	if config.Cfg.BggToken == "" {
		return fmt.Errorf("bgg api token is not configured")
	}

	threadID := c.Int64("thread")
	if threadID == 0 {
		threadID = bgg.DefaultGreekAuctionMetaThreadID
	}
	posts := c.Int("posts")
	if posts <= 0 {
		posts = 10
	}

	gormDB, sqlDB, err := db.Gorm()
	if err != nil {
		return err
	}
	defer sqlDB.Close()

	client := bgg.NewClient(config.Cfg.BggToken)
	out, err := bgg.PopulateAuctionEventsFromThread(context.Background(), gormDB, client, threadID, posts)
	if err != nil {
		return err
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}