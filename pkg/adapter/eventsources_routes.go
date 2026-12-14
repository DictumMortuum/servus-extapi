package adapter

import (
	"github.com/DictumMortuum/servus-extapi/pkg/middleware"
	"github.com/DictumMortuum/servus-extapi/pkg/model"
	"github.com/gin-gonic/gin"
)

// EventSourcesRoutes is admin-only (sync metadata).
func EventSourcesRoutes(g *gin.RouterGroup) {
	obj := model.EventSource{}
	useModel := func(c *gin.Context) {
		m, err := model.ToMap(c, "req")
		if err != nil {
			c.Error(err)
			return
		}
		m.Set("apimodel", obj)
	}

	grp := g.Group("/eventsources")
	grp.Use(middleware.AdminAuth(), useModel)

	grp.GET("", middleware.Filter, middleware.Paginate, middleware.Sort,
		A(CountMany), A(GetMany), middleware.ResultRa)
	grp.GET("/:id", middleware.Id, A(GetOne), middleware.ResultRa)
	grp.POST("", middleware.Body, A(CreateOne), middleware.ResultRa)
	grp.PUT("/:id", middleware.Id, middleware.Body, A(UpdateOne), middleware.ResultRa)
	grp.DELETE("/:id", middleware.Id, A(DeleteOne), middleware.ResultRa)
}