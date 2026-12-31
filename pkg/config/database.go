package config

import (
	"errors"
	"fmt"
	"net"
	"time"
	_ "time/tzdata"

	"github.com/go-sql-driver/mysql"
)

const (
	defaultDatabasePort     = "3306"
	defaultDatabaseLocation = "Europe/Athens"
)

// applyDatabaseEnv overlays the individual database settings on top of the
// connection strings from servusrc.yml, which may be absent.
func (c *Config) applyDatabaseEnv() error {
	if c.Databases == nil {
		c.Databases = map[string]string{}
	}

	d := c.Database
	if d.RedisAddr != "" {
		c.Databases["redis"] = d.RedisAddr
	}

	if d.Host == "" && d.Port == "" && d.Name == "" && d.User == "" && d.Password == "" {
		return nil
	}

	dsn, err := d.mariadbDSN(c.Databases["mariadb"])
	if err != nil {
		return err
	}
	c.Databases["mariadb"] = dsn

	return nil
}

func (d DatabaseConfig) mariadbDSN(base string) (string, error) {
	var cfg *mysql.Config
	host, port := "", defaultDatabasePort

	if base != "" {
		parsed, err := mysql.ParseDSN(base)
		if err != nil {
			return "", fmt.Errorf("invalid mariadb connection string: %w", err)
		}
		cfg = parsed

		host, port, err = net.SplitHostPort(cfg.Addr)
		if err != nil {
			return "", fmt.Errorf("invalid mariadb address: %w", err)
		}
	} else {
		loc, err := time.LoadLocation(defaultDatabaseLocation)
		if err != nil {
			return "", err
		}
		cfg = mysql.NewConfig()
		cfg.ParseTime = true
		cfg.Loc = loc
	}

	if d.Host != "" {
		host = d.Host
	}
	if d.Port != "" {
		port = d.Port
	}
	if d.Name != "" {
		cfg.DBName = d.Name
	}
	if d.User != "" {
		cfg.User = d.User
	}
	if d.Password != "" {
		cfg.Passwd = d.Password
	}

	if host == "" || cfg.User == "" || cfg.DBName == "" {
		return "", errors.New("incomplete database configuration: DB_HOST, DB_USER and DB_NAME are required")
	}

	cfg.Net = "tcp"
	cfg.Addr = net.JoinHostPort(host, port)

	return cfg.FormatDSN(), nil
}
