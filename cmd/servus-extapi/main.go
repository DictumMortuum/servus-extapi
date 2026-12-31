package main

import (
	"context"
	"errors"
	"log"

	"github.com/DictumMortuum/servus-extapi/pkg/adapter"
	"github.com/DictumMortuum/servus-extapi/pkg/bgg"
	"github.com/DictumMortuum/servus-extapi/pkg/config"
	"github.com/DictumMortuum/servus-extapi/pkg/middleware"
	"github.com/DictumMortuum/servus-extapi/pkg/model"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Version(c *gin.Context) {
	rs := map[string]any{
		"version": "v0.0.74",
	}
	c.AbortWithStatusJSON(200, rs)
}

func main() {
	err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	model.BoardgameBGGRefresher = func(ctx context.Context, db *gorm.DB, id int64) error {
		_, err := bgg.RefreshBoardgameIfDueBestEffort(ctx, db, id)
		if errors.Is(err, bgg.ErrRefreshSkipped) {
			return model.ErrBGGRefreshSkipped
		}
		return err
	}

	r := middleware.NewRouter()
	r.Use(middleware.Cors())
	g := r.Group("/rest")
	g.GET("/version", Version)
	adapter.RaRoute(g, "players", model.Player{})
	adapter.RaRoute(g, "plays", model.Play{})
	adapter.RaRoute(g, "stats", model.Stat{})
	adapter.RaRoute(g, "boardgameprices", model.BoardgamePrice{})
	adapter.RaRoute(g, "prices", model.Price{})
	adapter.RaRoute(g, "locations", model.Location{})
	adapter.RaRoute(g, "stores", model.Store{})
	adapter.BoardgamesRoute(g)
	adapter.RaRoute(g, "bgstatsplayers", model.BGStatsPlayer{})
	adapter.RaRoute(g, "bgstatslocations", model.BGStatsLocation{})
	adapter.RaRoute(g, "bgstatsgames", model.BGStatsGame{})
	adapter.RaRoute(g, "bgstats", model.BGStat{})
	adapter.RaRoute(g, "bgstatsplays", model.BGStatsPlay{})
	adapter.RaRoute(g, "ignoredprices", model.IgnoredPrice{})
	adapter.RaRoute(g, "ignorednames", model.IgnoredName{})
	adapter.RaRoute(g, "cachedprices", model.CachedPrice{})
	adapter.RaRoute(g, "youtubedl", model.YoutubeDL{})
	adapter.RaRoute(g, "tables", model.Table{})
	adapter.RaRoute(g, "tableparticipants", model.TableParticipant{})
	adapter.RaRoute(g, "books", model.Book{})
	adapter.RaRoute(g, "eurovisionparticipations", model.EurovisionParticipation{})
	adapter.RaRoute(g, "eurovisionvotes", model.EurovisionVote{})
	adapter.RaRoute(g, "finderusers", model.FinderUser{})
	adapter.RaRoute(g, "wishlist", model.Wishlist{})
	adapter.RaRoute(g, "trades", model.Trade{})
	adapter.RaRoute(g, "entries", model.Entry{})
	adapter.EventsRoutes(g)
	adapter.EventSourcesRoutes(g)
	adapter.FilesRoutes(g)
	adapter.RaRoute(g, "devices", model.Device{})
	adapter.RaRoute(g, "configurations", model.Configuration{})
	adapter.RaRoute(g, "playlists", model.Playlist{})
	adapter.RaRoute(g, "scrapes", model.Scrape{})
	adapter.RaRoute(g, "scrapeurls", model.ScrapeUrl{})

	// jwt := middleware.Jwt("http://sol.dictummortuum.com:3567/.well-known/jwks.json")

	g.POST("/community_stats", middleware.Body, adapter.A(model.UpsertCommunityStat), middleware.ResultRa)
	g.GET("/community_stats/summary", middleware.BindYear, middleware.BindBoostBggRefresh, adapter.A(model.CommunityStatsSummary), middleware.ResultRa)
	g.GET("/community_stats", middleware.BindYear, middleware.BindBoostBggRefresh, adapter.A(model.ListCommunityStats), middleware.ResultRa)

	g.POST("/admin/login", middleware.Body, adapter.A(model.AdminLogin), middleware.ResultRa)
	g.POST("/admin/bootstrap", middleware.BindBootstrapSecret, middleware.Body, adapter.A(model.AdminBootstrap), middleware.ResultRa)
	g.GET("/admin/me", middleware.AdminAuth(), adapter.A(model.AdminMe), middleware.ResultRa)

	adminMgmt := g.Group("/admins", middleware.AdminAuth(), middleware.SuperAdminOnly())
	adminMgmt.GET("", adapter.A(model.ListAdmins), middleware.ResultRa)
	adminMgmt.POST("", middleware.Body, adapter.A(model.CreateAdmin), middleware.ResultRa)
	adminMgmt.PUT("/:id", middleware.Id, middleware.Body, adapter.A(model.UpdateAdmin), middleware.ResultRa)
	adminMgmt.DELETE("/:id", middleware.Id, adapter.A(model.DeleteAdmin), middleware.ResultRa)

	populateAuctions := []gin.HandlerFunc{
		middleware.AdminAuth(),
		middleware.BindPopulateAuctionEvents,
		adapter.A(adapter.PopulateAuctionEventsFromBGGThread),
		middleware.ResultRa,
	}
	g.GET("/events/populate/bgg-auctions", populateAuctions...)
	g.POST("/events/populate/bgg-auctions", populateAuctions...)

	populateDiscord := []gin.HandlerFunc{
		middleware.AdminAuth(),
		middleware.BindPopulateDiscordEvents,
		adapter.A(adapter.PopulateEventsFromDiscord),
		middleware.ResultRa,
	}
	g.GET("/events/populate/discord", populateDiscord...)
	g.POST("/events/populate/discord", populateDiscord...)

	g.POST("/tierlists", middleware.Body, adapter.A(model.UpsertTierList), middleware.ResultRa)
	g.GET("/tierlists", middleware.BindUserIdentifier, middleware.BindBoostBggRefresh, adapter.A(model.ListTierLists), middleware.ResultRa)
	g.DELETE("/tierlists/:id", middleware.Id, adapter.A(model.DeleteTierList), middleware.ResultRa)

	g.POST("/bgstatsupload", adapter.G(CreateBGStats))
	g.GET("/eurovisionvotes/user/:id", middleware.Id, middleware.BindYear, adapter.A(model.GetEurovisionVoteByUserId), middleware.ResultRa)
	g.GET("/eurovisionvotes/all", middleware.BindYear, adapter.A(model.GetEurovisionVotes), middleware.ResultRa)
	g.GET("/eurovisionparticipations/user/:id", middleware.Id, middleware.BindYear, adapter.A(model.GetEurovisionParticipationsByUserId), middleware.ResultRa)
	g.GET("/eurovision/years", adapter.A(model.ListEurovisionYears), middleware.ResultRa)
	g.GET("/players/email/:id", middleware.Id, adapter.A(model.GetPlayerByEmail), middleware.ResultRa)
	g.GET("/playlists/play/:id", middleware.Id, adapter.A(model.PlaylistPlay), middleware.ResultRa)
	g.GET("/playlists/stop", adapter.A(model.PlaylistStop), middleware.ResultRa)
	g.GET("/wishlist/:id/screenshot", middleware.Id, model.GetWishlistScreenshot)
	g.PUT("/wishlist/:id/screenshot", middleware.Id, model.UpdateWishlistScreenshot)

	// cachedPrices := model.CachedPrice{}
	// g.GET("/cachedprices/search/:id", OpenDB, Id, LoadOne(cachedPrices.Get), adapter.G(bgg.SearchCachedPriceOnBgg), CloseDB)
	// g.POST("/cachedprices/create/:id", OpenDB, Id, adapter.G(cachedPrices.CreatePrice), CloseDB)

	// prices := model.BoardgamePrice{}
	// g.GET("/prices/search/:id", OpenDB, Id, LoadOne(prices.Get), adapter.G(bgg.SearchCachedPriceOnBgg), CloseDB)

	log.Fatal(r.Run(":10000"))
}
