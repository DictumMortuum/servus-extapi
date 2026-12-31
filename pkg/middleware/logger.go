package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
)

var probePathSuffixes = []string{
	"/liveness",
	"/readiness",
	"/version",
	"/healthz",
	"/readyz",
	"/livez",
}

func isProbePath(path string) bool {
	for _, suffix := range probePathSuffixes {
		if path == suffix || strings.HasSuffix(path, suffix) {
			return true
		}
	}
	return false
}

// NewRouter returns a gin.Engine with Recovery and request logging for all
// requests except Kubernetes probe paths (/liveness, /readiness, /version, etc.).
func NewRouter() *gin.Engine {
	r := gin.New()
	r.Use(gin.LoggerWithConfig(gin.LoggerConfig{
		Skip: func(c *gin.Context) bool {
			return isProbePath(c.Request.URL.Path)
		},
	}), gin.Recovery())
	return r
}
