package model

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/DictumMortuum/servus-extapi/pkg/auth"
	"github.com/DictumMortuum/servus-extapi/pkg/config"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type Admin struct {
	Id           int64     `gorm:"primaryKey" json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-" gorm:"column:password_hash"`
	DisplayName  string    `json:"display_name"`
	Role         string    `json:"role"`
	Active       bool           `json:"active"`
	Groups       datatypes.JSON `gorm:"serializer:json" json:"groups"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (Admin) TableName() string {
	return "tadmins"
}

type AdminPublic struct {
	Id          int64     `json:"id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
	Role        string    `json:"role"`
	Active      bool      `json:"active"`
	Groups      []string  `json:"groups"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func adminToPublic(a Admin) AdminPublic {
	return AdminPublic{
		Id: a.Id, Email: a.Email, DisplayName: a.DisplayName,
		Role: a.Role, Active: a.Active, Groups: AdminGroupsFromJSON(a.Groups),
		CreatedAt: a.CreatedAt, UpdatedAt: a.UpdatedAt,
	}
}

func hashPassword(password string) (string, error) {
	if len(password) < 8 {
		return "", fmt.Errorf("password must be at least 8 characters")
	}
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func adminTokenTTL() time.Duration {
	h := config.Cfg.AdminTokenTTLHours
	if h <= 0 {
		h = 168
	}
	return time.Duration(h) * time.Hour
}

func loadActiveAdminByEmail(db *gorm.DB, email string) (Admin, error) {
	var row Admin
	email = strings.TrimSpace(strings.ToLower(email))
	err := db.Where("email = ? AND active = ?", email, true).First(&row).Error
	return row, err
}

// AdminLogin issues a JWT for valid credentials.
func AdminLogin(req *Map, res *Map) error {
	DB, err := req.GetGorm()
	if err != nil {
		return err
	}
	body, err := req.GetByte("body")
	if err != nil {
		return fmt.Errorf("body required")
	}
	var payload struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return err
	}
	if strings.TrimSpace(payload.Email) == "" || payload.Password == "" {
		return fmt.Errorf("email and password required")
	}

	admin, err := loadActiveAdminByEmail(DB, payload.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("invalid credentials")
		}
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(payload.Password)); err != nil {
		return fmt.Errorf("invalid credentials")
	}

	token, exp, err := auth.SignAdminToken(admin.Id, admin.Email, admin.Role, config.Cfg.AdminJWTSecret, adminTokenTTL())
	if err != nil {
		return err
	}

	res.Set("data", map[string]any{
		"token":      token,
		"expires_at": exp,
		"admin":      adminToPublic(admin),
	})
	return nil
}

// AdminBootstrap creates the first superadmin when the table is empty.
func AdminBootstrap(req *Map, res *Map) error {
	DB, err := req.GetGorm()
	if err != nil {
		return err
	}
	var count int64
	if err := DB.Model(&Admin{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return fmt.Errorf("admins already exist")
	}
	if config.Cfg.AdminBootstrapSecret == "" {
		return fmt.Errorf("bootstrap not configured")
	}
	secret := ""
	if v, ok := req.Get("bootstrap_secret"); ok {
		secret = fmt.Sprint(v)
	}
	if secret != config.Cfg.AdminBootstrapSecret {
		return fmt.Errorf("invalid bootstrap secret")
	}

	body, err := req.GetByte("body")
	if err != nil {
		return err
	}
	var payload struct {
		Email       string `json:"email"`
		Password    string `json:"password"`
		DisplayName string `json:"display_name"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return err
	}
	hash, err := hashPassword(payload.Password)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	admin := Admin{
		Email:        strings.TrimSpace(strings.ToLower(payload.Email)),
		PasswordHash: hash,
		DisplayName:  strings.TrimSpace(payload.DisplayName),
		Role:         auth.AdminRoleSuper,
		Active:       true,
		Groups:       groupsToJSON(nil),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if admin.Email == "" {
		return fmt.Errorf("email required")
	}
	if err := DB.Create(&admin).Error; err != nil {
		return err
	}

	token, exp, err := auth.SignAdminToken(admin.Id, admin.Email, admin.Role, config.Cfg.AdminJWTSecret, adminTokenTTL())
	if err != nil {
		return err
	}
	res.Set("data", map[string]any{
		"token":      token,
		"expires_at": exp,
		"admin":      adminToPublic(admin),
	})
	return nil
}

func AdminMe(req *Map, res *Map) error {
	DB, err := req.GetGorm()
	if err != nil {
		return err
	}
	id, err := req.GetInt64("admin_id")
	if err != nil {
		return fmt.Errorf("unauthorized")
	}
	var admin Admin
	if err := DB.First(&admin, id).Error; err != nil {
		return err
	}
	res.Set("data", adminToPublic(admin))
	return nil
}

func ListAdmins(req *Map, res *Map) error {
	DB, err := req.GetGorm()
	if err != nil {
		return err
	}
	var rows []Admin
	if err := DB.Order("email ASC").Find(&rows).Error; err != nil {
		return err
	}
	out := make([]AdminPublic, 0, len(rows))
	for _, a := range rows {
		out = append(out, adminToPublic(a))
	}
	res.Set("data", out)
	return nil
}

func CreateAdmin(req *Map, res *Map) error {
	DB, err := req.GetGorm()
	if err != nil {
		return err
	}
	body, err := req.GetByte("body")
	if err != nil {
		return err
	}
	var payload struct {
		Email       string   `json:"email"`
		Password    string   `json:"password"`
		DisplayName string   `json:"display_name"`
		Role        string   `json:"role"`
		Active      *bool    `json:"active"`
		Groups      []string `json:"groups"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return err
	}
	role := strings.TrimSpace(strings.ToLower(payload.Role))
	if role == "" {
		role = auth.AdminRoleAdmin
	}
	if role != auth.AdminRoleAdmin && role != auth.AdminRoleSuper {
		return fmt.Errorf("invalid role")
	}
	hash, err := hashPassword(payload.Password)
	if err != nil {
		return err
	}
	active := true
	if payload.Active != nil {
		active = *payload.Active
	}
	now := time.Now().UTC()
	admin := Admin{
		Email:        strings.TrimSpace(strings.ToLower(payload.Email)),
		PasswordHash: hash,
		DisplayName:  strings.TrimSpace(payload.DisplayName),
		Role:         role,
		Active:       active,
		Groups:       groupsToJSON(payload.Groups),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if admin.Email == "" {
		return fmt.Errorf("email required")
	}
	if err := DB.Create(&admin).Error; err != nil {
		return err
	}
	res.Set("data", adminToPublic(admin))
	return nil
}

func UpdateAdmin(req *Map, res *Map) error {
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
	var payload struct {
		Email       string   `json:"email"`
		Password    string   `json:"password"`
		DisplayName string   `json:"display_name"`
		Role        string   `json:"role"`
		Active      *bool    `json:"active"`
		Groups      []string `json:"groups"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return err
	}

	var admin Admin
	if err := DB.First(&admin, id).Error; err != nil {
		return err
	}

	updates := map[string]any{"updated_at": time.Now().UTC()}
	if payload.Groups != nil {
		updates["groups"] = groupsToJSON(payload.Groups)
	}
	if e := strings.TrimSpace(strings.ToLower(payload.Email)); e != "" {
		updates["email"] = e
	}
	if d := strings.TrimSpace(payload.DisplayName); d != "" {
		updates["display_name"] = d
	}
	if payload.Role != "" {
		role := strings.TrimSpace(strings.ToLower(payload.Role))
		if role != auth.AdminRoleAdmin && role != auth.AdminRoleSuper {
			return fmt.Errorf("invalid role")
		}
		updates["role"] = role
	}
	if payload.Active != nil {
		updates["active"] = *payload.Active
	}
	if payload.Password != "" {
		hash, err := hashPassword(payload.Password)
		if err != nil {
			return err
		}
		updates["password_hash"] = hash
	}

	if err := DB.Model(&admin).Updates(updates).Error; err != nil {
		return err
	}
	if err := DB.First(&admin, id).Error; err != nil {
		return err
	}
	res.Set("data", adminToPublic(admin))
	return nil
}

func DeleteAdmin(req *Map, res *Map) error {
	DB, err := req.GetGorm()
	if err != nil {
		return err
	}
	id, err := req.GetInt64("id")
	if err != nil {
		return err
	}
	callerID, _ := req.GetInt64("admin_id")
	if callerID == id {
		return fmt.Errorf("cannot delete your own account")
	}
	var admin Admin
	if err := DB.First(&admin, id).Error; err != nil {
		return err
	}
	if err := DB.Delete(&Admin{}, id).Error; err != nil {
		return err
	}
	res.Set("data", adminToPublic(admin))
	return nil
}