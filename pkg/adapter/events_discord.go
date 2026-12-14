package adapter

import (
	"context"
	"fmt"
	"strconv"

	"github.com/DictumMortuum/servus-extapi/pkg/bgg"
	"github.com/DictumMortuum/servus-extapi/pkg/config"
	"github.com/DictumMortuum/servus-extapi/pkg/discord"
	"github.com/DictumMortuum/servus-extapi/pkg/model"
)

func PopulateEventsFromDiscord(req *model.Map, res *model.Map) error {
	DB, err := req.GetGorm()
	if err != nil {
		return err
	}

	channels := discord.ParseChannelIDs(config.Cfg.DiscordChannelIDs)
	if raw, ok := req.Get("channel_ids"); ok {
		channels = discord.ParseChannelIDs(fmt.Sprint(raw))
	}
	if len(channels) == 0 {
		return fmt.Errorf("discord_channel_ids not configured")
	}
	if config.Cfg.DiscordBotToken == "" {
		return fmt.Errorf("discord bot token is not configured")
	}

	limit := config.Cfg.DiscordScanLimit
	if limit <= 0 {
		limit = 50
	}
	if raw, ok := req.Get("limit"); ok {
		if n, err := strconv.Atoi(fmt.Sprint(raw)); err == nil && n > 0 {
			limit = n
		}
	}
	if limit > 100 {
		limit = 100
	}

	var bggClient *bgg.Client
	if config.Cfg.BggToken != "" {
		bggClient = bgg.NewClient(config.Cfg.BggToken)
	}

	out, err := discord.ScanChannels(context.Background(), DB, discord.ScanOptions{
		Token:       config.Cfg.DiscordBotToken,
		GuildID:     config.Cfg.DiscordGuildID,
		ChannelIDs:  channels,
		Limit:       limit,
		SkipBotAuth: true,
		BggClient:   bggClient,
	})
	if err != nil {
		return err
	}

	res.Set("data", out)
	return nil
}