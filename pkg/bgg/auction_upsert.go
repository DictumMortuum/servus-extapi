package bgg

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/DictumMortuum/servus-extapi/pkg/model"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// AuctionAnnouncement is context from a forum post, Discord message, etc.
type AuctionAnnouncement struct {
	Snippet string
	Body    string
	Meta    map[string]any
}

// UpsertAuctionEventFromGeeklist fetches geeklist metadata from BGG and upserts tevents (+ optional sources).
func UpsertAuctionEventFromGeeklist(
	ctx context.Context,
	db *gorm.DB,
	client *Client,
	geeklistID int64,
	ann AuctionAnnouncement,
	bggMetaThreadID *int64,
	sources []model.EventSource,
) (model.Event, bool, error) {
	var empty model.Event
	if db == nil || client == nil || geeklistID == 0 {
		return empty, false, fmt.Errorf("invalid upsert args")
	}

	if err := waitForBGGAPI(ctx); err != nil {
		return empty, false, err
	}
	header, err := client.GetGeeklistHeader(ctx, geeklistID)
	if err != nil {
		return empty, false, err
	}

	now := time.Now().UTC()
	startsAt := header.PostDate
	if startsAt.IsZero() {
		startsAt = now
	}

	status := inferAuctionStatus(startsAt, nil, ann.Body)
	title := header.Title
	if title == "" {
		title = fmt.Sprintf("BGG auction %d", geeklistID)
	}

	meta := map[string]any{}
	for k, v := range ann.Meta {
		meta[k] = v
	}
	if ann.Snippet != "" {
		meta["announcement_snippet"] = ann.Snippet
	}
	metaRaw, _ := json.Marshal(meta)

	payload := model.Event{
		EventType:         "auction",
		Status:            status,
		Title:             title,
		Description:       ann.Snippet,
		Timezone:          model.DefaultEventTimezone,
		StartsAt:          startsAt,
		Format:            "online",
		PrimaryURL:        header.Link,
		BggGeeklistId:     &geeklistID,
		BggSellerUsername: header.Username,
		BggMetaThreadId:   bggMetaThreadID,
		Metadata:          datatypes.JSON(metaRaw),
		UpdatedAt:         now,
	}

	var existing model.Event
	findErr := db.Where("bgg_geeklist_id = ?", geeklistID).First(&existing).Error
	if findErr != nil && findErr != gorm.ErrRecordNotFound {
		return empty, false, findErr
	}

	created := findErr == gorm.ErrRecordNotFound
	if created {
		payload.CreatedAt = now
		if err := db.Create(&payload).Error; err != nil {
			return empty, false, err
		}
	} else {
		if existing.Status == "draft" {
			saved, err := model.Event{}.Get(db, existing.Id)
			if err != nil {
				return empty, false, err
			}
			return saved.(model.Event), false, nil
		}
		payload.Id = existing.Id
		payload.CreatedAt = existing.CreatedAt
		if err := db.Model(&existing).Updates(map[string]any{
			"event_type":          payload.EventType,
			"status":              payload.Status,
			"title":               payload.Title,
			"description":         payload.Description,
			"timezone":            payload.Timezone,
			"starts_at":           payload.StartsAt,
			"format":              payload.Format,
			"primary_url":         payload.PrimaryURL,
			"bgg_seller_username": payload.BggSellerUsername,
			"bgg_meta_thread_id":  payload.BggMetaThreadId,
			"metadata":            payload.Metadata,
			"updated_at":          payload.UpdatedAt,
		}).Error; err != nil {
			return empty, false, err
		}
	}

	for _, src := range sources {
		src.EventId = payload.Id
		if src.FetchedAt.IsZero() {
			src.FetchedAt = now
		}
		if src.Provider == "bgg" && src.ExternalId == "" {
			src.ExternalId = strconv.FormatInt(geeklistID, 10)
		}
		_ = db.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "provider"}, {Name: "external_id"}},
			DoUpdates: clause.AssignmentColumns([]string{
				"event_id", "payload", "fetched_at",
			}),
		}).Create(&src).Error
	}

	if created {
		return payload, true, nil
	}
	saved, err := model.Event{}.Get(db, payload.Id)
	if err != nil {
		return empty, false, err
	}
	return saved.(model.Event), false, nil
}