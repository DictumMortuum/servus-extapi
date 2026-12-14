package adapter

import (
	"github.com/DictumMortuum/servus-extapi/pkg/middleware"
	"github.com/DictumMortuum/servus-extapi/pkg/model"
	"github.com/gin-gonic/gin"
)

// EventsRoutes exposes public read endpoints and admin-protected writes for Lovable / calendar UIs.
func EventsRoutes(g *gin.RouterGroup) {
	obj := model.Event{}
	useModel := func(c *gin.Context) {
		m, err := model.ToMap(c, "req")
		if err != nil {
			c.Error(err)
			return
		}
		m.Set("apimodel", obj)
	}

	grp := g.Group("/events")
	grp.Use(useModel)

	grp.GET("", middleware.OptionalAdminAuth(), middleware.Filter, middleware.Paginate, middleware.Sort,
		A(model.CountEvents), A(model.ListEvents), middleware.ResultRa)
	grp.GET("/calendar", middleware.BindEventCalendar, A(model.ListEventsCalendar), middleware.ResultRa)
	grp.GET("/types", A(model.ListEventTypes), middleware.ResultRa)
	grp.GET("/:id", middleware.OptionalAdminAuth(), middleware.Id, A(model.GetEvent), middleware.ResultRa)

	write := grp.Group("")
	write.Use(middleware.AdminAuth())
	write.POST("", middleware.Body, A(model.CreateEvent), middleware.ResultRa)
	write.PUT("/:id", middleware.Id, middleware.Body, A(model.UpdateEvent), middleware.ResultRa)
	write.DELETE("/:id", middleware.Id, A(model.DeleteEvent), middleware.ResultRa)
}