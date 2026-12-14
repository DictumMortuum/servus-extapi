package adapter

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"github.com/DictumMortuum/servus-extapi/pkg/bgg"
	"github.com/DictumMortuum/servus-extapi/pkg/config"
	"github.com/DictumMortuum/servus-extapi/pkg/middleware"
	"github.com/DictumMortuum/servus-extapi/pkg/model"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func refreshBoardgameBGGIfNeeded(db *gorm.DB, m model.Routable, id int64) error {
	if reflect.TypeOf(m) != reflect.TypeOf(model.Boardgame{}) {
		return nil
	}

	_, err := bgg.RefreshBoardgameIfDue(context.Background(), db, id)
	return err
}

func BoardgamesRoute(router *gin.RouterGroup) {
	obj := model.Boardgame{}
	group := router.Group("/boardgames")
	group.Use(func(c *gin.Context) {
		m, err := model.ToMap(c, "req")
		if err != nil {
			c.Error(err)
			return
		}
		m.Set("apimodel", obj)
	})

	listgroup := group.Group("")
	listgroup.Use(middleware.BindBoardgameSearchTerm)

	listgroup.GET(
		"",
		middleware.Filter,
		middleware.Paginate,
		middleware.Sort,
		A(CountManyBoardgames),
		A(GetManyBoardgames),
		middleware.ResultRa,
	)
	group.GET(
		"/:id",
		middleware.Id,
		A(GetOne),
		middleware.ResultRa,
	)
	group.PUT(
		"/:id",
		middleware.Id,
		middleware.Body,
		A(UpdateOne),
		middleware.ResultRa,
	)
	group.DELETE(
		"/:id",
		middleware.Id,
		A(DeleteOne),
		middleware.ResultRa,
	)
}

func CountManyBoardgames(req *model.Map, res *model.Map) error {
	m, err := req.GetModel()
	if err != nil {
		return err
	}

	limits, err := req.GetString("range")
	if err != nil {
		return err
	}

	DB, err := req.GetGorm()
	if err != nil {
		return err
	}

	var count int64
	rs := DB.Model(m).Scopes(m.DefaultFilter, req.Filter).Count(&count)
	if rs.Error != nil {
		return rs.Error
	}
	if count > 0 {
		res.Headers["Content-Range"] = fmt.Sprintf("%s/%d", limits, count)
		return nil
	}

	term, _ := req.GetString("boardgame_search_term")
	if term == "" {
		res.Headers["Content-Range"] = fmt.Sprintf("%s/%d", limits, count)
		return nil
	}

	games, err := fetchBoardgamesFromBGGSearch(term)
	if err != nil {
		return err
	}
	model.SetCachedBoardgameBGGSearch(req, games)

	header, err := model.BoardgameListRangeHeader(req, len(games))
	if err != nil {
		return err
	}
	res.Headers["Content-Range"] = header
	return nil
}

func GetManyBoardgames(req *model.Map, res *model.Map) error {
	m, err := req.GetModel()
	if err != nil {
		return err
	}

	DB, err := req.GetGorm()
	if err != nil {
		return err
	}

	data, err := m.List(DB, m.DefaultFilter, req.Filter, req.Sort, req.Paginate)
	if err != nil {
		return err
	}

	games, ok := data.([]model.Boardgame)
	if !ok {
		res.Set("data", data)
		return nil
	}
	if len(games) > 0 {
		res.Set("data", games)
		return nil
	}

	if cached, ok := model.CachedBoardgameBGGSearch(req); ok {
		page, err := model.PaginateBoardgameList(req, cached)
		if err != nil {
			return err
		}
		res.Set("data", page)
		return nil
	}

	term, _ := req.GetString("boardgame_search_term")
	if term == "" {
		res.Set("data", games)
		return nil
	}

	remote, err := fetchBoardgamesFromBGGSearch(term)
	if err != nil {
		return err
	}
	page, err := model.PaginateBoardgameList(req, remote)
	if err != nil {
		return err
	}
	res.Set("data", page)
	return nil
}

func fetchBoardgamesFromBGGSearch(term string) ([]model.Boardgame, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	hits, err := bgg.SearchBoardgamesByName(ctx, config.Cfg.BggToken, term)
	if err != nil {
		return nil, err
	}
	out := make([]model.Boardgame, 0, len(hits))
	for _, h := range hits {
		out = append(out, model.Boardgame{
			Id:   h.Id,
			Name: h.Name,
			Year: h.Year,
		})
	}
	return out, nil
}
