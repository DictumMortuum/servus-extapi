package model

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/DictumMortuum/servus-extapi/pkg/auth"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

const DefaultEventTimezone = "Europe/Athens"

var (
	AllowedEventTypes = []string{
		"auction",
		"meetup",
		"tournament",
		"convention",
		"stream",
		"workshop",
		"other",
	}
	AllowedEventStatuses = []string{
		"draft",
		"scheduled",
		"live",
		"ended",
		"cancelled",
	}
	AllowedEventFormats = []string{
		"online",
		"in_person",
		"hybrid",
	}
)

type Event struct {
	Id                int64          `gorm:"primaryKey" json:"id"`
	EventType         string         `json:"event_type"`
	Status            string         `json:"status"`
	GroupId           *string        `json:"group_id"`
	Title             string         `json:"title"`
	Description       string         `json:"description"`
	Timezone          string         `json:"timezone"`
	StartsAt          time.Time      `json:"starts_at"`
	EndsAt            *time.Time     `json:"ends_at,omitempty"`
	Format            string         `json:"format"`
	LocationName      string         `json:"location_name"`
	LocationURL       string         `json:"location_url"`
	PrimaryURL        string         `json:"primary_url"`
	BggGeeklistId     *int64         `json:"bgg_geeklist_id,omitempty"`
	BggSellerUsername string         `json:"bgg_seller_username"`
	BggMetaThreadId   *int64         `json:"bgg_meta_thread_id,omitempty"`
	Metadata          datatypes.JSON `gorm:"serializer:json" json:"metadata"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
}

func (Event) TableName() string {
	return "tevents"
}

type EventSource struct {
	Id         int64          `gorm:"primaryKey" json:"id"`
	EventId    int64          `json:"event_id"`
	Provider   string         `json:"provider"`
	ExternalId string         `json:"external_id"`
	Payload    datatypes.JSON `gorm:"serializer:json" json:"payload"`
	FetchedAt  time.Time      `json:"fetched_at"`
}

func (EventSource) TableName() string {
	return "tevent_sources"
}

func normalizeEventPayload(payload *Event) {
	payload.EventType = strings.TrimSpace(strings.ToLower(payload.EventType))
	payload.Status = strings.TrimSpace(strings.ToLower(payload.Status))
	payload.Format = strings.TrimSpace(strings.ToLower(payload.Format))
	payload.Title = strings.TrimSpace(payload.Title)
	payload.Description = strings.TrimSpace(payload.Description)
	payload.Timezone = strings.TrimSpace(payload.Timezone)
	payload.LocationName = strings.TrimSpace(payload.LocationName)
	payload.LocationURL = strings.TrimSpace(payload.LocationURL)
	payload.PrimaryURL = strings.TrimSpace(payload.PrimaryURL)
	payload.BggSellerUsername = strings.TrimSpace(payload.BggSellerUsername)
	payload.GroupId = normalizeGroupID(payload.GroupId)

	if payload.EventType == "" {
		payload.EventType = "other"
	}
	if payload.Status == "" {
		payload.Status = "scheduled"
	}
	if payload.Format == "" {
		payload.Format = "online"
	}
	if payload.Timezone == "" {
		payload.Timezone = DefaultEventTimezone
	}
}

func validateEvent(payload Event) error {
	if payload.Title == "" {
		return fmt.Errorf("title required")
	}
	if payload.StartsAt.IsZero() {
		return fmt.Errorf("starts_at required")
	}
	if payload.EndsAt != nil && !payload.EndsAt.IsZero() && payload.EndsAt.Before(payload.StartsAt) {
		return fmt.Errorf("ends_at must be on or after starts_at")
	}
	if !slices.Contains(AllowedEventTypes, payload.EventType) {
		return fmt.Errorf("invalid event_type")
	}
	if !slices.Contains(AllowedEventStatuses, payload.Status) {
		return fmt.Errorf("invalid status")
	}
	if !slices.Contains(AllowedEventFormats, payload.Format) {
		return fmt.Errorf("invalid format")
	}
	if payload.EventType == "auction" && (payload.BggGeeklistId == nil || *payload.BggGeeklistId == 0) {
		return fmt.Errorf("bgg_geeklist_id required for auction events")
	}
	return nil
}

func (Event) DefaultFilter(db *gorm.DB) *gorm.DB {
	return db
}

// eventVisibilityScope limits which rows appear on GET /events (draft visibility for public vs admins).
func eventVisibilityScope(req *Map) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if _, ok := req.Get("admin_id"); !ok {
			return db.Where("status <> ?", "draft")
		}
		role, _ := req.GetString("admin_role")
		if role == auth.AdminRoleSuper {
			return db
		}
		groups := adminGroupsFromReq(req)
		if len(groups) == 0 {
			return db.Where("status <> ?", "draft")
		}
		return db.Where(
			"status <> ? OR (status = ? AND group_id IN ?)",
			"draft", "draft", groups,
		)
	}
}

func CountEvents(req *Map, res *Map) error {
	limits, err := req.GetString("range")
	if err != nil {
		return err
	}
	DB, err := req.GetGorm()
	if err != nil {
		return err
	}
	var count int64
	rs := DB.Model(&Event{}).Scopes((Event{}).DefaultFilter, eventVisibilityScope(req), req.Filter).Count(&count)
	if rs.Error != nil {
		return rs.Error
	}
	res.Headers["Content-Range"] = fmt.Sprintf("%s/%d", limits, count)
	return nil
}

func ListEvents(req *Map, res *Map) error {
	DB, err := req.GetGorm()
	if err != nil {
		return err
	}
	data, err := (Event{}).List(DB, (Event{}).DefaultFilter, eventVisibilityScope(req), req.Filter, req.Sort, req.Paginate)
	if err != nil {
		return err
	}
	res.Set("data", data)
	return nil
}

func (Event) List(db *gorm.DB, scopes ...func(*gorm.DB) *gorm.DB) (any, error) {
	var data []Event
	rs := db.Scopes(scopes...).Order("starts_at ASC, id ASC").Find(&data)
	return data, rs.Error
}

func (Event) Get(db *gorm.DB, id int64) (any, error) {
	var data Event
	rs := db.First(&data, id)
	return data, rs.Error
}

func (obj Event) Update(db *gorm.DB, id int64, body []byte) (any, error) {
	var payload Event
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}

	existing, err := obj.Get(db, id)
	if err != nil {
		return nil, err
	}
	cur := existing.(Event)

	payload.Id = id
	payload.CreatedAt = cur.CreatedAt
	normalizeEventPayload(&payload)
	if err := validateEvent(payload); err != nil {
		return nil, err
	}
	payload.UpdatedAt = time.Now().UTC()

	rs := db.Model(&Event{Id: id}).Updates(map[string]any{
		"event_type":            payload.EventType,
		"status":                payload.Status,
		"group_id":              payload.GroupId,
		"title":                 payload.Title,
		"description":           payload.Description,
		"timezone":              payload.Timezone,
		"starts_at":             payload.StartsAt,
		"ends_at":               payload.EndsAt,
		"format":                payload.Format,
		"location_name":         payload.LocationName,
		"location_url":          payload.LocationURL,
		"primary_url":           payload.PrimaryURL,
		"bgg_geeklist_id":       payload.BggGeeklistId,
		"bgg_seller_username":   payload.BggSellerUsername,
		"bgg_meta_thread_id":    payload.BggMetaThreadId,
		"metadata":              payload.Metadata,
		"updated_at":            payload.UpdatedAt,
	})
	if rs.Error != nil {
		return nil, rs.Error
	}

	return obj.Get(db, id)
}

func (Event) Create(db *gorm.DB, body []byte) (any, error) {
	var payload Event
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}

	payload.Id = 0
	normalizeEventPayload(&payload)
	if err := validateEvent(payload); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	payload.CreatedAt = now
	payload.UpdatedAt = now

	rs := db.Create(&payload)
	if rs.Error != nil {
		return nil, rs.Error
	}

	return payload, nil
}

func (obj Event) Delete(db *gorm.DB, id int64) (any, error) {
	data, err := obj.Get(db, id)
	if err != nil {
		return nil, err
	}

	rs := db.Delete(&Event{}, id)
	if rs.Error != nil {
		return nil, rs.Error
	}

	return data, nil
}

func (EventSource) DefaultFilter(db *gorm.DB) *gorm.DB {
	return db
}

func (EventSource) List(db *gorm.DB, scopes ...func(*gorm.DB) *gorm.DB) (any, error) {
	var data []EventSource
	rs := db.Scopes(scopes...).Order("fetched_at DESC, id DESC").Find(&data)
	return data, rs.Error
}

func (EventSource) Get(db *gorm.DB, id int64) (any, error) {
	var data EventSource
	rs := db.First(&data, id)
	return data, rs.Error
}

func validateEventSource(payload EventSource) error {
	if payload.EventId == 0 {
		return fmt.Errorf("event_id required")
	}
	payload.Provider = strings.TrimSpace(strings.ToLower(payload.Provider))
	payload.ExternalId = strings.TrimSpace(payload.ExternalId)
	if payload.Provider == "" {
		return fmt.Errorf("provider required")
	}
	if payload.ExternalId == "" {
		return fmt.Errorf("external_id required")
	}
	return nil
}

func (obj EventSource) Update(db *gorm.DB, id int64, body []byte) (any, error) {
	var payload EventSource
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	payload.Id = id
	if err := validateEventSource(payload); err != nil {
		return nil, err
	}
	if payload.FetchedAt.IsZero() {
		payload.FetchedAt = time.Now().UTC()
	}

	rs := db.Model(&EventSource{Id: id}).Updates(map[string]any{
		"event_id":    payload.EventId,
		"provider":    payload.Provider,
		"external_id": payload.ExternalId,
		"payload":     payload.Payload,
		"fetched_at":  payload.FetchedAt,
	})
	if rs.Error != nil {
		return nil, rs.Error
	}

	return obj.Get(db, id)
}

func (EventSource) Create(db *gorm.DB, body []byte) (any, error) {
	var payload EventSource
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}

	payload.Id = 0
	if err := validateEventSource(payload); err != nil {
		return nil, err
	}
	if payload.FetchedAt.IsZero() {
		payload.FetchedAt = time.Now().UTC()
	}

	rs := db.Create(&payload)
	if rs.Error != nil {
		return nil, rs.Error
	}

	return payload, nil
}

func (obj EventSource) Delete(db *gorm.DB, id int64) (any, error) {
	data, err := obj.Get(db, id)
	if err != nil {
		return nil, err
	}

	rs := db.Delete(&EventSource{}, id)
	if rs.Error != nil {
		return nil, rs.Error
	}

	return data, nil
}

func parseEventTypesFilter(raw string) []string {
	if raw == "" {
		return nil
	}
	var out []string
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(strings.ToLower(part))
		if part == "" {
			continue
		}
		if slices.Contains(AllowedEventTypes, part) {
			out = append(out, part)
		}
	}
	return out
}

// ListEventsCalendar returns events overlapping [from, to] (inclusive boundaries on the time axis).
func ListEventsCalendar(req *Map, res *Map) error {
	DB, err := req.GetGorm()
	if err != nil {
		return err
	}

	fromRaw, _ := req.GetString("from")
	toRaw, _ := req.GetString("to")
	if fromRaw == "" || toRaw == "" {
		return fmt.Errorf("from and to query parameters required (RFC3339)")
	}
	from, err := time.Parse(time.RFC3339, fromRaw)
	if err != nil {
		return fmt.Errorf("invalid from")
	}
	to, err := time.Parse(time.RFC3339, toRaw)
	if err != nil {
		return fmt.Errorf("invalid to")
	}
	if to.Before(from) {
		return fmt.Errorf("to must be on or after from")
	}

	typesRaw, _ := req.GetString("types")
	types := parseEventTypesFilter(typesRaw)

	q := DB.Model(&Event{}).
		Where("status <> ?", "draft").
		Where("starts_at < ?", to).
		Where("(ends_at IS NULL OR ends_at >= ?)", from)
	if len(types) > 0 {
		q = q.Where("event_type IN ?", types)
	}

	var rows []Event
	if err := q.Order("starts_at ASC, id ASC").Find(&rows).Error; err != nil {
		return err
	}

	res.Set("data", rows)
	return nil
}

func ListEventTypes(req *Map, res *Map) error {
	res.Set("data", AllowedEventTypes)
	return nil
}

func eventGroupIDFromBody(body []byte) *string {
	var partial struct {
		GroupId *string `json:"group_id"`
	}
	_ = json.Unmarshal(body, &partial)
	return normalizeGroupID(partial.GroupId)
}

func adminMayWriteEventReq(req *Map, groupID *string) bool {
	role, _ := req.GetString("admin_role")
	return AdminMayWriteEventGroup(role, adminGroupsFromReq(req), groupID)
}

// GetEvent returns one event. Drafts are visible only when the caller sent a valid admin token.
func GetEvent(req *Map, res *Map) error {
	DB, err := req.GetGorm()
	if err != nil {
		return err
	}
	id, err := req.GetInt64("id")
	if err != nil {
		return err
	}

	raw, err := (Event{}).Get(DB, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			res.Headers["http-status"] = "404"
			return nil
		}
		return err
	}
	ev := raw.(Event)
	if ev.Status == "draft" {
		if _, ok := req.Get("admin_id"); !ok {
			res.Headers["http-status"] = "404"
			return nil
		}
	}
	res.Set("data", ev)
	return nil
}

func CreateEvent(req *Map, res *Map) error {
	DB, err := req.GetGorm()
	if err != nil {
		return err
	}
	body, err := req.GetByte("body")
	if err != nil {
		return err
	}
	if !adminMayWriteEventReq(req, eventGroupIDFromBody(body)) {
		forbidden(res)
		return nil
	}
	data, err := (Event{}).Create(DB, body)
	if err != nil {
		return err
	}
	res.Set("data", data)
	return nil
}

func UpdateEvent(req *Map, res *Map) error {
	DB, err := req.GetGorm()
	if err != nil {
		return err
	}
	id, err := req.GetInt64("id")
	if err != nil {
		return err
	}
	body, err := req.GetByte("body")
	if err != nil {
		return err
	}

	existingRaw, err := (Event{}).Get(DB, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			res.Headers["http-status"] = "404"
			return nil
		}
		return err
	}
	existing := existingRaw.(Event)
	newGroup := eventGroupIDFromBody(body)
	if !adminMayWriteEventReq(req, existing.GroupId) || !adminMayWriteEventReq(req, newGroup) {
		forbidden(res)
		return nil
	}

	data, err := (Event{}).Update(DB, id, body)
	if err != nil {
		return err
	}
	res.Set("data", data)
	return nil
}

func DeleteEvent(req *Map, res *Map) error {
	DB, err := req.GetGorm()
	if err != nil {
		return err
	}
	id, err := req.GetInt64("id")
	if err != nil {
		return err
	}

	existingRaw, err := (Event{}).Get(DB, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			res.Headers["http-status"] = "404"
			return nil
		}
		return err
	}
	existing := existingRaw.(Event)
	if !adminMayWriteEventReq(req, existing.GroupId) {
		forbidden(res)
		return nil
	}

	data, err := (Event{}).Delete(DB, id)
	if err != nil {
		return err
	}
	res.Set("data", data)
	return nil
}