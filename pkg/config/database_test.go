package config

import (
	"testing"

	"github.com/go-sql-driver/mysql"
)

const fileDSN = "old:oldpass@tcp(db.example.com:3306)/servus?parseTime=true&loc=Europe%2FAthens"

func TestDatabaseEnvWithoutFile(t *testing.T) {
	c := Config{Database: DatabaseConfig{
		Host: "192.0.2.1", Name: "servus", User: "app", Password: "p@ss:/w?rd", RedisAddr: "redis:6379",
	}}
	if err := c.applyDatabaseEnv(); err != nil {
		t.Fatal(err)
	}

	got, err := mysql.ParseDSN(c.Databases["mariadb"])
	if err != nil {
		t.Fatal(err)
	}
	if got.Addr != "192.0.2.1:3306" || got.User != "app" || got.Passwd != "p@ss:/w?rd" || got.DBName != "servus" {
		t.Fatal("unexpected connection settings")
	}
	if !got.ParseTime || got.Loc.String() != "Europe/Athens" {
		t.Fatalf("parseTime=%v loc=%v", got.ParseTime, got.Loc)
	}
	if c.Databases["redis"] != "redis:6379" {
		t.Fatalf("redis = %q", c.Databases["redis"])
	}
}

func TestDatabaseEnvOverridesFile(t *testing.T) {
	c := Config{
		Databases: map[string]string{"mariadb": fileDSN, "redis": "old:6379"},
		Database:  DatabaseConfig{Host: "192.0.2.1"},
	}
	if err := c.applyDatabaseEnv(); err != nil {
		t.Fatal(err)
	}

	got, err := mysql.ParseDSN(c.Databases["mariadb"])
	if err != nil {
		t.Fatal(err)
	}
	if got.Addr != "192.0.2.1:3306" || got.User != "old" || got.Passwd != "oldpass" {
		t.Fatal("expected only the host to change")
	}
	if c.Databases["redis"] != "old:6379" {
		t.Fatal("redis should be unchanged")
	}
}

func TestDatabaseEnvUnsetKeepsFile(t *testing.T) {
	c := Config{Databases: map[string]string{"mariadb": fileDSN}}
	if err := c.applyDatabaseEnv(); err != nil {
		t.Fatal(err)
	}
	if c.Databases["mariadb"] != fileDSN {
		t.Fatal("connection string should be unchanged")
	}
}

func TestDatabaseEnvIncomplete(t *testing.T) {
	c := Config{Database: DatabaseConfig{Host: "192.0.2.1"}}
	if err := c.applyDatabaseEnv(); err == nil {
		t.Fatal("expected an error")
	}
}
