package middleware

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/DictumMortuum/servus-extapi/pkg/model"
	"github.com/gin-gonic/gin"
)

func Id(c *gin.Context) {
	id := c.Param("id")

	m, err := model.ToMap(c, "req")
	if err != nil {
		c.Error(err)
		return
	}

	m.Set("id", id)
}

func Force(c *gin.Context) {
	f := c.Query("force")

	m, err := model.ToMap(c, "req")
	if err != nil {
		c.Error(err)
		return
	}

	m.Set("force", f == "true")
}

func Url(c *gin.Context) {
	m, err := model.ToMap(c, "req")
	if err != nil {
		c.Error(err)
		return
	}

	m.Set("url", c.Request.URL.String())
}

func Num(c *gin.Context) {
	id := c.Param("num")

	m, err := model.ToMap(c, "req")
	if err != nil {
		c.Error(err)
		return
	}

	m.Set("num", id)
}

func Body(c *gin.Context) {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.Error(err)
		return
	}

	m, err := model.ToMap(c, "req")
	if err != nil {
		c.Error(err)
		return
	}

	m.Set("body", body)
}

func Result(c *gin.Context) {
	req, err := model.ToMap(c, "req")
	if err != nil {
		c.Error(err)
	}

	res, err := model.ToMap(c, "res")
	if err != nil {
		c.Error(err)
	}

	err = req.Close()
	if err != nil {
		c.Error(err)
	}

	for key, val := range res.Headers {
		c.Header(key, val)
	}

	if len(c.Errors) > 0 {
		c.JSON(http.StatusInternalServerError, gin.H{
			"errors": c.Errors,
		})
	} else {
		c.JSON(http.StatusOK, res.Internal)
	}
}

func ResultRa(c *gin.Context) {
	req, err := model.ToMap(c, "req")
	if err != nil {
		c.Error(err)
	}

	res, err := model.ToMap(c, "res")
	if err != nil {
		c.Error(err)
	}

	err = req.Close()
	if err != nil {
		c.Error(err)
	}

	for key, val := range res.Headers {
		c.Header(key, val)
	}

	status := http.StatusOK
	if code, ok := res.Headers["http-status"]; ok && code != "" {
		if n, err := strconv.Atoi(code); err == nil && n >= 100 && n < 600 {
			status = n
		}
	}

	if len(c.Errors) > 0 {
		c.JSON(http.StatusInternalServerError, gin.H{
			"errors": c.Errors,
		})
	} else {
		if val, ok := res.Internal["data"]; ok {
			c.JSON(status, val)
		} else if status == http.StatusNotFound {
			c.JSON(status, nil)
		} else {
			c.JSON(http.StatusOK, []any{})
		}
	}
}

func BindBoostBggRefresh(c *gin.Context) {
	m, err := model.ToMap(c, "req")
	if err != nil {
		c.Error(err)
		return
	}

	raw := strings.TrimSpace(c.Query("boost_bgg_refresh"))
	if raw == "" {
		return
	}

	var ids []int64
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, err := strconv.ParseInt(part, 10, 64)
		if err != nil {
			c.Error(fmt.Errorf("invalid boost_bgg_refresh id: %s", part))
			return
		}
		ids = append(ids, id)
	}
	if len(ids) > 0 {
		m.Set("boost_bgg_refresh", ids)
	}
}

func BindUserIdentifier(c *gin.Context) {
	m, err := model.ToMap(c, "req")
	if err != nil {
		c.Error(err)
		return
	}

	id := strings.TrimSpace(c.Query("user_identifier"))
	if id == "" {
		raw := c.Query("filter")
		var payload map[string]any
		if json.Unmarshal([]byte(raw), &payload) == nil {
			if v, ok := payload["user_identifier"].(string); ok {
				id = strings.TrimSpace(v)
			}
		}
	}
	if id != "" {
		m.Set("user_identifier", id)
	}
}

func BindBoardgameSearchTerm(c *gin.Context) {
	m, err := model.ToMap(c, "req")
	if err != nil {
		c.Error(err)
		return
	}
	term := model.BoardgameSearchTermFromFilter(c.Query("filter"))
	if term != "" {
		m.Set("boardgame_search_term", term)
	}
}

func BindYear(c *gin.Context) {
	m, err := model.ToMap(c, "req")
	if err != nil {
		c.Error(err)
		return
	}

	type Args struct {
		Year     string `form:"year"`
		YearFlag bool   `form:"year_flag"`
	}

	var payload Args
	c.ShouldBind(&payload)

	m.Set("year", payload.Year)
	m.Set("year_flag", payload.YearFlag)
}

func BindN(c *gin.Context) {
	m, err := model.ToMap(c, "req")
	if err != nil {
		c.Error(err)
		return
	}

	type Args struct {
		Count int64 `form:"count"`
	}

	var payload Args
	c.ShouldBind(&payload)

	m.Set("n", payload.Count)
}

func BindPopulateAuctionEvents(c *gin.Context) {
	m, err := model.ToMap(c, "req")
	if err != nil {
		c.Error(err)
		return
	}

	if raw := strings.TrimSpace(c.Query("thread_id")); raw != "" {
		m.Set("thread_id", raw)
	}
	if raw := strings.TrimSpace(c.Query("posts")); raw != "" {
		m.Set("posts", raw)
	}

	if c.Request.ContentLength == 0 {
		return
	}
	body, err := io.ReadAll(c.Request.Body)
	if err != nil || len(body) == 0 {
		return
	}
	var payload map[string]any
	if json.Unmarshal(body, &payload) != nil {
		return
	}
	if v, ok := payload["thread_id"]; ok && m.Internal["thread_id"] == nil {
		m.Set("thread_id", v)
	}
	if v, ok := payload["posts"]; ok && m.Internal["posts"] == nil {
		m.Set("posts", v)
	}
}

func BindPopulateDiscordEvents(c *gin.Context) {
	m, err := model.ToMap(c, "req")
	if err != nil {
		c.Error(err)
		return
	}

	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		m.Set("limit", raw)
	}
	if raw := strings.TrimSpace(c.Query("channel_ids")); raw != "" {
		m.Set("channel_ids", raw)
	}

	if c.Request.ContentLength == 0 {
		return
	}
	body, err := io.ReadAll(c.Request.Body)
	if err != nil || len(body) == 0 {
		return
	}
	var payload map[string]any
	if json.Unmarshal(body, &payload) != nil {
		return
	}
	if v, ok := payload["limit"]; ok && m.Internal["limit"] == nil {
		m.Set("limit", v)
	}
	if v, ok := payload["channel_ids"]; ok && m.Internal["channel_ids"] == nil {
		m.Set("channel_ids", v)
	}
}

func BindEventCalendar(c *gin.Context) {
	m, err := model.ToMap(c, "req")
	if err != nil {
		c.Error(err)
		return
	}

	m.Set("from", strings.TrimSpace(c.Query("from")))
	m.Set("to", strings.TrimSpace(c.Query("to")))
	m.Set("types", strings.TrimSpace(c.Query("types")))
}
