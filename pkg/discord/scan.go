package discord

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/DictumMortuum/servus-extapi/pkg/bgg"
	"github.com/DictumMortuum/servus-extapi/pkg/model"
	"github.com/bwmarrin/discordgo"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const maxMessagesPerChannel = 100

var (
	reDiscordEvent = regexp.MustCompile(`(?i)(δημοπρασ|dimoprasia|\bauction\b|meetup|παρεάκι|tournament|τουρνουα|stream|convention|εκδήλωσ)`)
)

type ScanOptions struct {
	Token       string
	GuildID     string
	ChannelIDs  []string
	Limit       int
	SkipBotAuth bool
	BggClient   *bgg.Client
}

type ScanResult struct {
	ChannelsScanned int           `json:"channels_scanned"`
	MessagesScanned int           `json:"messages_scanned"`
	AuctionsTouched int           `json:"auctions_touched"`
	OtherEvents     int           `json:"other_events"`
	Created         int           `json:"created"`
	Updated         int           `json:"updated"`
	Events          []model.Event `json:"events"`
	Skipped         []string      `json:"skipped,omitempty"`
}

func ParseChannelIDs(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

// ScanChannels fetches recent messages from configured channels and upserts tevents.
func ScanChannels(ctx context.Context, db *gorm.DB, opt ScanOptions) (ScanResult, error) {
	res := ScanResult{}
	if db == nil {
		return res, fmt.Errorf("db required")
	}
	if opt.Token == "" {
		return res, fmt.Errorf("discord bot token is not configured")
	}
	if len(opt.ChannelIDs) == 0 {
		return res, fmt.Errorf("discord_channel_ids required")
	}
	limit := opt.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > maxMessagesPerChannel {
		limit = maxMessagesPerChannel
	}

	session, err := discordgo.New("Bot " + opt.Token)
	if err != nil {
		return res, err
	}
	defer session.Close()

	for _, channelID := range opt.ChannelIDs {
		res.ChannelsScanned++
		messages, err := session.ChannelMessages(channelID, limit, "", "", "")
		if err != nil {
			res.Skipped = append(res.Skipped, fmt.Sprintf("channel %s: %v", channelID, err))
			continue
		}
		for _, msg := range messages {
			if msg == nil {
				continue
			}
			if opt.SkipBotAuth && msg.Author != nil && msg.Author.Bot {
				continue
			}
			res.MessagesScanned++
			ev, created, err := processMessage(ctx, db, opt, channelID, msg)
			if err != nil {
				res.Skipped = append(res.Skipped, fmt.Sprintf("%s:%s: %v", channelID, msg.ID, err))
				continue
			}
			if ev.Id == 0 {
				continue
			}
			res.Events = append(res.Events, ev)
			if ev.EventType == "auction" {
				res.AuctionsTouched++
			} else {
				res.OtherEvents++
			}
			if created {
				res.Created++
			} else {
				res.Updated++
			}
		}
	}

	return res, nil
}

func processMessage(ctx context.Context, db *gorm.DB, opt ScanOptions, channelID string, msg *discordgo.Message) (model.Event, bool, error) {
	content := strings.TrimSpace(msg.Content)
	for _, emb := range msg.Embeds {
		if emb != nil && emb.Description != "" {
			content += "\n" + emb.Description
		}
		if emb != nil && emb.Title != "" {
			content += "\n" + emb.Title
		}
	}
	if content == "" {
		return model.Event{}, false, nil
	}

	snippet := trimSnippet(content)
	geeklists := bgg.ParseGeeklistIDsFromHTML(content)
	if len(geeklists) > 0 && opt.BggClient != nil {
		gid := geeklists[0]
		jump := messageURL(opt.GuildID, channelID, msg.ID)
		meta := map[string]any{
			"discord_channel_id": channelID,
			"discord_message_id": msg.ID,
			"discord_jump_url":   jump,
		}
		if msg.Author != nil {
			meta["discord_author"] = msg.Author.Username
		}
		srcPayload, _ := json.Marshal(map[string]any{
			"channel_id": channelID,
			"message_id": msg.ID,
			"jump_url":   jump,
		})
		sources := []model.EventSource{
			{
				Provider:   "bgg",
				ExternalId: strconv.FormatInt(gid, 10),
			},
			{
				Provider:   "discord",
				ExternalId: channelID + ":" + msg.ID,
				Payload:    datatypes.JSON(srcPayload),
			},
		}
		return bgg.UpsertAuctionEventFromGeeklist(ctx, db, opt.BggClient, gid, bgg.AuctionAnnouncement{
			Snippet: snippet,
			Body:    content,
			Meta:    meta,
		}, nil, sources)
	}

	if !reDiscordEvent.MatchString(content) {
		return model.Event{}, false, nil
	}

	eventType := inferEventType(content)
	title := firstLine(content)
	if title == "" {
		title = "Discord event"
	}
	if len(title) > 512 {
		title = title[:512]
	}

	posted := msg.Timestamp
	if posted.IsZero() {
		posted = time.Now().UTC()
	}

	jump := messageURL(opt.GuildID, channelID, msg.ID)
	meta := map[string]any{
		"discord_channel_id": channelID,
		"discord_message_id": msg.ID,
		"discord_jump_url":   jump,
	}
	if msg.Author != nil {
		meta["discord_author"] = msg.Author.Username
	}
	metaRaw, _ := json.Marshal(meta)

	payload := model.Event{
		EventType:   eventType,
		Status:      inferDiscordEventStatus(posted, content),
		Title:       title,
		Description: snippet,
		Timezone:    model.DefaultEventTimezone,
		StartsAt:    posted.UTC(),
		Format:      "online",
		PrimaryURL:  jump,
		Metadata:    datatypes.JSON(metaRaw),
		UpdatedAt:   time.Now().UTC(),
	}

	extID := channelID + ":" + msg.ID
	var link model.EventSource
	if err := db.Where("provider = ? AND external_id = ?", "discord", extID).First(&link).Error; err == nil {
		var existing model.Event
		if err := db.First(&existing, link.EventId).Error; err != nil {
			return model.Event{}, false, err
		}
		payload.Id = existing.Id
		payload.CreatedAt = existing.CreatedAt
		if existing.Status == "draft" {
			saved, err := model.Event{}.Get(db, existing.Id)
			return saved.(model.Event), false, err
		}
		if err := db.Model(&existing).Updates(map[string]any{
			"event_type":  payload.EventType,
			"status":      payload.Status,
			"title":       payload.Title,
			"description": payload.Description,
			"starts_at":   payload.StartsAt,
			"primary_url": payload.PrimaryURL,
			"metadata":    payload.Metadata,
			"updated_at":  payload.UpdatedAt,
		}).Error; err != nil {
			return model.Event{}, false, err
		}
		saved, err := model.Event{}.Get(db, existing.Id)
		return saved.(model.Event), false, err
	}

	now := time.Now().UTC()
	payload.CreatedAt = now
	if err := db.Create(&payload).Error; err != nil {
		return model.Event{}, false, err
	}
	srcPayload, _ := json.Marshal(meta)
	_ = db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "provider"}, {Name: "external_id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"event_id", "payload", "fetched_at",
		}),
	}).Create(&model.EventSource{
		EventId:    payload.Id,
		Provider:   "discord",
		ExternalId: extID,
		Payload:    datatypes.JSON(srcPayload),
		FetchedAt:  now,
	}).Error

	return payload, true, nil
}

func messageURL(guildID, channelID, messageID string) string {
	if guildID == "" {
		return "https://discord.com/channels/@me/" + channelID + "/" + messageID
	}
	return "https://discord.com/channels/" + guildID + "/" + channelID + "/" + messageID
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	return strings.TrimSpace(line)
}

func trimSnippet(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) <= 280 {
		return s
	}
	return s[:277] + "..."
}

func inferEventType(content string) string {
	low := strings.ToLower(content)
	switch {
	case strings.Contains(low, "meetup") || strings.Contains(low, "παρεάκι"):
		return "meetup"
	case strings.Contains(low, "tournament") || strings.Contains(low, "τουρνουα"):
		return "tournament"
	case strings.Contains(low, "stream") || strings.Contains(low, "twitch"):
		return "stream"
	case strings.Contains(low, "convention") || strings.Contains(low, "εκδήλωσ"):
		return "convention"
	case strings.Contains(low, "δημοπρασ") || strings.Contains(low, "dimoprasia") || strings.Contains(low, "auction"):
		return "auction"
	default:
		return "other"
	}
}

func inferDiscordEventStatus(startsAt time.Time, body string) string {
	now := time.Now().UTC()
	low := strings.ToLower(body)
	if strings.Contains(low, "έληξε") || strings.Contains(low, "closed") || strings.Contains(low, "ολοκληρώ") {
		return "ended"
	}
	if startsAt.After(now) {
		return "scheduled"
	}
	return "live"
}