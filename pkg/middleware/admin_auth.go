package middleware

import (
	"crypto/subtle"
	"errors"
	"strings"

	"github.com/DictumMortuum/servus-extapi/pkg/auth"
	"github.com/DictumMortuum/servus-extapi/pkg/config"
	"github.com/DictumMortuum/servus-extapi/pkg/model"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func bearerToken(c *gin.Context) string {
	h := c.GetHeader("Authorization")
	if strings.HasPrefix(strings.ToLower(h), "bearer ") {
		return strings.TrimSpace(h[7:])
	}
	return strings.TrimSpace(c.GetHeader("SA"))
}

// AdminAuth requires a valid admin JWT (Authorization: Bearer …).
func AdminAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := bearerToken(c)
		if token == "" {
			c.AbortWithStatusJSON(401, gin.H{"error": "authorization required"})
			return
		}
		claims, err := auth.ParseAdminToken(token, config.Cfg.AdminJWTSecret)
		if err != nil {
			c.AbortWithStatusJSON(401, gin.H{"error": "invalid or expired token"})
			return
		}
		if err := bindAdminFromClaims(c, claims); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.AbortWithStatusJSON(401, gin.H{"error": "invalid or expired token"})
				return
			}
			c.Error(err)
			return
		}
		c.Next()
	}
}

// OptionalAdminAuth attaches admin context when a valid Bearer token is present.
func OptionalAdminAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := bearerToken(c)
		if token == "" {
			c.Next()
			return
		}
		claims, err := auth.ParseAdminToken(token, config.Cfg.AdminJWTSecret)
		if err != nil {
			c.Next()
			return
		}
		_ = bindAdminFromClaims(c, claims)
		c.Next()
	}
}

func bindAdminFromClaims(c *gin.Context, claims auth.AdminClaims) error {
	m, err := model.ToMap(c, "req")
	if err != nil {
		return err
	}
	DB, err := m.GetGorm()
	if err != nil {
		return err
	}
	var admin model.Admin
	if err := DB.First(&admin, claims.AdminID).Error; err != nil {
		return err
	}
	if !admin.Active {
		return gorm.ErrRecordNotFound
	}
	m.Set("admin_id", admin.Id)
	m.Set("admin_email", admin.Email)
	m.Set("admin_role", admin.Role)
	m.Set("admin_groups", model.AdminGroupsFromJSON(admin.Groups))
	return nil
}

// SuperAdminOnly must run after AdminAuth.
func SuperAdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		m, err := model.ToMap(c, "req")
		if err != nil {
			c.Error(err)
			return
		}
		role, _ := m.GetString("admin_role")
		if role != auth.AdminRoleSuper {
			c.AbortWithStatusJSON(403, gin.H{"error": "superadmin required"})
			return
		}
		c.Next()
	}
}

func BindBootstrapSecret(c *gin.Context) {
	m, err := model.ToMap(c, "req")
	if err != nil {
		c.Error(err)
		return
	}
	secret := strings.TrimSpace(c.GetHeader("X-Bootstrap-Secret"))
	if secret == "" {
		secret = strings.TrimSpace(c.Query("bootstrap_secret"))
	}
	if secret != "" {
		m.Set("bootstrap_secret", secret)
	}
}

func constantTimeEqual(a, b string) bool {
	if len(a) == 0 || len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// AdminOrFilesAPIKeyAuth allows requests authenticated either with the static
// FILES_API_KEY (via X-API-Key or Authorization: Bearer <key>) or a valid Admin JWT.
func AdminOrFilesAPIKeyAuth() gin.HandlerFunc {
	adminAuth := AdminAuth()
	return func(c *gin.Context) {
		expected := strings.TrimSpace(config.Cfg.FilesAPIKey)
		if expected != "" {
			if constantTimeEqual(strings.TrimSpace(c.GetHeader("X-API-Key")), expected) ||
				constantTimeEqual(bearerToken(c), expected) {
				c.Next()
				return
			}
		}
		adminAuth(c)
	}
}