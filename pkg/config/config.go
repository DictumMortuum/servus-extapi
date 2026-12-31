package config

import (
	"context"

	"github.com/heetch/confita"
	"github.com/heetch/confita/backend/env"
	"github.com/heetch/confita/backend/file"
	"github.com/heetch/confita/backend/flags"
)

type ModemConfig struct {
	Host  string            `config:"host"`
	Modem string            `config:"modem"`
	User  string            `config:"user"`
	Pass  string            `config:"pass"`
	Voip  string            `config:"voip"`
	Extra map[string]string `config:"extra"`
}

type DecoConfig struct {
	Host   string `config:"host"`
	Pass   string `config:"pass"`
	Folder string `config:"folder"`
}

type MinioConfig struct {
	Host           string `config:"minio_host"`
	Key            string `config:"minio_key"`
	Secret         string `config:"minio_secret"`
	SSL            bool   `config:"minio_ssl"`
	Bucket         string `config:"minio_bucket"`
	AllowedBuckets string `config:"minio_allowed_buckets"`
}

type ApiFlashConfig struct {
	Host string `config:"apiflash_host"`
	Key  string `config:"apiflash_key"`
}

// DatabaseConfig is populated from DB_* and REDIS_ADDR. Values set here take
// precedence over the databases section of servusrc.yml.
type DatabaseConfig struct {
	Host      string `config:"db_host"`
	Port      string `config:"db_port"`
	Name      string `config:"db_name"`
	User      string `config:"db_user"`
	Password  string `config:"db_password"`
	RedisAddr string `config:"redis_addr"`
}

type Config struct {
	Database             DatabaseConfig         `config:"database"`
	Databases            map[string]string      `config:"databases"`
	Port                 string                 `config:"port"`
	FileExporterPort     string                 `config:"file"`
	Modem                map[string]ModemConfig `config:"modem"`
	PrometheusURL        string                 `config:"prometheus_url"`
	Deco                 DecoConfig             `config:"deco"`
	Minio                MinioConfig            `config:"minio"`
	ApiFlash             ApiFlashConfig         `config:"apiflash"`
	BggToken             string                 `config:"bgg_token"`
	DiscordBotToken      string                 `config:"discord_bot_token"`
	DiscordGuildID       string                 `config:"discord_guild_id"`
	DiscordChannelIDs    string                 `config:"discord_channel_ids"`
	DiscordScanLimit     int                    `config:"discord_scan_limit"`
	AdminJWTSecret       string                 `config:"admin_jwt_secret"`
	AdminBootstrapSecret string                 `config:"admin_bootstrap_secret"`
	AdminTokenTTLHours   int                    `config:"admin_token_ttl_hours"`
	FilesAPIKey          string                 `config:"files_api_key"`
	ServusHost           string                 `config:"servus_host"`
	ServusUser           string                 `config:"servus_user"`
	ServusPass           string                 `config:"servus_pass"`
}

var (
	Cfg Config
)

func Load() error {
	loader := confita.NewLoader(
		flags.NewBackend(),
		env.NewBackend(),
		file.NewOptionalBackend("/etc/conf.d/servusrc.yml"),
	)

	Cfg = Config{
		FileExporterPort: ":10005",
		PrometheusURL:    "https://prometheus.dictummortuum.com",
	}

	err := loader.Load(context.Background(), &Cfg)
	if err != nil {
		return err
	}

	return Cfg.applyDatabaseEnv()
}
